package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"radix.local/api/internal/database"
	"radix.local/api/internal/httpapi"
)

// The examples have illustrative resource IDs and revisions. Substitute real
// receipts from the same release process, preserving the requests and statuses
// for production operations. Deferred operations must hit the transport gate.
func TestReleaseContractWorkflows(t *testing.T) {
	binary := os.Getenv("RADIX_RELEASE_BINARY")
	if binary == "" {
		t.Skip("RADIX_RELEASE_BINARY not set")
	}
	var examples []struct {
		Name        string
		OperationID string
		Request     struct {
			Method, Path string
			Headers      map[string]string
			Body         json.RawMessage
		}
		Response struct {
			Status int
			Body   struct{ Code string }
		}
	}
	raw, err := os.ReadFile("../../../../openapi/examples/workflows.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &examples); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "contract")
	app, launch, _ := awaitProcess(t, exec.Command(binary, "--data-dir", dir, "--listen", "127.0.0.1:0", "--no-browser"))
	client := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	cookie := getLocalCookie(t, client, launch)
	const collection = "/api/v1/trees"
	operation := 41000
	var revision int64
	request := func(method, path, body string, headers map[string]string, authenticated bool) *http.Response {
		t.Helper()
		req, err := http.NewRequest(method, "http://"+launch.Host+path, bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		if authenticated {
			req.AddCookie(cookie)
		}
		if method != "GET" {
			req.Header.Set("Origin", "http://"+launch.Host)
			req.Header.Set("Content-Type", "application/json")
		}
		for k, v := range headers {
			if k == "Operation-Id" {
				operation++
				v = workflowOperation(operation)
			}
			req.Header.Set(k, v)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	create := func(path, body string, kind string) string {
		t.Helper()
		headers := map[string]string{"Operation-Id": ""}
		if path != collection {
			headers["If-Project-Revision"] = fmt.Sprint(revision)
		}
		res := request("POST", path, body, headers, true)
		row := decodeProjectResponse[httpapi.WriteReceipt](t, res, 201)
		revision = row.Revision
		for _, created := range row.Created {
			if string(created.Kind) == kind {
				return created.Id
			}
		}
		t.Fatalf("%s: Quittung ohne %s: %+v", path, kind, row)
		return ""
	}
	foreign := create(collection, `{"name":"Separates Fixture-Projekt"}`, "project")
	foreignSource := create(collection+"/"+foreign+"/sources", `{"title":"Fremdes Register","kind":"register"}`, "source")
	foreignCitation := create(collection+"/"+foreign+"/citations", fmt.Sprintf(`{"sourceId":%q,"locator":"Fremde Testfundstelle"}`, foreignSource), "citation")
	project := create(collection, `{"name":"Familie Sand – Vertragsfixtures"}`, "project")
	tree := collection + "/" + project
	place := create(tree+"/places", `{"names":[{"name":"Falkenfeld","kind":"historical"}]}`, "place")
	source := create(tree+"/sources", `{"title":"Familienregister","kind":"register"}`, "source")
	citation := create(tree+"/citations", fmt.Sprintf(`{"sourceId":%q,"locator":"Blatt 4"}`, source), "citation")
	makePerson := func(name string) string {
		return create(tree+"/persons", fmt.Sprintf(`{"names":[{"ref":"n","kind":"birth","name":{"full":%q}}],"displayNameRef":"n"}`, name), "person")
	}
	left, right, shared := makePerson("Maja Sand"), makePerson("Maren Born"), makePerson("Jan Sand")
	for _, id := range []string{left, right} {
		create(tree+"/events", fmt.Sprintf(`{"kind":"birth","subject":{"kind":"person","id":%q},"occurred":true,"place":{"placeId":%q}}`, id, place), "event")
	}
	family := create(tree+"/families", fmt.Sprintf(`{"label":"Familie Sand","changes":{"reason":"Synthetische Ausgangsdaten","changes":[
		{"kind":"add_parentage","child":{"kind":"existing","personId":%q},"parent":{"kind":"existing","personId":%q},"parentageKind":"biological","prefer":true},
		{"kind":"add_parentage","child":{"kind":"existing","personId":%q},"parent":{"kind":"existing","personId":%q},"parentageKind":"biological","prefer":true}]}}`, left, shared, right, shared), "family")
	cycleQuestion := create(tree+"/questions", fmt.Sprintf(`{"spec":{"kind":"parentage","personId":%q,"category":"biological"}}`, left), "question")
	alias := "01939cc9-0800-7000-8000-000000000007"
	ids := map[int]string{1: project, 3: left, 4: right, 5: place, 6: shared, 7: alias, 15: citation, 16: source, 19: family, 31: cycleQuestion, 48: place, 0x4c6: foreignCitation}
	resolve := func(value string) string {
		for original, current := range ids {
			value = strings.ReplaceAll(value, fmt.Sprintf("01939cc9-0800-7000-8000-%012x", original), current)
		}
		return value
	}
	dsn := url.URL{Scheme: "file", Path: filepath.Join(dir, database.Filename), RawQuery: "mode=rw&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var cursor string
	deferred := []string{"createReportGroup", "listReportGroups", "previewPersonMerge", "mergePersons", "resolvePerson", "listProjectMembers", "listProjectActivity", "listPlaceHierarchies"}
	for index, example := range examples {
		t.Run(fmt.Sprintf("%02d_%s", index+1, example.OperationID), func(t *testing.T) {
			path, body := resolve(example.Request.Path), resolve(string(example.Request.Body))
			status, code := example.Response.Status, example.Response.Body.Code
			if slices.Contains(deferred, example.OperationID) && status != 401 {
				status, code = 503, "temporarily_unavailable"
			}
			headers := example.Request.Headers
			if old, present := headers["If-Project-Revision"]; present && old != "9007199254740992" {
				headerRevision := revision
				if status == 412 {
					headerRevision--
				}
				headers["If-Project-Revision"] = fmt.Sprint(headerRevision)
			}
			switch example.Name {
			case "Hebräisches Monatsfragment bleibt ohne absolute Projektion":
				id := create(tree+"/questions/"+ids[9]+"/assertions", `{"value":{"kind":"event_date","date":{"kind":"single","qualifier":"unqualified","start":{"calendar":"hebrew","month":13}}}}`, "assertion")
				path = tree + "/assertions/" + id
			case "Fortsetzung derselben Suche":
				path = strings.Replace(path, "c2VpdGUy", url.QueryEscape(cursor), 1)
			case "Server verweigert eine nicht vollständig begrenzbare Graphauswertung":
				focus := seedWideReleaseGraph(t, db, project)
				path = strings.Replace(path, ids[2], focus, 1)
			}
			res := request(example.Request.Method, path, body, headers, status != 401)
			data, err := io.ReadAll(res.Body)
			res.Body.Close()
			if err != nil || res.StatusCode != status {
				t.Fatalf("%s: HTTP %d statt %d: %s (%v)", example.Name, res.StatusCode, status, data, err)
			}
			decode := func(value any) {
				t.Helper()
				if err := json.Unmarshal(data, value); err != nil {
					t.Fatal(err)
				}
			}
			if code != "" {
				var problem httpapi.Problem
				decode(&problem)
				if string(problem.Code) != code {
					t.Fatalf("Code %s statt %s", problem.Code, code)
				}
			}
			if status < 300 && example.Request.Method != "GET" {
				var receipt httpapi.WriteReceipt
				decode(&receipt)
				revision = receipt.Revision
				for _, item := range receipt.Created {
					switch {
					case index == 0 && item.Kind == "person":
						ids[2] = item.Id
					case index == 2 && item.Kind == "assertion":
						ids[11] = item.Id
					case index == 2 && item.Kind == "citation":
						ids[14] = item.Id
					case index == 3 && item.Kind == "assertion":
						ids[12] = item.Id
					case index == 14 && item.Kind == "assertion":
						ids[32] = item.Id
					}
				}
			}
			switch index + 1 {
			case 1:
				ids[8] = create(tree+"/events", fmt.Sprintf(`{"kind":"birth","subject":{"kind":"person","id":%q},"occurred":true,"place":{"placeId":%q}}`, ids[2], place), "event")
			case 2:
				event := decodeProjectResponse[httpapi.EventDetail](t, request("GET", tree+"/events/"+ids[8], "", nil, true), 200)
				for _, question := range event.Questions {
					kind, _ := question.Spec.Discriminator()
					if kind == "event_date" {
						ids[9] = question.Id
					}
					if kind == "event_place" {
						ids[10] = question.Id
						ids[13] = *event.Entry.Event.PlaceAssertionId
					}
				}
			case 14:
				res := request("POST", tree+"/families/"+family+"/changes", fmt.Sprintf(`{"reason":"Zweiter Pfad zum gemeinsamen Vorfahren","changes":[{"kind":"add_parentage","child":{"kind":"existing","personId":%q},"parent":{"kind":"existing","personId":%q},"parentageKind":"biological","prefer":true}]}`, ids[2], right), map[string]string{"Operation-Id": "", "If-Project-Revision": fmt.Sprint(revision)}, true)
				revision = decodeProjectResponse[httpapi.WriteReceipt](t, res, 200).Revision
			case 17:
				var graph httpapi.Graph
				decode(&graph)
				if len(graph.Nodes) != 5 || len(graph.ParentEdges) != 5 || !slices.ContainsFunc(graph.Nodes, func(n httpapi.GraphNode) bool {
					return n.Person.Id == shared && n.SharedAncestor
				}) {
					t.Fatalf("Ahnenimplex-Graph: %+v", graph)
				}
			case 25:
				// Simulate data from an existing redirected identity, independent of the deferred merge commands.
				if _, err := db.ExecContext(t.Context(), `INSERT INTO person_redirects(project_id,old_person_id,target_person_id,audit_id)
					SELECT ?,?,?,id FROM audit_log WHERE project_id=? AND revision=1`, project, alias, ids[2], project); err != nil {
					t.Fatal(err)
				}
			case 28, 29:
				var page httpapi.PersonPage
				decode(&page)
				if index+1 == 28 {
					if len(page.Items) != 2 || page.NextCursor == nil {
						t.Fatalf("Erste Personenseite: %+v", page)
					}
					cursor = *page.NextCursor
				} else if len(page.Items) != 1 || page.NextCursor != nil {
					t.Fatalf("Zweite Personenseite: %+v", page)
				}
			case 30:
				var page httpapi.SearchPage
				decode(&page)
				if len(page.Items) != 1 {
					t.Fatalf("Quellensuche: %+v", page)
				}
				hit, err := page.Items[0].AsSearchSourceHit()
				if err != nil || hit.Item.Id != source || hit.MatchedText != "Familienregister" {
					t.Fatalf("Quellentreffer: %+v (%v)", hit, err)
				}
			}
			t.Logf("%s: HTTP %d %s", example.Name, status, code)
		})
	}
	stopProcess(t, app, syscall.SIGTERM)
}

func seedWideReleaseGraph(t *testing.T, db *sql.DB, project string) string {
	t.Helper()
	focus := "01939cc9-0800-7001-8000-000000000000"
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, command := range []struct {
		sql  string
		args []any
	}{
		{`CREATE TEMP TABLE wide_nodes AS WITH RECURSIVE seq(n) AS (VALUES(0) UNION ALL SELECT n+1 FROM seq WHERE n<50001)
			SELECT n, printf('01939cc9-0800-7001-8000-%012x',n) AS person,
			printf('01939cc9-0800-7002-8000-%012x',n) AS question, printf('01939cc9-0800-7003-8000-%012x',n) AS assertion FROM seq`, nil},
		{`INSERT INTO persons(project_id,id) SELECT ?,person FROM wide_nodes`, []any{project}},
		{`INSERT INTO questions(project_id,id,person_id,kind,category,slot)
			SELECT ?,question,person,'parentage','biological',question FROM wide_nodes WHERE n>0`, []any{project}},
		{`INSERT INTO assertions(project_id,id,question_id,subject_person_id,subject_category,person_value_id,kind,is_preferred)
			SELECT ?,assertion,question,person,'biological',?,'parentage',1 FROM wide_nodes WHERE n>0`, []any{project, focus}},
	} {
		if _, err := tx.ExecContext(t.Context(), command.sql, command.args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	return focus
}
