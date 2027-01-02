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
	"syscall"
	"testing"
	"time"

	"radix.local/api/internal/database"
	"radix.local/api/internal/httpapi"
)

func TestEventWorkflowAcrossProcessRestart(t *testing.T) {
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
	project := call("POST", collection, `{"name":"Fiktiver historischer Release-Bestand"}`, 201)
	tree := project.Header.Get("Location")
	decodeProjectResponse[httpapi.WriteReceipt](t, project, 201)
	person := func(name string) string {
		t.Helper()
		return decodeProjectResponse[httpapi.WriteReceipt](t, call("POST", tree+"/persons",
			fmt.Sprintf(`{"names":[{"ref":"name","kind":"birth","name":{"full":%q}}]}`, name), 201), 201).Created[0].Id
	}
	first, second := person("Fiktive Ada"), person("Fiktiver Jan")
	family := call("POST", tree+"/families", fmt.Sprintf(`{"label":"Fiktiver Verband","changes":{"reason":"Fiktiv","changes":[{"kind":"add_episode","ref":"phase","partners":[{"kind":"existing","personId":%q},{"kind":"existing","personId":%q}]}]}}`, first, second), 201)
	familyPath := family.Header.Get("Location")
	familyReceipt := decodeProjectResponse[httpapi.WriteReceipt](t, family, 201)
	var episode string
	for _, ref := range familyReceipt.Created {
		if ref.Kind == "episode" {
			episode = ref.Id
		}
	}
	place := call("POST", tree+"/places", `{"displayNameIndex":1,"names":[{"kind":"current","name":"Falkenfeld"},{"kind":"historical","name":"Valckenfelt"}]}`, 201)
	placePath := place.Header.Get("Location")
	placeID := decodeProjectResponse[httpapi.WriteReceipt](t, place, 201).Created[0].Id
	birthBody := fmt.Sprintf(`{"kind":"birth","subject":{"kind":"person","id":%q},"occurred":true,"date":{"kind":"single","qualifier":"unqualified","originalText":"Anno 1780","start":{"calendar":"gregorian","year":1780}},"place":{"placeId":%q,"originalText":"  zu Valckenfelt  "}}`, first, placeID)
	replayRevision := fmt.Sprint(revision)
	birth := call("POST", tree+"/events", birthBody, 201)
	replayID := workflowOperation(operation)
	birthPath := birth.Header.Get("Location")
	birthReceipt := decodeProjectResponse[httpapi.WriteReceipt](t, birth, 201)
	detail := func(path string) httpapi.EventDetail {
		return decodeProjectResponse[httpapi.EventDetail](t, call("GET", path, "", 200), 200)
	}
	original := detail(birthPath)
	initialDate := original.Entry.Event.Date
	if initialDate == nil || initialDate.Projection == nil ||
		*initialDate.Projection.UpperDayExclusive-*initialDate.Projection.LowerDay != 366 {
		t.Fatalf("Jahrespräzision: %+v", initialDate)
	}
	var dateQuestion, placeQuestion string
	for _, q := range original.Questions {
		switch kind, _ := q.Spec.Discriminator(); kind {
		case "event_date":
			dateQuestion = q.Id
		case "event_place":
			placeQuestion = q.Id
		}
	}
	alt := func(question, body string) string {
		t.Helper()
		return decodeProjectResponse[httpapi.WriteReceipt](t, call("POST", tree+"/questions/"+question+"/assertions", body, 201), 201).Created[0].Id
	}
	alternativeDate := alt(dateQuestion, fmt.Sprintf(`{"value":{"kind":"event_date","date":{"kind":"single","qualifier":"approximate","originalText":"um 1781","start":{"calendar":"gregorian","year":1781}}},"supersedesId":%q,"reason":"Fiktiver Quellenwiderspruch"}`, *original.Entry.Event.DateAssertionId))
	alternativePlace := alt(placeQuestion, `{"value":{"kind":"event_place","place":{"originalText":"an der Fiktivmühle"}}}`)
	marriage := call("POST", tree+"/events", fmt.Sprintf(`{"kind":"marriage","subject":{"kind":"episode","id":%q},"occurred":true,"date":{"kind":"single","qualifier":"unqualified","originalText":"7 ventôse an V","start":{"calendar":"french_republican","year":5,"month":6,"day":7}},"place":{"placeId":%q}}`, episode, placeID), 201)
	marriagePath := marriage.Header.Get("Location")
	marriageID := decodeProjectResponse[httpapi.WriteReceipt](t, marriage, 201).Created[0].Id
	marriageDetail := detail(marriagePath)
	wantDay := time.Date(1797, 2, 25, 0, 0, 0, 0, time.UTC).Unix() / 86400
	if got := marriageDetail.Entry.Event.Date; got == nil || got.Projection == nil || *got.Projection.SortDay != wantDay {
		t.Fatalf("Republikanische Konkordanz: %+v", got)
	}
	decodeProjectResponse[httpapi.WriteReceipt](t, call("POST", tree+"/questions", fmt.Sprintf(`{"spec":{"kind":"participant","eventId":%q,"category":"partner"},"initialAssertion":{"kind":"participant","personId":%q},"preferInitial":true}`, marriageID, first), 201), 201)
	preference := fmt.Sprintf(`{"reason":"Fiktive Wahl","choices":[{"questionId":%q,"assertionId":%q},{"questionId":%q,"assertionId":%q}]}`, dateQuestion, alternativeDate, placeQuestion, alternativePlace)
	decodeProjectResponse[httpapi.WriteReceipt](t, call("POST", tree+"/preferences", preference, 200), 200)
	personPath := tree + "/persons/" + first
	snapshot := func() []any {
		t.Helper()
		p := decodeProjectResponse[httpapi.PersonDetail](t, call("GET", personPath, "", 200), 200)
		timeline := decodeProjectResponse[httpapi.TimelinePage](t, call("GET", personPath+"/timeline", "", 200), 200)
		b := detail(birthPath)
		if p.Person.Birth == nil || len(timeline.Items) != 2 || timeline.Items[0].Event.Id != b.Entry.Event.Id ||
			p.Person.Birth.DateAssertionId == nil || *p.Person.Birth.DateAssertionId != alternativeDate ||
			p.Person.Birth.PlaceAssertionId == nil || *p.Person.Birth.PlaceAssertionId != alternativePlace ||
			!reflect.DeepEqual(p.Person.Birth.Date, timeline.Items[0].Event.Date) || !reflect.DeepEqual(p.Person.Birth.Place, timeline.Items[0].Event.Place) ||
			len(b.Entry.Alternatives) != 2 {
			t.Fatal("Personenprofil, Ereignisdetail und Zeitleiste sind inkonsistent")
		}
		f := decodeProjectResponse[httpapi.FamilyDetail](t, call("GET", familyPath, "", 200), 200)
		place := decodeProjectResponse[httpapi.PlaceDetail](t, call("GET", placePath, "", 200), 200)
		names := decodeProjectResponse[httpapi.PlaceNamePage](t, call("GET", placePath+"/names", "", 200), 200)
		a := decodeProjectResponse[httpapi.Assertion](t, call("GET", tree+"/assertions/"+alternativeDate, "", 200), 200)
		if place.Place.DisplayName != "Valckenfelt" || len(names.Items) != 2 || a.SupersedesId == nil ||
			*a.SupersedesId != *original.Entry.Event.DateAssertionId || len(f.RecentEvents) != 1 || f.RecentEvents[0].Event.Id != marriageID {
			t.Fatal("Ort, Nachfolge oder Familienprojektion fehlt")
		}
		return []any{p, timeline, f, place, names, b, detail(marriagePath), a}
	}
	before := snapshot()
	blocked := decodeProjectResponse[httpapi.Problem](t, call("DELETE", placePath, "", 409), 409)
	if blocked.Code != httpapi.ProblemCodeDeleteBlocked {
		t.Fatalf("Ortslöschschutz: %+v", blocked)
	}
	stopProcess(t, app, syscall.SIGTERM)
	app, launch = start()
	cookie = getLocalCookie(t, client, launch)
	if after := snapshot(); !reflect.DeepEqual(before, after) {
		t.Fatal("Release-Workflow änderte die Projektionen nach Neustart")
	}
	replay := sendProjectRequest(t, client, launch, cookie, "POST", tree+"/events", birthBody, replayID, replayRevision)
	if replay.Header.Get("Location") != birthPath || !reflect.DeepEqual(decodeProjectResponse[httpapi.WriteReceipt](t, replay, 201), birthReceipt) {
		t.Fatal("Replay-Quittung weicht ab")
	}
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
	for query, want := range map[string]int64{
		"SELECT count(*) FROM pragma_foreign_key_check":              0,
		"SELECT count(*) FROM audit_log":                             revision,
		"SELECT count(*) FROM events":                                2,
		"SELECT count(*) FROM assertions WHERE place_id IS NOT NULL": 2,
	} {
		var got int64
		if err := db.QueryRowContext(t.Context(), query).Scan(&got); err != nil || got != want {
			t.Fatalf("%s = %d, erwartet %d: %v", query, got, want, err)
		}
	}
	t.Logf("%s, Jahrespräzision, alternative Befunde, Republikanische Konkordanz, gemeinsame Orte, Präferenzen, Neustart, Replay und SQLite geprüft. Revision %d.", "Fiktiver Familienbestand", revision)
}
