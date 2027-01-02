package database

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestUpgradeSchema6ToSchema7MediaAndJournal(t *testing.T) {
	root := testRoot(t)
	if err := prepareFile(root); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	path := filepath.Join(root.Name(), Filename)
	if err := activateWAL(ctx, path, 0); err != nil {
		t.Fatal(err)
	}
	if err := runRebuild(ctx, path); err != nil {
		t.Fatal(err)
	}
	if err := migrateUpTo(ctx, path, sourcePaginationVersion); err != nil {
		t.Fatal(err)
	}

	before, err := openPool(path, "rw", 1, true)
	if err != nil {
		t.Fatal(err)
	}
	defer before.Close()

	p := testID(4830)
	person := testID(4831)
	family := testID(4832)
	event := testID(4833)
	source := testID(4834)
	citation := testID(4835)
	media1 := testID(4836)
	media2 := testID(4837)
	linkPerson := testID(4838)
	linkCitation := testID(4839)
	const validChecksum = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

	execute(t, before, "INSERT INTO projects(id,name) VALUES (?,'Synthetischer Schema-6-Bestand')", p)
	execute(t, before, "INSERT INTO persons(project_id,id) VALUES (?,?)", p, person)
	execute(t, before, "INSERT INTO families(project_id,id,label) VALUES (?,?,'Familie Muster')", p, family)
	execute(t, before, "INSERT INTO events(project_id,id,kind,person_id) VALUES (?,?,'birth',?)", p, event, person)
	execute(t, before, "INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,'Kirchenbuch Neustadt','church')", p, source)
	execute(t, before, "INSERT INTO citations(project_id,id,source_id,locator) VALUES (?,?,?,'Fol. 42v, Nr. 14')", p, citation, source)
	execute(t, before, `INSERT INTO media(project_id,id,original_filename,title,mime_type,byte_size,checksum,rights_note,storage_path,state,created_at)
		VALUES (?,?,'portrait.jpg','Porträt','image/jpeg',1234,?,'Privatarchiv',?,'available',1700000000000),
		       (?,?,'register.pdf','Taufregister','application/pdf',9876,NULL,NULL,?,'available',1700000001000)`,
		p, media1, validChecksum, "media/"+p+"/"+media1,
		p, media2, "media/"+p+"/"+media2)
	execute(t, before, `INSERT INTO media_links(project_id,id,linked_media_id,person_id,label) VALUES (?,?,?,?,'Porträt')`,
		p, linkPerson, media1, person)
	execute(t, before, `INSERT INTO media_links(project_id,id,linked_media_id,citation_id,segment,label) VALUES (?,?,?,?,'Nr. 14','Taufeintrag')`,
		p, linkCitation, media2, citation)
	if err := before.Close(); err != nil {
		t.Fatal(err)
	}

	// Open twice to verify migration 6 -> 7 and startup idempotency.
	for range 2 {
		store, err := Open(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		scalar(t, store.reader, "SELECT max(version_id) FROM goose_db_version", SchemaVersion)
		scalar(t, store.reader, "SELECT count(*) FROM goose_db_version WHERE version_id=7", 1)
		// Existing rows preserved with default origin='upload' and NULL unknown metadata.
		scalar(t, store.reader, "SELECT origin FROM media WHERE project_id=? AND id=?", "upload", p, media1)
		scalar(t, store.reader, "SELECT checksum FROM media WHERE project_id=? AND id=?", validChecksum, p, media1)
		scalar(t, store.reader, "SELECT count(*) FROM media WHERE project_id=? AND id=? AND width IS NULL AND height IS NULL AND page_count IS NULL AND supersedes_media_id IS NULL", 1, p, media1)
		scalar(t, store.reader, "SELECT is_primary FROM media_links WHERE project_id=? AND id=?", 0, p, linkPerson)
		scalar(t, store.reader, "SELECT segment FROM media_links WHERE project_id=? AND id=?", "Nr. 14", p, linkCitation)
		mustIntegrity(t, store)
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
	}

	// Verify Schema 7 constraints: S-01..S-04.
	store, err := Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// S-02: supersedes_media_id self-ref and cycle rejected; valid successor accepted.
	media3 := testID(4840)
	execute(t, store.writer, `INSERT INTO media(project_id,id,original_filename,mime_type,byte_size,storage_path,state,origin,width,height,supersedes_media_id)
		VALUES (?,?,'portrait-v2.jpg','image/jpeg',2048,?,'available','replacement',800,600,?)`,
		p, media3, "media/"+p+"/"+media3, media1)
	if _, err := store.writer.ExecContext(ctx, "UPDATE media SET supersedes_media_id=? WHERE id=?", media3, media1); err == nil || !strings.Contains(err.Error(), "media supersedes cycle") {
		t.Fatalf("expected supersedes cycle error, got: %v", err)
	}
	if _, err := store.writer.ExecContext(ctx, "UPDATE media SET supersedes_media_id=? WHERE id=?", media1, media1); err == nil {
		t.Fatal("expected self-reference rejection on supersedes_media_id")
	}
	if _, err := store.writer.ExecContext(ctx, "UPDATE media SET width=100, height=NULL WHERE id=?", media1); err == nil {
		t.Fatal("expected width/height pair CHECK rejection")
	}

	// S-03: family & event links + structured PDF page_start/page_end.
	execute(t, store.writer, `INSERT INTO media_links(project_id,id,linked_media_id,family_id,label) VALUES (?,?,?,?,'Familienbild')`,
		p, testID(4841), media1, family)
	execute(t, store.writer, `INSERT INTO media_links(project_id,id,linked_media_id,event_id,page_start,page_end,label) VALUES (?,?,?, ?, 12, 13, 'Urkunde')`,
		p, testID(4842), media2, event)
	if _, err := store.writer.ExecContext(ctx, `INSERT INTO media_links(project_id,id,linked_media_id,citation_id,segment,page_start,page_end) VALUES (?,?,?,?,'bad',5,3)`,
		p, testID(4843), media2, citation); err == nil {
		t.Fatal("expected page_end < page_start rejection")
	}
	if _, err := store.writer.ExecContext(ctx, `INSERT INTO media_links(project_id,id,linked_media_id,person_id,page_start) VALUES (?,?,?, ?, 1)`,
		p, testID(4844), media2, person); err == nil {
		t.Fatal("expected page_start on person link rejection")
	}

	// S-04: at most one primary portrait per person.
	execute(t, store.writer, `INSERT INTO media_links(project_id,id,linked_media_id,person_id,is_primary) VALUES (?,?,?,?,1)`,
		p, testID(4845), media3, person)
	if _, err := store.writer.ExecContext(ctx, `UPDATE media_links SET is_primary=1 WHERE id=?`, linkPerson); err == nil {
		t.Fatal("expected unique constraint rejecting second primary portrait for same person")
	}
	if _, err := store.writer.ExecContext(ctx, `UPDATE media_links SET is_primary=1 WHERE id=?`, linkCitation); err == nil {
		t.Fatal("expected CHECK rejecting is_primary=1 on non-person link")
	}

	// S-01: file_journal survives project deletion and enforces project-bound prefix.
	journalID := testID(4846)
	if _, err := store.writer.ExecContext(ctx, `INSERT INTO file_journal(id,project_id,op,scope,object_key,state,created_at,updated_at)
		VALUES (?,?,'delete_prefix','media','media/','delete_pending',1,1)`, journalID, p); err == nil {
		t.Fatal("expected CHECK rejecting root media/ delete_prefix")
	}
	execute(t, store.writer, `INSERT INTO file_journal(id,project_id,op,scope,object_key,state,created_at,updated_at)
		VALUES (?,?,'delete_prefix','media',?,'delete_pending',1,1)`, journalID, p, "media/"+p+"/")
	execute(t, store.writer, "DELETE FROM projects WHERE id=?", p)
	scalar(t, store.reader, "SELECT count(*) FROM media WHERE project_id=?", 0, p)
	scalar(t, store.reader, "SELECT count(*) FROM media_links WHERE project_id=?", 0, p)
	scalar(t, store.reader, "SELECT count(*) FROM file_journal WHERE id=? AND state='delete_pending'", 1, journalID)
	mustIntegrity(t, store)
}
