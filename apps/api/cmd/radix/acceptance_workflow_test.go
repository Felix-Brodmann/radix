package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"radix.local/api/internal/database"
	"radix.local/api/internal/httpapi"
	"radix.local/api/internal/storage"
)

// TestStage485EndToEndGenealogicalAcceptance runs the full 17-step genealogical acceptance
// workflow against the real CGO-free release binary (bin/radix) identically once with LocalFS
// and once with live SeaweedFS S3 (Etappe 4.8.5 §5).
func TestStage485EndToEndGenealogicalAcceptance(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX signal lifecycle")
	}
	binary := os.Getenv("RADIX_RELEASE_BINARY")
	if binary == "" {
		t.Skip("RADIX_RELEASE_BINARY not set")
	}

	type modeConfig struct {
		name      string
		isS3      bool
		endpoint  string
		bucket    string
		prefix    string
		accessKey string
		secretKey string
		container string
	}

	runWorkflow := func(t *testing.T, mode modeConfig) {
		dir := filepath.Join(t.TempDir(), "data-"+mode.name)

		var s3Inspector *storage.S3Adapter
		if mode.isS3 {
			var err error
			s3Inspector, err = storage.OpenS3(t.Context(), storage.S3Config{
				Endpoint:          mode.endpoint,
				Bucket:            mode.bucket,
				Prefix:            mode.prefix,
				AllowInsecureHTTP: strings.HasPrefix(mode.endpoint, "http://"),
				AccessKeyID:       mode.accessKey,
				SecretAccessKey:   mode.secretKey,
			})
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				after := ""
				for {
					pg, err := s3Inspector.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/", AfterKey: after, MaxKeys: 200})
					if err != nil {
						break
					}
					for _, o := range pg.Objects {
						_ = s3Inspector.Delete(t.Context(), o.Key)
					}
					if !pg.Truncated || pg.NextCursor == "" {
						break
					}
					after = pg.NextCursor
				}
				_ = s3Inspector.Close()
			}()
		}

		startBinary := func() (*exec.Cmd, *url.URL) {
			t.Helper()
			cmd := exec.Command(binary, "--data-dir", dir, "--listen", "127.0.0.1:0", "--no-browser")
			for _, kv := range os.Environ() {
				if !strings.HasPrefix(kv, "RADIX_S3_") && !strings.HasPrefix(kv, "RADIX_STORAGE_") {
					cmd.Env = append(cmd.Env, kv)
				}
			}
			if mode.isS3 {
				cmd.Env = append(cmd.Env,
					"RADIX_STORAGE_BACKEND=s3",
					"RADIX_S3_ENDPOINT="+mode.endpoint,
					"RADIX_S3_REGION=us-east-1",
					"RADIX_S3_BUCKET="+mode.bucket,
					"RADIX_S3_PREFIX="+mode.prefix,
					"RADIX_S3_ALLOW_INSECURE_HTTP=true",
					"RADIX_S3_ACCESS_KEY_ID="+mode.accessKey,
					"RADIX_S3_SECRET_ACCESS_KEY="+mode.secretKey,
				)
			}
			app, launch, _ := awaitProcess(t, cmd)
			return app, launch
		}

		app, launch := startBinary()
		client := &http.Client{
			Timeout:       25 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}
		cookie := getLocalCookie(t, client, launch)

		const treesPath = "/api/v1/trees"
		var rev int64
		opSeq := 48500
		if mode.isS3 {
			opSeq = 48600
		}
		nextOp := func() string {
			opSeq++
			return workflowOperation(opSeq)
		}

		call := func(method, path, body string, want int) *http.Response {
			t.Helper()
			id, revStr := "", ""
			if method != "GET" && method != "HEAD" {
				id = nextOp()
				if path != treesPath {
					revStr = fmt.Sprint(rev)
				}
			}
			res := sendProjectRequest(t, client, launch, cookie, method, path, body, id, revStr)
			if res.StatusCode != want {
				raw, _ := io.ReadAll(res.Body)
				_ = res.Body.Close()
				t.Fatalf("[%s] %s %s: status=%d want=%d body=%s", mode.name, method, path, res.StatusCode, want, string(raw))
			}
			if want < 300 && method != "GET" && method != "HEAD" && path != treesPath {
				rev++
			}
			return res
		}

		create := func(path, body string, kind httpapi.ObjectKind) (string, string, httpapi.WriteReceipt) {
			t.Helper()
			res := call("POST", path, body, 201)
			loc := res.Header.Get("Location")
			rec := decodeProjectResponse[httpapi.WriteReceipt](t, res, 201)
			for _, ref := range rec.Created {
				if ref.Kind == kind {
					return ref.Id, loc, rec
				}
			}
			t.Fatalf("[%s] receipt missing %s: %+v", mode.name, kind, rec)
			return "", "", rec
		}

		upload := func(treePath, filename, mimeHint string, content []byte, title, opID, revStr string) *http.Response {
			t.Helper()
			var body bytes.Buffer
			w := multipart.NewWriter(&body)
			hdr := make(textproto.MIMEHeader)
			hdr.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, filename))
			hdr.Set("Content-Type", mimeHint)
			part, err := w.CreatePart(hdr)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = part.Write(content)
			if title != "" {
				_ = w.WriteField("title", title)
			}
			_ = w.Close()
			req, err := http.NewRequest("POST", "http://"+launch.Host+treePath+"/media", &body)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Origin", "http://"+launch.Host)
			req.Header.Set("Content-Type", w.FormDataContentType())
			req.Header.Set("Operation-Id", opID)
			req.Header.Set("If-Project-Revision", revStr)
			req.AddCookie(cookie)
			res, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			return res
		}

		// Step 1: Create primary test project + second sibling project (to prove isolation on delete).
		_, tree1, _ := create(treesPath, fmt.Sprintf(`{"name":"Abnahmeprojekt 4.8.5 (%s)"}`, mode.name), "project")
		tree1ID := strings.TrimPrefix(tree1, treesPath+"/")
		rev = 1

		sibRes := sendProjectRequest(t, client, launch, cookie, "POST", treesPath, `{"name":"Zweites Referenzprojekt (bleibt erhalten)"}`, nextOp(), "")
		tree2 := sibRes.Header.Get("Location")
		tree2ID := strings.TrimPrefix(tree2, treesPath+"/")
		decodeProjectResponse[httpapi.WriteReceipt](t, sibRes, 201)
		sibBytes := buildReleaseImage(t, true, 40, 40)
		sibSum := sha256.Sum256(sibBytes)
		sibSHA := hex.EncodeToString(sibSum[:])
		sibMediaID := decodeProjectResponse[httpapi.WriteReceipt](t, upload(tree2, "referenz.png", "image/png", sibBytes, "Referenzbild", nextOp(), "1"), 201).Created[0].Id

		// Step 2: Create 3 generations of fictional persons (Gen 1 -> Gen 2 -> Gen 3).
		gen1Grandparent, _, _ := create(tree1+"/persons", `{"names":[{"ref":"n","kind":"birth","name":{"full":"Friedrich Weber"}}],"displayNameRef":"n"}`, "person")
		gen2Parent, gen2Path, _ := create(tree1+"/persons", `{"names":[{"ref":"n","kind":"birth","name":{"full":"Clara Weber"}}],"displayNameRef":"n"}`, "person")
		gen2Spouse, _, _ := create(tree1+"/persons", `{"names":[{"ref":"n","kind":"birth","name":{"full":"Heinrich Berg"}}],"displayNameRef":"n"}`, "person")
		gen3Child, gen3Path, _ := create(tree1+"/persons", `{"names":[{"ref":"n","kind":"birth","name":{"full":"Paul Berg"}}],"displayNameRef":"n"}`, "person")

		// Step 3: Create families (Gen1->Gen2 and Gen2->Gen3) and life events.
		fam1ID, _, _ := create(tree1+"/families", fmt.Sprintf(`{"label":"Familie Weber (Gen 1-2)","changes":{"reason":"Synthetischer 3-Generationen-Nachweis","changes":[
			{"kind":"add_parentage","child":{"kind":"existing","personId":%q},"parent":{"kind":"existing","personId":%q},"parentageKind":"biological","prefer":true}
		]}}`, gen2Parent, gen1Grandparent), "family")
		fam2ID, _, _ := create(tree1+"/families", fmt.Sprintf(`{"label":"Familie Berg-Weber (Gen 2-3)","changes":{"reason":"Synthetischer 3-Generationen-Nachweis","changes":[
			{"kind":"add_membership","person":{"kind":"existing","personId":%q},"role":"adult","belongs":true,"prefer":true},
			{"kind":"add_membership","person":{"kind":"existing","personId":%q},"role":"adult","belongs":true,"prefer":true},
			{"kind":"add_parentage","child":{"kind":"existing","personId":%q},"parent":{"kind":"existing","personId":%q},"parentageKind":"biological","prefer":true},
			{"kind":"add_parentage","child":{"kind":"existing","personId":%q},"parent":{"kind":"existing","personId":%q},"parentageKind":"biological","prefer":true}
		]}}`, gen2Parent, gen2Spouse, gen3Child, gen2Parent, gen3Child, gen2Spouse), "family")

		epID, _, _ := create(tree1+"/families/"+fam2ID+"/episodes", `{"label":"Ehe Berg-Weber"}`, "episode")

		birthEventID, birthEventPath, _ := create(tree1+"/events", fmt.Sprintf(`{"kind":"birth","subject":{"kind":"person","id":%q},"occurred":true,
			"date":{"kind":"single","qualifier":"unqualified","originalText":"14. März 1892","start":{"calendar":"gregorian","year":1892,"month":3,"day":14}},
			"place":{"originalText":"Fiktivstadt"}}`, gen3Child), "event")
		marriageEventID, _, _ := create(tree1+"/events", fmt.Sprintf(`{"kind":"marriage","subject":{"kind":"episode","id":%q},"occurred":true,
			"date":{"kind":"single","qualifier":"estimated","originalText":"um 1890","start":{"calendar":"gregorian","year":1890}}}`, epID), "event")

		birthDetail := decodeProjectResponse[httpapi.EventDetail](t, call("GET", birthEventPath, "", 200), 200)
		firstDateAssertionID := *birthDetail.Entry.Event.DateAssertionId
		var birthDateQuestionID string
		for _, q := range birthDetail.Questions {
			if kind, _ := q.Spec.Discriminator(); kind == "event_date" {
				birthDateQuestionID = q.Id
			}
		}

		// Step 4: Create a source and multiple citations.
		sourceID, _, _ := create(tree1+"/sources", `{"title":"Evangelisches Kirchenbuch Fiktivstadt 1885–1910","kind":"church","author":"Fiktive Kirchengemeinde"}`, "source")
		cit1ID, _, _ := create(tree1+"/citations", fmt.Sprintf(`{"sourceId":%q,"locator":"Band II, Fol. 12r, Nr. 8"}`, sourceID), "citation")
		cit2ID, _, _ := create(tree1+"/citations", fmt.Sprintf(`{"sourceId":%q,"locator":"Band II, Fol. 44v, Nr. 19"}`, sourceID), "citation")

		// Step 5: Upload a synthetic multi-page PDF (5 pages).
		pdfBytes := buildReleasePDF(5)
		pdfSum := sha256.Sum256(pdfBytes)
		pdfSHA := hex.EncodeToString(pdfSum[:])
		pdfReplayOp := nextOp()
		pdfReplayRev := fmt.Sprint(rev)
		pdfRes := upload(tree1, "kirchenbuch_fiktivstadt.pdf", "application/pdf", pdfBytes, "Kirchenbuch Fiktivstadt (Gesamtband)", pdfReplayOp, pdfReplayRev)
		pdfLoc := pdfRes.Header.Get("Location")
		pdfReceipt := decodeProjectResponse[httpapi.WriteReceipt](t, pdfRes, 201)
		pdfID := pdfReceipt.Created[0].Id
		rev++

		// Step 6 & 7: Link PDF to source, citations, and event with distinct digital PDF page ranges.
		decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree1+"/media/"+pdfID+"/links/source/"+sourceID, `{"label":"Gesamtband"}`, 200), 200)
		decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree1+"/media/"+pdfID+"/links/citation/"+cit1ID+"?segment=Nr.+8", `{"label":"Taufeintrag Variante A","pageStart":1,"pageEnd":2}`, 200), 200)
		decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree1+"/media/"+pdfID+"/links/citation/"+cit2ID+"?segment=Nr.+19", `{"label":"Nachtrag Variante B","pageStart":4,"pageEnd":5}`, 200), 200)
		decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree1+"/media/"+pdfID+"/links/event/"+marriageEventID, `{"label":"Traueintrag","pageStart":3}`, 200), 200)

		// Step 8: Conflicting genealogical assertions with separate supporting/contradicting evidence & preference choice.
		decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree1+"/assertions/"+firstDateAssertionID+"/evidence/"+cit1ID, `{"direction":"supports","quality":"high"}`, 200), 200)
		altDateBody := fmt.Sprintf(`{"value":{"kind":"event_date","date":{"kind":"single","qualifier":"estimated","originalText":"15. März 1892 (Nachtrag)","start":{"calendar":"gregorian","year":1892,"month":3,"day":15}}},
			"researchStatus":"provisional","supersedesId":%q,"reason":"Abweichender Nachtrag auf PDF-Seite 4-5",
			"evidence":[{"kind":"existing","citationId":%q,"assessment":{"direction":"supports","quality":"medium"}}]}`, firstDateAssertionID, cit2ID)
		secondDateAssertionID, _, _ := create(tree1+"/questions/"+birthDateQuestionID+"/assertions", altDateBody, "assertion")
		decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree1+"/assertions/"+secondDateAssertionID+"/evidence/"+cit1ID, `{"direction":"contradicts","reason":"Hauptregister nennt 14. März"}`, 200), 200)
		decodeProjectResponse[httpapi.WriteReceipt](t, call("POST", tree1+"/preferences",
			fmt.Sprintf(`{"reason":"Nachtrag als bevorzugte Arbeitshypothese gewählt","choices":[{"questionId":%q,"assertionId":%q}]}`, birthDateQuestionID, secondDateAssertionID), 200), 200)

		// Step 9: Create and link a research note (to person, citation, assertion).
		const noteBody = "Abgleich der beiden widersprüchlichen Geburtsdaten (14. vs. 15. März 1892).\nPDF-Seiten 1–2 und 4–5 getrennt geprüft."
		noteID, notePath, _ := create(tree1+"/notes", fmt.Sprintf(`{"title":"Prüfung Geburtsdatum Paul Berg","body":%q,"status":"in_progress","links":[
			{"kind":"person","id":%q},{"kind":"citation","id":%q},{"kind":"assertion","id":%q}
		]}`, noteBody, gen3Child, cit2ID, secondDateAssertionID), "note")

		// Step 10: Upload two person portraits and explicitly select the second as primary portrait.
		img1Bytes := buildReleaseImage(t, false, 48, 48)
		img2Bytes := buildReleaseImage(t, true, 96, 96)
		img2Sum := sha256.Sum256(img2Bytes)
		img2SHA := hex.EncodeToString(img2Sum[:])

		img1ID := decodeProjectResponse[httpapi.WriteReceipt](t, upload(tree1, "clara_frueh.jpg", "image/jpeg", img1Bytes, "Frühes Porträt", nextOp(), fmt.Sprint(rev)), 201).Created[0].Id
		rev++
		img2ID := decodeProjectResponse[httpapi.WriteReceipt](t, upload(tree1, "clara_haupt.png", "image/png", img2Bytes, "Ausgewähltes Hauptporträt", nextOp(), fmt.Sprint(rev)), 201).Created[0].Id
		rev++
		decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree1+"/media/"+img1ID+"/links/person/"+gen2Parent, `{"label":"Porträt 1"}`, 200), 200)
		decodeProjectResponse[httpapi.WriteReceipt](t, call("PUT", tree1+"/media/"+img2ID+"/links/person/"+gen2Parent, `{"label":"Hauptporträt","isPrimary":true}`, 200), 200)

		// Step 11: Verify full (200), partial (206), HEAD (200), and invalid range (416) downloads + complete state snapshot.
		verifyAll := func() []any {
			t.Helper()
			overview := decodeProjectResponse[httpapi.TreeOverview](t, call("GET", tree1, "", 200), 200)
			if overview.Counts.Persons != 4 || overview.Counts.Families != 2 || overview.Counts.Events != 2 ||
				overview.Counts.Sources != 1 || overview.Counts.OpenNotes != 1 {
				t.Fatalf("[%s] unexpected overview counts: %+v", mode.name, overview.Counts)
			}

			parentProfile := decodeProjectResponse[httpapi.PersonDetail](t, call("GET", gen2Path, "", 200), 200)
			if parentProfile.Person.PortraitMediaId == nil || *parentProfile.Person.PortraitMediaId != img2ID {
				t.Fatalf("[%s] primary portrait mismatch: %v want %s", mode.name, parentProfile.Person.PortraitMediaId, img2ID)
			}

			childProfile := decodeProjectResponse[httpapi.PersonDetail](t, call("GET", gen3Path, "", 200), 200)
			if childProfile.Person.Birth == nil || childProfile.Person.Birth.DateAssertionId == nil || *childProfile.Person.Birth.DateAssertionId != secondDateAssertionID {
				t.Fatalf("[%s] preferred conflicting birth assertion mismatch: %+v", mode.name, childProfile.Person.Birth)
			}
			graph := decodeProjectResponse[httpapi.Graph](t, call("GET", tree1+"/graph?focus="+gen3Child, "", 200), 200)
			if len(graph.Nodes) != 4 || len(graph.ParentEdges) != 3 || len(graph.Families) != 2 || graph.Truncated {
				t.Fatalf("[%s] unexpected three-generation graph: %+v", mode.name, graph)
			}
			list := decodeProjectResponse[httpapi.PersonPage](t, call("GET", tree1+"/persons", "", 200), 200)
			people := make(map[string]httpapi.PersonSummary, len(list.Items))
			for _, person := range list.Items {
				people[person.Id] = person
			}
			for _, node := range graph.Nodes {
				if !reflect.DeepEqual(node.Person, people[node.Person.Id]) {
					t.Fatalf("[%s] graph and list disagree for %s", mode.name, node.Person.Id)
				}
			}
			search := decodeProjectResponse[httpapi.SearchPage](t, call("GET", tree1+"/search?q=Clara&kind=person", "", 200), 200)
			if len(search.Items) != 1 {
				t.Fatalf("[%s] expected one Clara search result, got %d", mode.name, len(search.Items))
			}
			personHit, err := search.Items[0].AsSearchPersonHit()
			if err != nil || !reflect.DeepEqual(personHit.Item, parentProfile.Person) || !reflect.DeepEqual(people[gen3Child], childProfile.Person) {
				t.Fatalf("[%s] search, list and profile projections disagree: %+v (%v)", mode.name, personHit, err)
			}
			decodeProjectResponse[httpapi.Problem](t, call("GET", tree2+"/graph?focus="+gen3Child, "", 404), 404)
			isolated := decodeProjectResponse[httpapi.SearchPage](t, call("GET", tree2+"/search?q=Clara&kind=person", "", 200), 200)
			if len(isolated.Items) != 0 {
				t.Fatalf("[%s] found a person in the sibling project", mode.name)
			}

			note := decodeProjectResponse[httpapi.Note](t, call("GET", notePath, "", 200), 200)
			if note.Id != noteID || note.Body != noteBody || len(note.Links) != 3 {
				t.Fatalf("[%s] note mismatch: %+v", mode.name, note)
			}

			pdfDetail := decodeProjectResponse[httpapi.MediaDetail](t, call("GET", pdfLoc, "", 200), 200)
			if pdfDetail.LinkCount != 4 || pdfDetail.Media.PageCount == nil || *pdfDetail.Media.PageCount != 5 || *pdfDetail.Media.ChecksumSha256 != pdfSHA {
				t.Fatalf("[%s] PDF metadata mismatch: %+v", mode.name, pdfDetail)
			}

			links := decodeProjectResponse[httpapi.MediaLinkPage](t, call("GET", pdfLoc+"/links?limit=10", "", 200), 200)
			sawRange12, sawRange45 := false, false
			for _, l := range links.Items {
				if l.Target.Id == cit1ID && l.PageStart != nil && *l.PageStart == 1 && l.PageEnd != nil && *l.PageEnd == 2 {
					sawRange12 = true
				}
				if l.Target.Id == cit2ID && l.PageStart != nil && *l.PageStart == 4 && l.PageEnd != nil && *l.PageEnd == 5 {
					sawRange45 = true
				}
			}
			if !sawRange12 || !sawRange45 {
				t.Fatalf("[%s] PDF digital page ranges missing: %+v", mode.name, links.Items)
			}

			// HEAD
			headReq, _ := http.NewRequest("HEAD", "http://"+launch.Host+pdfLoc+"/content", nil)
			headReq.AddCookie(cookie)
			headRes, err := client.Do(headReq)
			if err != nil {
				t.Fatal(err)
			}
			_ = headRes.Body.Close()
			if headRes.StatusCode != 200 || headRes.Header.Get("Accept-Ranges") != "bytes" || headRes.Header.Get("Content-Length") != fmt.Sprint(len(pdfBytes)) {
				t.Fatalf("[%s] HEAD failed: status=%d hdr=%+v", mode.name, headRes.StatusCode, headRes.Header)
			}

			// Full 200 PDF + checksum
			dlReq, _ := http.NewRequest("GET", "http://"+launch.Host+pdfLoc+"/content", nil)
			dlReq.AddCookie(cookie)
			dlRes, err := client.Do(dlReq)
			if err != nil {
				t.Fatal(err)
			}
			gotPDF, _ := io.ReadAll(dlRes.Body)
			_ = dlRes.Body.Close()
			gotPDFSum := sha256.Sum256(gotPDF)
			if dlRes.StatusCode != 200 || hex.EncodeToString(gotPDFSum[:]) != pdfSHA ||
				dlRes.Header.Get("X-Content-Type-Options") != "nosniff" ||
				dlRes.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("[%s] full PDF download failed: status=%d", mode.name, dlRes.StatusCode)
			}

			// Partial 206 Range download
			rngReq, _ := http.NewRequest("GET", "http://"+launch.Host+pdfLoc+"/content", nil)
			rngReq.Header.Set("Range", "bytes=0-31")
			rngReq.AddCookie(cookie)
			rngRes, err := client.Do(rngReq)
			if err != nil {
				t.Fatal(err)
			}
			gotRange, _ := io.ReadAll(rngRes.Body)
			_ = rngRes.Body.Close()
			if rngRes.StatusCode != 206 || !bytes.Equal(gotRange, pdfBytes[:32]) ||
				rngRes.Header.Get("Content-Range") != fmt.Sprintf("bytes 0-31/%d", len(pdfBytes)) {
				t.Fatalf("[%s] partial PDF download failed: status=%d cr=%q", mode.name, rngRes.StatusCode, rngRes.Header.Get("Content-Range"))
			}

			// Unsatisfiable 416 Range
			badRngReq, _ := http.NewRequest("GET", "http://"+launch.Host+pdfLoc+"/content", nil)
			badRngReq.Header.Set("Range", "bytes=999999-")
			badRngReq.AddCookie(cookie)
			badRngRes, err := client.Do(badRngReq)
			if err != nil {
				t.Fatal(err)
			}
			_ = badRngRes.Body.Close()
			if badRngRes.StatusCode != 416 {
				t.Fatalf("[%s] invalid Range returned %d want 416", mode.name, badRngRes.StatusCode)
			}

			// Portrait 200 + checksum
			pReq, _ := http.NewRequest("GET", "http://"+launch.Host+tree1+"/media/"+img2ID+"/content", nil)
			pReq.AddCookie(cookie)
			pRes, err := client.Do(pReq)
			if err != nil {
				t.Fatal(err)
			}
			gotImg, _ := io.ReadAll(pRes.Body)
			_ = pRes.Body.Close()
			gotImgSum := sha256.Sum256(gotImg)
			if pRes.StatusCode != 200 || hex.EncodeToString(gotImgSum[:]) != img2SHA {
				t.Fatalf("[%s] portrait download mismatch: status=%d", mode.name, pRes.StatusCode)
			}

			return []any{overview.Counts, parentProfile.Person.PortraitMediaId, childProfile.Person.Birth, note, pdfDetail, links, graph, personHit, fam1ID, birthEventID}
		}
		beforeRestart := verifyAll()

		// Step 12: Restart Radix.
		stopProcess(t, app, syscall.SIGTERM)

		// Step 13: In S3 mode, also restart SeaweedFS container!
		if mode.isS3 && mode.container != "" {
			if out, err := exec.Command("docker", "restart", mode.container).CombinedOutput(); err != nil {
				t.Fatalf("docker restart %s failed: %v (%s)", mode.container, err, string(out))
			}
			deadline := time.Now().Add(30 * time.Second)
			for time.Now().Before(deadline) {
				if err := s3Inspector.CheckHealth(t.Context()); err == nil {
					break
				}
				time.Sleep(250 * time.Millisecond)
			}
			if err := s3Inspector.CheckHealth(t.Context()); err != nil {
				t.Fatalf("SeaweedFS failed to recover after restart: %v", err)
			}
		}

		// Step 14: Restart Radix and verify persistence of ALL references and original files.
		app, launch = startBinary()
		cookie = getLocalCookie(t, client, launch)
		afterRestart := verifyAll()
		if !reflect.DeepEqual(beforeRestart, afterRestart) {
			t.Fatalf("[%s] state diverged across restarts", mode.name)
		}

		// Step 15: Verify Operation-Id replay, delete protection, and permissions/isolation.
		replayRes := upload(tree1, "kirchenbuch_fiktivstadt.pdf", "application/pdf", pdfBytes, "Kirchenbuch Fiktivstadt (Gesamtband)", pdfReplayOp, pdfReplayRev)
		if replayRes.Header.Get("Location") != pdfLoc || !reflect.DeepEqual(decodeProjectResponse[httpapi.WriteReceipt](t, replayRes, 201), pdfReceipt) {
			t.Fatalf("[%s] Operation-Id replay diverged", mode.name)
		}
		divRes := upload(tree1, "kirchenbuch_anders.pdf", "application/pdf", buildReleasePDF(2), "Anders", pdfReplayOp, pdfReplayRev)
		_ = divRes.Body.Close()
		if divRes.StatusCode != 409 {
			t.Fatalf("[%s] divergent replay status=%d want 409", mode.name, divRes.StatusCode)
		}
		// Delete protection on linked PDF -> 409 delete_blocked.
		blk := decodeProjectResponse[httpapi.Problem](t, call("DELETE", pdfLoc, "", 409), 409)
		if blk.Code != httpapi.ProblemCodeDeleteBlocked {
			t.Fatalf("[%s] delete protection missing: %+v", mode.name, blk)
		}
		// Unauthenticated media download -> 401.
		unauthReq, _ := http.NewRequest("GET", "http://"+launch.Host+pdfLoc+"/content", nil)
		unauthRes, err := client.Do(unauthReq)
		if err != nil {
			t.Fatal(err)
		}
		_ = unauthRes.Body.Close()
		if unauthRes.StatusCode != 401 {
			t.Fatalf("[%s] unauthenticated download returned %d want 401", mode.name, unauthRes.StatusCode)
		}
		// Cross-project media access -> 404.
		crossReq, _ := http.NewRequest("GET", "http://"+launch.Host+tree2+"/media/"+pdfID+"/content", nil)
		crossReq.AddCookie(cookie)
		crossRes, err := client.Do(crossReq)
		if err != nil {
			t.Fatal(err)
		}
		_ = crossRes.Body.Close()
		if crossRes.StatusCode != 404 {
			t.Fatalf("[%s] cross-project download returned %d want 404", mode.name, crossRes.StatusCode)
		}

		// Step 16: Controlled deletion of test project 1.
		delReq, _ := http.NewRequest("DELETE", "http://"+launch.Host+tree1, nil)
		delReq.Header.Set("Origin", "http://"+launch.Host)
		delReq.Header.Set("If-Project-Revision", fmt.Sprint(rev))
		delReq.Header.Set("Confirm-Project-Deletion", "delete")
		delReq.AddCookie(cookie)
		delRes, err := client.Do(delReq)
		if err != nil {
			t.Fatal(err)
		}
		_ = delRes.Body.Close()
		if delRes.StatusCode != 204 {
			t.Fatalf("[%s] project deletion returned %d want 204", mode.name, delRes.StatusCode)
		}

		// Step 17: Verify sibling project 2 survives completely (API + Storage + SHA-256),
		// deleted project 1 has 0 objects, and SQLite + file_journal are completely clean.
		sibDlReq, _ := http.NewRequest("GET", "http://"+launch.Host+tree2+"/media/"+sibMediaID+"/content", nil)
		sibDlReq.AddCookie(cookie)
		sibDlRes, err := client.Do(sibDlReq)
		if err != nil {
			t.Fatal(err)
		}
		gotSib, _ := io.ReadAll(sibDlRes.Body)
		_ = sibDlRes.Body.Close()
		gotSibSum := sha256.Sum256(gotSib)
		if sibDlRes.StatusCode != 200 || hex.EncodeToString(gotSibSum[:]) != sibSHA {
			t.Fatalf("[%s] sibling project download mismatch after project 1 delete: status=%d", mode.name, sibDlRes.StatusCode)
		}

		if mode.isS3 {
			p1Objs, err := s3Inspector.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + tree1ID + "/"})
			if err != nil || len(p1Objs.Objects) != 0 {
				t.Fatalf("[s3] deleted project objects survived in SeaweedFS: %+v (%v)", p1Objs.Objects, err)
			}
			p2Objs, err := s3Inspector.ListPrefix(t.Context(), storage.ListOptions{Prefix: "media/" + tree2ID + "/"})
			if err != nil || len(p2Objs.Objects) != 1 {
				t.Fatalf("[s3] sibling project objects unexpected: %+v (%v)", p2Objs.Objects, err)
			}
		} else {
			if _, err := os.Stat(filepath.Join(dir, "blobs", "media", tree1ID)); !os.IsNotExist(err) {
				t.Fatalf("[local] deleted project directory still exists: %v", err)
			}
			if _, err := os.Stat(filepath.Join(dir, "blobs", "media", tree2ID, sibMediaID)); err != nil {
				t.Fatalf("[local] sibling project blob missing: %v", err)
			}
		}

		stopProcess(t, app, syscall.SIGTERM)

		dbURL := url.URL{Scheme: "file", Path: filepath.Join(dir, database.Filename), RawQuery: "mode=ro"}
		db, err := sql.Open("sqlite", dbURL.String())
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var integrity string
		if err := db.QueryRowContext(t.Context(), "PRAGMA integrity_check").Scan(&integrity); err != nil || integrity != "ok" {
			t.Fatalf("[%s] PRAGMA integrity_check=%q (%v)", mode.name, integrity, err)
		}
		for q, want := range map[string]int64{
			"SELECT count(*) FROM pragma_foreign_key_check":                   0,
			"SELECT count(*) FROM projects WHERE id = '" + tree1ID + "'":      0,
			"SELECT count(*) FROM projects WHERE id = '" + tree2ID + "'":      1,
			"SELECT count(*) FROM media WHERE project_id = '" + tree1ID + "'": 0,
			"SELECT count(*) FROM media WHERE project_id = '" + tree2ID + "'": 1,
			"SELECT count(*) FROM file_journal WHERE state <> 'done'":         0,
		} {
			var got int64
			if err := db.QueryRowContext(t.Context(), q).Scan(&got); err != nil || got != want {
				t.Fatalf("[%s] %s = %d, want %d (%v)", mode.name, q, got, want, err)
			}
		}
		t.Logf("[%s] 17-Schritte-Genealogie-Abnahmeworkflow (3 Gen., Familien, Ereignisse, Konfliktbelege, Notiz, PDF-Seitenbereiche, Porträt, Range, Neustart, Replay, Projektlöschung, SQLite) bestanden.", mode.name)
	}

	t.Run("LocalFS", func(t *testing.T) {
		runWorkflow(t, modeConfig{name: "local", isS3: false})
	})

	t.Run("SeaweedFS_S3", func(t *testing.T) {
		endpoint := strings.TrimSpace(os.Getenv("RADIX_S3_TEST_ENDPOINT"))
		if endpoint == "" {
			t.Skip("RADIX_S3_TEST_ENDPOINT not set")
		}
		bucket := strings.TrimSpace(os.Getenv("RADIX_S3_TEST_BUCKET"))
		if bucket == "" {
			bucket = "radix-media-test"
		}
		runWorkflow(t, modeConfig{
			name:      "s3",
			isS3:      true,
			endpoint:  endpoint,
			bucket:    bucket,
			prefix:    fmt.Sprintf("accept485-%d/", time.Now().UnixNano()),
			accessKey: strings.TrimSpace(os.Getenv("RADIX_S3_TEST_ACCESS_KEY_ID")),
			secretKey: strings.TrimSpace(os.Getenv("RADIX_S3_TEST_SECRET_ACCESS_KEY")),
			container: strings.TrimSpace(os.Getenv("RADIX_S3_TEST_CONTAINER")),
		})
	})
}
