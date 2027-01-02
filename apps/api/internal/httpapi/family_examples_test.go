package httpapi

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFamilyContractExamplesOnRouter(t *testing.T) {
	a := openFamilyTestAPI(t)
	child, parent, partner := a.person("Fiktives Kind"), a.person("Fiktiver Elternteil"), a.person("Fiktive Partnerperson")
	family, _ := a.family("", episodeFixture("kontext"))
	question := createdKind(t, a.call("POST", "/questions", `{"spec":{"kind":"parentage","personId":"`+parent+`","category":"biological"}}`, 201), 201, "question")
	replacements := strings.NewReplacer(projectID(2), child, projectID(3), parent, projectID(4), partner, projectID(31), question)
	var alternative string
	var ran int
	for _, example := range loadExamples(t) {
		body := replacements.Replace(string(example.Request.Body))
		switch example.Name {
		case "Dasselbe Paar beginnt zwei getrennte Partnerschaftsepisoden":
			out := a.call("POST", family+"/changes", body, 200)
			receipt := parseResponse[WriteReceipt](t, out, 200)
			ids := map[string]string{}
			for _, created := range receipt.Created {
				if created.Kind == "episode" && created.Ref != nil {
					ids[*created.Ref] = created.Id
				}
			}
			if ids["erste"] == "" || ids["zweite"] == "" || ids["erste"] == ids["zweite"] {
				t.Fatalf("fehlende Episoden in Vertragsbeispiel: %+v", receipt)
			}
		case "Biologische und adoptive Elternschaft samt Inline-Person":
			out := a.call("POST", family+"/changes", body, 200)
			receipt := parseResponse[WriteReceipt](t, out, 200)
			var inlineName bool
			for _, created := range receipt.Created {
				inlineName = inlineName || (created.Kind == "assertion" && valueOr(created.Ref, "") == "name" && valueOr(created.ParentRef, "") == "otto")
			}
			if !inlineName || len(a.parentages(family, false)) != 2 {
				t.Fatalf("Inline-Person oder Elternschaft fehlt: %+v", receipt)
			}
		case "Zyklische Hypothese zunächst als Alternative speichern":
			alternative = createdKind(t, a.call("POST", "/questions/"+question+"/assertions", body, 201), 201, "assertion")
		case "Zyklus bei Auswahl ablehnen":
			if alternative == "" {
				t.Fatal("Hypothese für das Zyklusbeispiel fehlt")
			}
			body = strings.ReplaceAll(body, projectID(32), alternative)
			got := parseResponse[Problem](t, a.call("POST", "/preferences", body, 409), 409)
			var expected Problem
			if err := json.Unmarshal(example.Response.Body, &expected); err != nil {
				t.Fatal(err)
			}
			if got.Code != expected.Code || got.Cycle == nil || len(*got.Cycle) != len(*expected.Cycle) {
				t.Fatalf("Zyklusdiagnose zum Vertragsbeispiel: %+v", got)
			}
		default:
			continue
		}
		ran++
	}
	if ran != 4 {
		t.Fatalf("%d statt 4 Familien- und Präferenzbeispiele ausgeführt", ran)
	}
	graph := parseResponse[Graph](t, a.call("GET", "/graph?focus="+child, "", 200), 200)
	if len(graph.Nodes) != 4 || len(graph.ParentEdges) != 2 || len(graph.PartnerEdges) != 2 || len(graph.Families) != 1 {
		t.Fatalf("Graph aus Vertragsbeispielen: %+v", graph)
	}
	checkProblem(t, researchRequest(a.handler, a.cookie, "GET", a.tree+"/unbekannt", "", 0, 0), 404, ProblemCodeNotFound)
}
