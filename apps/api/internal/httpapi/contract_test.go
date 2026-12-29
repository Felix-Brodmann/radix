package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/legacy"
	"github.com/go-chi/chi/v5"
)

const contractFile = "../../../../openapi/openapi.yaml"

type wireExample struct {
	Name           string
	OperationID    string
	InvalidRequest bool
	Request        struct {
		Method  string
		Path    string
		Headers map[string]string
		Body    json.RawMessage
	}
	Response struct {
		Status  int
		Headers map[string]string
		Body    json.RawMessage
	}
}

func loadContract(t *testing.T) *openapi3.T {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromFile(contractFile)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestOpenAPIDocument(t *testing.T) {
	doc := loadContract(t)
	if err := doc.Validate(t.Context(), openapi3.EnableSchemaFormatValidation()); err != nil {
		t.Fatal(err)
	}
	ids := make(map[string]bool)
	for path, item := range doc.Paths.Map() {
		for method, operation := range item.Operations() {
			role := operation.Extensions["x-radix-role"]
			switch role {
			case "session", "viewer", "editor", "owner":
			default:
				t.Errorf("%s %s has no recognized minimum role: %v", method, path, role)
			}
			if operation.OperationID == "" || ids[operation.OperationID] {
				t.Errorf("%s %s has an empty or duplicated operation ID: %q", method, path, operation.OperationID)
			}
			ids[operation.OperationID] = true
			for code, response := range operation.Responses.Map() {
				status, err := strconv.Atoi(code)
				if err == nil && status >= 400 && response.Value.Content.Get("application/problem+json") == nil {
					t.Errorf("%s %s status %d lacks Problem Details", method, path, status)
				}
			}
		}
	}
	t.Logf("Validated %d operations on %d paths", len(ids), doc.Paths.Len())
}

func loadExamples(t *testing.T) []wireExample {
	t.Helper()
	raw, err := os.ReadFile("../../../../openapi/examples/workflows.json")
	if err != nil {
		t.Fatal(err)
	}
	var examples []wireExample
	if err := json.Unmarshal(raw, &examples); err != nil {
		t.Fatal(err)
	}
	if len(examples) == 0 {
		t.Fatal("missing workflow examples")
	}
	return examples
}

func (example wireExample) request() *http.Request {
	request := httptest.NewRequest(example.Request.Method, example.Request.Path, bytes.NewReader(example.Request.Body))
	if len(example.Request.Body) > 0 {
		request.Header.Set("Content-Type", "application/json")
	}
	for key, value := range example.Request.Headers {
		request.Header.Set(key, value)
	}
	return request
}

func requestInput(t *testing.T, router routers.Router, request *http.Request) *openapi3filter.RequestValidationInput {
	t.Helper()
	route, pathParams, err := router.FindRoute(request)
	if err != nil {
		t.Fatal(err)
	}
	return &openapi3filter.RequestValidationInput{
		Request: request, PathParams: pathParams, Route: route,
		Options: &openapi3filter.Options{
			AuthenticationFunc:  openapi3filter.NoopAuthenticationFunc,
			SkipSettingDefaults: true, RejectWhenRequestBodyNotSpecified: true,
			SchemaValidationOptions: []openapi3.SchemaValidationOption{openapi3.EnableFormatValidation()},
		},
	}
}

func validateResponse(t *testing.T, request *openapi3filter.RequestValidationInput, status int, headers http.Header, body []byte) {
	t.Helper()
	input := (&openapi3filter.ResponseValidationInput{
		RequestValidationInput: request, Status: status, Header: headers,
		Options: &openapi3filter.Options{
			IncludeResponseStatus:   true,
			SchemaValidationOptions: []openapi3.SchemaValidationOption{openapi3.EnableFormatValidation()},
		},
	}).SetBodyBytes(body)
	if err := openapi3filter.ValidateResponse(t.Context(), input); err != nil {
		t.Fatal(err)
	}
	if status >= 400 {
		var problem Problem
		if err := json.Unmarshal(body, &problem); err != nil {
			t.Fatal(err)
		}
		if problem.Status != status || problem.Type != "/api/problems/"+string(problem.Code) {
			t.Fatalf("Problem disagrees with HTTP status or type: %+v", problem)
		}
		codes, _ := request.Route.Operation.Responses.Status(status).Value.Extensions["x-radix-problem-codes"].([]any)
		if !slices.Contains(codes, any(string(problem.Code))) {
			t.Fatalf("problem code %q is not documented for status %d", problem.Code, status)
		}
	}
}

func TestWorkflowExamples(t *testing.T) {
	router, err := legacy.NewRouter(loadContract(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, example := range loadExamples(t) {
		t.Run(example.Name, func(t *testing.T) {
			input := requestInput(t, router, example.request())
			if input.Route.Operation.OperationID != example.OperationID {
				t.Fatalf("matched %s, expected %s", input.Route.Operation.OperationID, example.OperationID)
			}
			err := openapi3filter.ValidateRequest(t.Context(), input)
			if example.InvalidRequest && err == nil {
				t.Fatal("accepted an invalid HTTP request")
			}
			if !example.InvalidRequest && err != nil {
				t.Fatal(err)
			}
			headers := make(http.Header)
			for name, value := range example.Response.Headers {
				headers.Set(name, value)
			}
			content := "application/json"
			if example.Response.Status >= 400 {
				content = "application/problem+json"
			}
			headers.Set("Content-Type", content)
			validateResponse(t, input, example.Response.Status, headers, example.Response.Body)
		})
	}
}

// Probe methods use fixtures. No records are created and there is no production handler.
type transportProbe struct {
	StrictServerInterface
	t *testing.T
}

func (p transportProbe) CreatePerson(_ context.Context, request CreatePersonRequestObject) (CreatePersonResponseObject, error) {
	if request.Body == nil || len(request.Body.Names) != 2 || request.Params.IfProjectRevision != 11 || request.Params.OperationId == "" {
		p.t.Fatalf("unexpected generated request: %+v", request)
	}
	for _, example := range loadExamples(p.t) {
		if example.OperationID == "createPerson" && example.Response.Status == http.StatusCreated {
			var body WriteReceipt
			if err := json.Unmarshal(example.Response.Body, &body); err != nil {
				p.t.Fatal(err)
			}
			return CreatePerson201JSONResponse{Body: body, Headers: CreatePerson201ResponseHeaders{
				Location: example.Response.Headers["Location"], ProjectRevision: body.Revision,
			}}, nil
		}
	}
	p.t.Fatal("missing create person fixture")
	return nil, nil
}

func (p transportProbe) ChangePreferences(_ context.Context, request ChangePreferencesRequestObject) (ChangePreferencesResponseObject, error) {
	if request.Body == nil || len(request.Body.Choices) != 1 || !request.Body.Choices[0].AssertionId.IsNull() {
		p.t.Fatalf("the generated decoder lost explicit null: %+v", request.Body)
	}
	return ChangePreferences409ApplicationProblemPlusJSONResponse{
		Problem409ApplicationProblemPlusJSONResponse: Problem409ApplicationProblemPlusJSONResponse{
			Type: "/api/problems/preference_cycle", Status: http.StatusConflict,
			Title: "Probeantwort mit Konflikt", Code: ProblemCodePreferenceCycle,
		},
	}, nil
}

const testTree = "01939cc9-0800-7000-8000-000000000001"
const testOperation = "01939cc9-0800-7000-8000-00000000005b"
const testMediaContent = "Synthetischer Registereintrag"

func (p transportProbe) UploadMedia(_ context.Context, request UploadMediaRequestObject) (UploadMediaResponseObject, error) {
	if request.Body == nil || request.TreeId != testTree || request.Params.IfProjectRevision != 11 {
		p.t.Fatalf("unexpected generated upload request: %+v", request)
	}
	part, err := request.Body.NextPart()
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(part)
	if err != nil {
		return nil, err
	}
	if part.FormName() != "file" || part.FileName() != "register.txt" || string(data) != testMediaContent {
		p.t.Fatalf("multipart file part was changed: %q, %q, %q", part.FormName(), part.FileName(), data)
	}
	return UploadMedia201JSONResponse{
		Body: WriteReceipt{Revision: 12, AuditId: testOperation,
			Created: []CreatedRef{{Kind: ObjectKindMedia, Id: testOperation}}, Affected: []ResourceRef{}},
		Headers: UploadMedia201ResponseHeaders{ProjectRevision: 12, Location: "/api/v1/trees/" + testTree + "/media/" + testOperation},
	}, nil
}

func TestGeneratedChiMultipart(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "register.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(part, testMediaContent); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/trees/"+testTree+"/media", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("If-Project-Revision", "11")
	request.Header.Set("Operation-Id", testOperation)
	router, err := legacy.NewRouter(loadContract(t))
	if err != nil {
		t.Fatal(err)
	}
	input := requestInput(t, router, request)
	if err := openapi3filter.ValidateRequest(t.Context(), input); err != nil {
		t.Fatal(err)
	}
	handler := HandlerWithOptions(NewStrictHandler(transportProbe{t: t}, nil), ChiServerOptions{BaseURL: "/api/v1"})
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, request)
	if result.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", result.Code, result.Body)
	}
	validateResponse(t, input, result.Code, result.Header(), result.Body.Bytes())
}

func TestGeneratedChiTransport(t *testing.T) {
	router, err := legacy.NewRouter(loadContract(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, example := range loadExamples(t) {
		var wantStatus int
		switch example.Name {
		case "Person mit zwei Namensformen":
			wantStatus = http.StatusCreated
		case "Präferenz ausdrücklich aufheben":
			wantStatus = http.StatusConflict
		default:
			continue
		}
		t.Run(example.Name, func(t *testing.T) {
			handler := HandlerWithOptions(NewStrictHandler(transportProbe{t: t}, nil), ChiServerOptions{
				BaseURL: "/api/v1", BaseRouter: chi.NewRouter(),
			})
			result := httptest.NewRecorder()
			handler.ServeHTTP(result, example.request())
			if result.Code != wantStatus {
				t.Fatalf("status %d, want %d: %s", result.Code, wantStatus, result.Body)
			}
			validateResponse(t, requestInput(t, router, example.request()), result.Code, result.Header(), result.Body.Bytes())
			if wantStatus == http.StatusCreated && result.Header().Get("Location") != example.Response.Headers["Location"] {
				t.Fatalf("unexpected Location %q", result.Header().Get("Location"))
			}
		})
	}
}

func TestGeneratedNullableAndDiscriminator(t *testing.T) {
	var selection PreferenceChoice
	if err := json.Unmarshal([]byte(`{"questionId":"placeholder"}`), &selection); err != nil {
		t.Fatal(err)
	}
	if selection.AssertionId.IsSpecified() {
		t.Fatal("omitted choice became specified")
	}
	if err := json.Unmarshal([]byte(`{"assertionId":null}`), &selection); err != nil || !selection.AssertionId.IsNull() {
		t.Fatalf("explicit null was lost: %v", err)
	}
	if err := json.Unmarshal([]byte(`{"assertionId":"01939cc9-0800-7000-8000-00000000000a"}`), &selection); err != nil || selection.AssertionId.IsNull() || !selection.AssertionId.IsSpecified() {
		t.Fatalf("explicit UUID was lost: %v", err)
	}

	var value AssertionValue
	if err := json.Unmarshal([]byte(`{"kind":"event_date","date":{"kind":"unknown","qualifier":"unqualified"}}`), &value); err != nil {
		t.Fatal(err)
	}
	variant, err := value.AsEventDateValue()
	if err != nil {
		t.Fatal(err)
	}
	unknown, err := variant.Date.AsHistoricalUnknown()
	if err != nil || string(unknown.Kind) != "unknown" {
		t.Fatalf("nested discriminated value was lost: %+v, %v", unknown, err)
	}
}

func TestStage40ContractRefinements(t *testing.T) {
	doc := loadContract(t)

	// F-02: ProjectActivity (viewer overview) must NOT expose actorUserId or reason; AuditEntry (owner /activity) must.
	projAct := doc.Components.Schemas["ProjectActivity"].Value
	if _, leaked := projAct.Properties["actorUserId"]; leaked {
		t.Fatal("ProjectActivity must not expose actorUserId")
	}
	if _, leaked := projAct.Properties["reason"]; leaked {
		t.Fatal("ProjectActivity must not expose reason")
	}
	auditEntry := doc.Components.Schemas["AuditEntry"].Value
	if _, ok := auditEntry.Properties["actorUserId"]; !ok {
		t.Fatal("AuditEntry missing actorUserId")
	}
	if _, ok := auditEntry.Properties["reason"]; !ok {
		t.Fatal("AuditEntry missing reason")
	}
	if ref := doc.Components.Schemas["ActivityPage"].Value.Properties["items"].Value.Items.Ref; ref != "#/components/schemas/AuditEntry" {
		t.Fatalf("ActivityPage items ref = %q, want AuditEntry", ref)
	}

	// F-05: ObjectKind includes person_redirect (also verified via generated Go constant).
	if ObjectKindPersonRedirect != "person_redirect" {
		t.Fatalf("unexpected ObjectKindPersonRedirect: %q", ObjectKindPersonRedirect)
	}

	// F-07: listPlaceHierarchies typo fixed, Problem405 + Allow + CacheControlNoStore present.
	op := doc.Paths.Value("/trees/{treeId}/places/{placeId}/hierarchies").Get
	if op.OperationID != "listPlaceHierarchies" {
		t.Fatalf("operationId = %q, want listPlaceHierarchies", op.OperationID)
	}
	var _ func(StrictServerInterface, context.Context, ListPlaceHierarchiesRequestObject) (ListPlaceHierarchiesResponseObject, error) = StrictServerInterface.ListPlaceHierarchies
	if doc.Components.Responses["Problem405"] == nil {
		t.Fatal("missing Problem405 component response")
	}
	if doc.Components.Headers["Allow"] == nil || doc.Components.Headers["CacheControlNoStore"] == nil {
		t.Fatal("missing Allow or CacheControlNoStore component header")
	}
}
