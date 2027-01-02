package main

import (
	"database/sql"
	"fmt"
	"net/http"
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
)

func TestFamilyWorkflowAcrossProcessRestart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX signal lifecycle")
	}
	dir := filepath.Join(t.TempDir(), "data")
	start := func() (*exec.Cmd, *url.URL) {
		t.Helper()
		if binary := os.Getenv("RADIX_RELEASE_BINARY"); binary != "" {
			app, launch, _ := awaitProcess(t, exec.Command(binary, "--data-dir", dir, "--listen", "127.0.0.1:0", "--no-browser"))
			t.Log("CGO-freies Release-Binary gestartet")
			return app, launch
		}
		app, launch, _ := startProcess(t, dir)
		return app, launch
	}
	app, launch := start()
	client := &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	cookie := getLocalCookie(t, client, launch)
	const collection = "/api/v1/trees"
	var revision int64
	var operation int
	call := func(method, path, body string, status int) *http.Response {
		t.Helper()
		id, rev := "", ""
		if method != "GET" {
			operation++
			id = workflowOperation(operation)
			if path != collection {
				rev = fmt.Sprint(revision)
			}
		}
		out := sendProjectRequest(t, client, launch, cookie, method, path, body, id, rev)
		if out.StatusCode == status && status < 300 && method != "GET" {
			revision++
			if got := out.Header.Get("Project-Revision"); got != fmt.Sprint(revision) {
				t.Fatalf("Revision %s statt %d", got, revision)
			}
		}
		return out
	}
	post := call("POST", collection, `{"name":"Fiktiver Release-Familienbestand"}`, 201)
	tree := post.Header.Get("Location")
	decodeProjectResponse[httpapi.WriteReceipt](t, post, 201)
	person := func(name string) string {
		t.Helper()
		body := fmt.Sprintf(`{"names":[{"ref":"name","kind":"birth","name":{"full":%q}}]}`, name)
		response := call("POST", tree+"/persons", body, 201)
		return decodeProjectResponse[httpapi.WriteReceipt](t, response, 201).Created[0].Id
	}
	grand := person("Fiktive Generation I")
	mother, otherParent, adopt := person("Fiktive Generation II A"), person("Fiktive Generation II B"), person("Fiktive Generation II C")
	child, sibling := person("Fiktive Generation III A"), person("Fiktive Generation III B")
	ref := func(id string) string { return fmt.Sprintf(`{"kind":"existing","personId":%q}`, id) }
	edge := func(parent, child, kind string) string {
		return fmt.Sprintf(`{"kind":"add_parentage","child":%s,"parent":%s,"parentageKind":%q,"prefer":true}`, ref(child), ref(parent), kind)
	}
	episode := func(name string, people ...string) string {
		for i, id := range people {
			people[i] = ref(id)
		}
		return fmt.Sprintf(`{"kind":"add_episode","ref":%q,"partners":[%s]}`, name, strings.Join(people, ","))
	}
	bundle := func(changes ...string) string {
		return fmt.Sprintf(`{"reason":"Synthetischer Freigabetest","changes":[%s]}`, strings.Join(changes, ","))
	}
	body := `{"label":"Fiktiver Mehrgenerationenverband","changes":` + bundle(
		edge(grand, mother, "biological"), edge(mother, child, "biological"), edge(otherParent, child, "biological"),
		edge(mother, sibling, "biological"), edge(otherParent, sibling, "biological"),
		episode("erste", mother, otherParent)) + `}`
	createRev := fmt.Sprint(revision)
	created := call("POST", tree+"/families", body, 201)
	createOp := workflowOperation(operation)
	family := created.Header.Get("Location")
	receipt := decodeProjectResponse[httpapi.WriteReceipt](t, created, 201)
	decodeProjectResponse[httpapi.WriteReceipt](t, call("POST", family+"/changes", bundle(
		episode("wiederheirat", mother, otherParent), episode("weitere", mother, adopt), edge(adopt, child, "adoptive")), 200), 200)

	getClaims := func() httpapi.FamilyParentagePage {
		t.Helper()
		return decodeProjectResponse[httpapi.FamilyParentagePage](t, call("GET", family+"/parentages?includeAlternatives=true", "", 200), 200)
	}
	var grandQuestion, previous, otherQuestion string
	for _, claim := range getClaims().Items {
		p, _ := claim.Parent.AsKnownParent()
		if claim.ChildId == mother && p.PersonId == grand {
			grandQuestion = claim.QuestionId
		}
		if claim.ChildId == child && p.PersonId == otherParent {
			otherQuestion, previous = claim.QuestionId, claim.AssertionId
		}
	}
	if grandQuestion == "" || otherQuestion == "" {
		t.Fatal("Elternfragen fehlen im Familienkontext")
	}
	alternative := func(question, parent, predecessor string) string {
		t.Helper()
		supersedes := ""
		if predecessor != "" {
			supersedes = fmt.Sprintf(`,"supersedesId":%q,"reason":"Fiktive Nachfolge"`, predecessor)
		}
		response := call("POST", tree+"/questions/"+question+"/assertions", fmt.Sprintf(`{"value":{"kind":"parentage","parent":{"kind":"known","personId":%q}}%s}`, parent, supersedes), 201)
		return decodeProjectResponse[httpapi.WriteReceipt](t, response, 201).Created[0].Id
	}
	newParent := alternative(otherQuestion, adopt, previous)
	cycle := alternative(grandQuestion, child, "")
	decodeProjectResponse[httpapi.WriteReceipt](t, call("POST", family+"/changes",
		bundle(fmt.Sprintf(`{"kind":"attach_parentage","assertionId":%q}`, newParent), fmt.Sprintf(`{"kind":"attach_parentage","assertionId":%q}`, cycle)), 200), 200)
	preference := func(question, assertion string, status int) *http.Response {
		t.Helper()
		return call("POST", tree+"/preferences", fmt.Sprintf(`{"reason":"Fiktive Auswahl","choices":[{"questionId":%q,"assertionId":%q}]}`, question, assertion), status)
	}
	decodeProjectResponse[httpapi.WriteReceipt](t, preference(otherQuestion, newParent, 200), 200)
	failure := decodeProjectResponse[httpapi.Problem](t, preference(grandQuestion, cycle, 409), 409)
	if failure.Code != httpapi.ProblemCodePreferenceCycle || failure.Cycle == nil || len(*failure.Cycle) != 2 {
		t.Fatalf("Zyklusdiagnose fehlt: %+v", failure)
	}
	for _, id := range []string{child, sibling} {
		decodeProjectResponse[httpapi.WriteReceipt](t, call("POST", tree+"/questions", fmt.Sprintf(`{"spec":{"kind":"bio_coverage","personId":%q},"initialAssertion":{"kind":"bio_coverage","complete":true},"preferInitial":true}`, id), 201), 201)
	}
	getFamily := func() httpapi.FamilyDetail {
		t.Helper()
		return decodeProjectResponse[httpapi.FamilyDetail](t, call("GET", family, "", 200), 200)
	}
	getSiblings := func() httpapi.SiblingPage {
		t.Helper()
		return decodeProjectResponse[httpapi.SiblingPage](t, call("GET", tree+"/persons/"+child+"/siblings", "", 200), 200)
	}
	families, claims, siblings := getFamily(), getClaims(), getSiblings()
	if len(families.Episodes) != 3 || len(claims.Items) != 8 || len(siblings.Items) != 1 || siblings.Items[0].Person.Id != sibling || siblings.Items[0].Relationship != "half" {
		t.Fatalf("Familien- und Geschwisterprojektion: %+v %+v %+v", families, claims, siblings)
	}
	for _, claim := range claims.Items {
		if (claim.AssertionId == newParent && !claim.Preferred) || ((claim.AssertionId == cycle || claim.AssertionId == previous) && claim.Preferred) {
			t.Fatalf("Projektionspräferenz: %+v", claim)
		}
	}
	stopProcess(t, app, syscall.SIGTERM)
	app, launch = start()
	decodeProjectResponse[httpapi.Problem](t, call("GET", family, "", 401), 401)
	cookie = getLocalCookie(t, client, launch)
	if !reflect.DeepEqual(families, getFamily()) || !reflect.DeepEqual(claims, getClaims()) || !reflect.DeepEqual(siblings, getSiblings()) {
		t.Fatal("Neustart änderte Beziehung, Präferenz oder Geschwisterprojektion")
	}
	replay := sendProjectRequest(t, client, launch, cookie, "POST", tree+"/families", body, createOp, createRev)
	if replay.Header.Get("Location") != family || !reflect.DeepEqual(receipt, decodeProjectResponse[httpapi.WriteReceipt](t, replay, 201)) {
		t.Fatal("abweichende Familienquittung nach Neustart")
	}
	blocked := decodeProjectResponse[httpapi.Problem](t, call("DELETE", family, "", 409), 409)
	if blocked.Code != httpapi.ProblemCodeDeleteBlocked || blocked.Blockers == nil {
		t.Fatalf("historischer Löschschutz: %+v", blocked)
	}
	blocked = decodeProjectResponse[httpapi.Problem](t, call("DELETE", tree+"/persons/"+mother, "", 409), 409)
	if blocked.Code != httpapi.ProblemCodeDeleteBlocked {
		t.Fatalf("Löschschutz der verknüpften Person: %+v", blocked)
	}
	empty := call("POST", family+"/episodes", `{"label":"Entfernbare fiktive Episode"}`, 201)
	emptyPath := empty.Header.Get("Location")
	decodeProjectResponse[httpapi.WriteReceipt](t, empty, 201)
	decodeProjectResponse[httpapi.WriteReceipt](t, call("DELETE", emptyPath, "", 200), 200)
	decodeProjectResponse[httpapi.Problem](t, call("GET", emptyPath, "", 404), 404)
	stopProcess(t, app, syscall.SIGTERM)

	file := url.URL{Scheme: "file", Path: filepath.Join(dir, database.Filename), RawQuery: "mode=ro"}
	db, err := sql.Open("sqlite", file.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var integrity string
	if err := db.QueryRowContext(t.Context(), "PRAGMA integrity_check").Scan(&integrity); err != nil || integrity != "ok" {
		t.Fatalf("SQLite-Integrität %q: %v", integrity, err)
	}
	for _, check := range []struct {
		query string
		want  int64
	}{
		{"SELECT count(*) FROM pragma_foreign_key_check", 0},
		{"SELECT count(*) FROM audit_log", revision},
		{`WITH RECURSIVE paths(origin,node) AS (
			SELECT parent_id,child_id FROM preferred_parent_edges UNION
			SELECT p.origin,e.child_id FROM paths p JOIN preferred_parent_edges e ON e.parent_id=p.node
		) SELECT count(*) FROM paths WHERE origin=node`, 0},
	} {
		var got int64
		if err := db.QueryRowContext(t.Context(), check.query).Scan(&got); err != nil || got != check.want {
			t.Fatalf("SQLite %s ergab %d statt %d: %v", check.query, got, check.want, err)
		}
	}
	t.Logf("Drei Generationen, drei Episoden, biologische und adoptive Kanten, widersprüchliche Varianten, Zyklus, Geschwister, Neustart, Replay, Löschung und SQLite geprüft. Revision %d.", revision)
}
