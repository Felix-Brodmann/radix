package database

import (
	"path/filepath"
	"testing"
)

func TestUpgradeSourcePaginationIndexes(t *testing.T) {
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
	before, err := openPool(path, "rw", 1, true)
	if err != nil {
		t.Fatal(err)
	}
	defer before.Close()
	provider, err := migrationProvider(before)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, dateProjectionVersion); err != nil {
		t.Fatal(err)
	}
	p, person, question, assertion := testID(4700), testID(4701), testID(4702), testID(4703)
	source, citation, transcription := testID(4704), testID(4705), testID(4706)
	const transcript = "Ännchen, gebohren ſelbigen Tag\nFiktiver Nachtrag."
	execute(t, before, "INSERT INTO projects(id,name) VALUES (?,'Synthetischer Quellenbestand')", p)
	execute(t, before, "INSERT INTO persons(project_id,id) VALUES (?,?)", p, person)
	execute(t, before, "INSERT INTO questions(project_id,id,person_id,kind,category) VALUES (?,?,?,'name','birth')", p, question, person)
	execute(t, before, "INSERT INTO assertions(project_id,id,question_id,kind,subject_person_id,subject_category,name_full,search_key) VALUES (?,?,?,'name',?,'birth','Ännchen','annchen')",
		p, assertion, question, person)
	execute(t, before, "INSERT INTO sources(project_id,id,title,kind) VALUES (?,?,'Fiktiver Band','church')", p, source)
	execute(t, before, "INSERT INTO citations(project_id,id,source_id,locator) VALUES (?,?,?,'Eintrag 3')", p, citation, source)
	execute(t, before, "INSERT INTO transcriptions(project_id,id,citation_id,body) VALUES (?,?,?,?)", p, transcription, citation, transcript)
	execute(t, before, "INSERT INTO evidence(project_id,assertion_id,citation_id,transcription_id,direction) VALUES (?,?,?,?,'supports')",
		p, assertion, citation, transcription)
	if err := before.Close(); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		store, err := Open(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		scalar(t, store.reader, "SELECT max(version_id) FROM goose_db_version", sourcePaginationVersion)
		scalar(t, store.reader, "SELECT count(*) FROM goose_db_version WHERE version_id=6", 1)
		scalar(t, store.reader, "SELECT name FROM pragma_index_list('citations') WHERE name='citations_by_source_id'", "citations_by_source_id")
		scalar(t, store.reader, "SELECT name FROM pragma_index_list('evidence') WHERE name='evidence_by_citation_assertion'", "evidence_by_citation_assertion")
		scalar(t, store.reader, "SELECT body FROM transcriptions WHERE project_id=? AND id=?", transcript, p, transcription)
		scalar(t, store.reader, "SELECT transcription_id FROM evidence WHERE project_id=? AND assertion_id=? AND citation_id=?", transcription, p, assertion, citation)
		scalar(t, store.reader, "SELECT content_locked FROM assertions WHERE project_id=? AND id=?", 1, p, assertion)
		mustIntegrity(t, store)
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
