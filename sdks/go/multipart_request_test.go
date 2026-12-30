package dropboxsign

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// Capture the actual HTTP request, including its computed Content-Length.
// Assertions run on the test goroutine after Execute returns.
func wireClient(t *testing.T, status int, contentType, response string) (*APIClient, <-chan *http.Request) {
	t.Helper()
	return replyClient(t, status, contentType, func(string) string { return response })
}

func uploadClient(t *testing.T) (*APIClient, <-chan *http.Request) {
	t.Helper()
	return replyClient(t, 200, "application/json", func(path string) string {
		switch path {
		case "/signature_request/send":
			return `{"signature_request":{}}`
		case "/signature_request/bulk_send_with_template":
			return `{"bulk_send_job":{}}`
		case "/api_app/id":
			return `{"api_app":{}}`
		case "/document/detect_fields":
			return `{"detection_result":{"document_hash":"sample","detection_mode":"annotations","page_count":1,"pages_analyzed":"all","detected_at":1,"form_fields_per_document":[],"form_field_groups":[],"warnings":[],"errors":[],"suggestions":[]}}`
		default:
			t.Errorf("unexpected upload path %q", path)
			return ""
		}
	})
}

func replyClient(t *testing.T, status int, contentType string, response func(string) string) (*APIClient, <-chan *http.Request) {
	t.Helper()
	requests := make(chan *http.Request, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if r.ContentLength != int64(len(body)) {
			t.Errorf("Content-Length %d, got %d bytes", r.ContentLength, len(body))
		}
		captured := r.Clone(context.Background())
		captured.Body = io.NopCloser(bytes.NewReader(body))
		select {
		case requests <- captured:
		default:
			t.Error("unexpected extra request")
		}
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, response(r.URL.Path))
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.Servers = ServerConfigurations{{URL: server.URL}}
	for operation := range cfg.OperationServers {
		cfg.OperationServers[operation] = cfg.Servers
	}
	return NewAPIClient(cfg), requests
}

func uploadFixture(t *testing.T, name, content string) *os.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func readMultipart(t *testing.T, req *http.Request, method, path string) {
	t.Helper()
	if req.Method != method || req.URL.Path != path {
		t.Fatalf("unexpected %s %s", req.Method, req.URL.Path)
	}
	media, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if err != nil || media != "multipart/form-data" || params["boundary"] == "" {
		t.Fatalf("invalid multipart content type %q", req.Header.Get("Content-Type"))
	}
	if err := req.ParseMultipartForm(1 << 20); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = req.MultipartForm.RemoveAll() })
}

func checkUpload(t *testing.T, req *http.Request, key, filename, content string) {
	t.Helper()
	parts := req.MultipartForm.File[key]
	if len(parts) != 1 || parts[0].Filename != filename {
		t.Fatalf("expected one %s upload named %q, got %v", key, filename, parts)
	}
	f, err := parts[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil || string(b) != content {
		t.Fatalf("%s upload: got %q, %v", key, b, err)
	}
}

// Compile against the public fields and setters, including optional scalars.
func TestUploadFieldTypes(t *testing.T) {
	var f *os.File
	files := []*os.File{}
	send := SignatureRequestSendRequest{Files: files}
	detect := DocumentFieldDetectionRequest{File: f}
	bulk := SignatureRequestBulkSendWithTemplateRequest{SignerFile: f}
	app := ApiAppUpdateRequest{CustomLogoFile: f}
	send.SetFiles(files)
	detect.SetFile(f)
	bulk.SetSignerFile(f)
	app.SetCustomLogoFile(f)
	for _, model := range []MappedNullable{send, detect, bulk, app} {
		values, err := model.ToMap()
		if err != nil {
			t.Fatal(err)
		}
		for _, field := range []string{"files", "file", "signer_file", "custom_logo_file"} {
			if _, ok := values[field]; ok {
				t.Errorf("empty %s serialized in %T", field, model)
			}
		}
	}
}

func TestMultipartSignatureRequest(t *testing.T) {
	client, requests := uploadClient(t)
	first := uploadFixture(t, "签名 sample.pdf", "%PDF-\x00\xff")
	empty := uploadFixture(t, "empty.pdf", "")
	signer := SubSignatureRequestSigner{Name: "Sam", EmailAddress: "sam@example.test"}
	signer.SetOrder(0)
	body := SignatureRequestSendRequest{
		Files:                 []*os.File{first, empty},
		Signers:               []SubSignatureRequestSigner{signer},
		FormFieldsPerDocument: mixedFormFields(),
		Metadata:              map[string]interface{}{"n": 0},
	}
	body.SetTitle("a \"quote\" & 雪")
	body.SetAllowDecline(false)
	body.SetExpiresAt(0)
	ctx := context.WithValue(context.Background(), ContextBasicAuth, BasicAuth{UserName: "synthetic"})
	for i := 0; i < 2; i++ {
		_, _, err := client.SignatureRequestAPI.SignatureRequestSend(ctx).SignatureRequestSendRequest(body).Execute()
		if err != nil {
			t.Fatal(err)
		}
		req := <-requests
		readMultipart(t, req, http.MethodPost, "/signature_request/send")
		if key, password, ok := req.BasicAuth(); !ok || key != "synthetic" || password != "" {
			t.Error("basic auth missing")
		}
		if len(req.MultipartForm.File) != 2 {
			t.Errorf("unexpected files %v", req.MultipartForm.File)
		}
		checkUpload(t, req, "files[0]", "签名 sample.pdf", "%PDF-\x00\xff")
		checkUpload(t, req, "files[1]", "empty.pdf", "")
		fields := req.MultipartForm.Value
		for k, expected := range map[string]string{"title": "a \"quote\" & 雪", "allow_decline": "false", "expires_at": "0", "metadata": `{"n":0}`} {
			if len(fields[k]) != 1 || fields[k][0] != expected {
				t.Errorf("%s: got %v, want %q", k, fields[k], expected)
			}
		}
		for _, k := range []string{"files", "file_urls", "test_mode"} {
			if _, ok := fields[k]; ok {
				t.Errorf("unexpected form value %s", k)
			}
		}
		var signers []map[string]any
		if err := json.Unmarshal([]byte(req.FormValue("signers")), &signers); err != nil || len(signers) != 1 || signers[0]["email_address"] != "sam@example.test" || signers[0]["order"] != float64(0) {
			t.Fatalf("invalid signer fields %v: %v", signers, err)
		}
		checkMixedFormFields(t, []byte(req.FormValue("form_fields_per_document")))
		for _, f := range body.Files {
			if _, err := f.Seek(0, io.SeekStart); err != nil {
				t.Fatalf("caller cannot rewind file: %v", err)
			}
		}
	}
}

func TestJSONWithoutUploads(t *testing.T) {
	client, requests := uploadClient(t)
	ctx := context.Background()
	for _, files := range [][]*os.File{nil, {}} {
		body := SignatureRequestSendRequest{Files: files, FileUrls: []string{"https://example.test/a.pdf"}}
		if _, _, err := client.SignatureRequestAPI.SignatureRequestSend(ctx).SignatureRequestSendRequest(body).Execute(); err != nil {
			t.Fatal(err)
		}
		verifyJSON(t, <-requests, "file_urls", `["https://example.test/a.pdf"]`, "files")
	}
	detect := DocumentFieldDetectionRequest{DetectionMode: "annotations"}
	detect.SetFileUrl("https://example.test/b.pdf")
	if _, _, err := client.DocumentAPI.DocumentDetectFields(ctx).DocumentFieldDetectionRequest(detect).Execute(); err != nil {
		t.Fatal(err)
	}
	verifyJSON(t, <-requests, "file_url", `"https://example.test/b.pdf"`, "file")
	app := ApiAppUpdateRequest{}
	app.SetName("Test")
	if _, _, err := client.ApiAppAPI.ApiAppUpdate(ctx, "id").ApiAppUpdateRequest(app).Execute(); err != nil {
		t.Fatal(err)
	}
	verifyJSON(t, <-requests, "name", `"Test"`, "custom_logo_file")
}

func verifyJSON(t *testing.T, req *http.Request, key, want, absent string) {
	t.Helper()
	if got := req.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("unexpected content type %q", got)
	}
	var body map[string]json.RawMessage
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body[absent]; ok || string(body[key]) != want {
		t.Errorf("expected %s=%s without %s, got %v", key, want, absent, body)
	}
}

func TestMultipartSingleFiles(t *testing.T) {
	client, requests := uploadClient(t)
	ctx := context.Background()
	detect := DocumentFieldDetectionRequest{File: uploadFixture(t, "doc.pdf", "pdf"), DetectionMode: "annotations"}
	if _, _, err := client.DocumentAPI.DocumentDetectFields(ctx).DocumentFieldDetectionRequest(detect).Execute(); err != nil {
		t.Fatal(err)
	}
	req := <-requests
	readMultipart(t, req, http.MethodPost, "/document/detect_fields")
	checkUpload(t, req, "file", "doc.pdf", "pdf")
	if req.FormValue("detection_mode") != "annotations" {
		t.Error("missing detection mode")
	}
	bulk := SignatureRequestBulkSendWithTemplateRequest{SignerFile: uploadFixture(t, "contacts.csv", "name,email_address\n"), TemplateIds: []string{"template"}}
	if _, _, err := client.SignatureRequestAPI.SignatureRequestBulkSendWithTemplate(ctx).SignatureRequestBulkSendWithTemplateRequest(bulk).Execute(); err != nil {
		t.Fatal(err)
	}
	req = <-requests
	readMultipart(t, req, http.MethodPost, "/signature_request/bulk_send_with_template")
	checkUpload(t, req, "signer_file", "contacts.csv", "name,email_address\n")
	if req.FormValue("template_ids") != `["template"]` {
		t.Error("missing template IDs")
	}
	app := ApiAppUpdateRequest{CustomLogoFile: uploadFixture(t, "brand.png", "\x89PNG")}
	if _, _, err := client.ApiAppAPI.ApiAppUpdate(ctx, "id").ApiAppUpdateRequest(app).Execute(); err != nil {
		t.Fatal(err)
	}
	req = <-requests
	readMultipart(t, req, http.MethodPut, "/api_app/id")
	checkUpload(t, req, "custom_logo_file", "brand.png", "\x89PNG")
	for _, f := range []*os.File{detect.File, bulk.SignerFile, app.CustomLogoFile} {
		if _, err := f.Stat(); err != nil {
			t.Errorf("caller lost handle: %v", err)
		}
	}
}

func TestInvalidUploadsFailBeforeDispatch(t *testing.T) {
	client, requests := uploadClient(t)
	ctx := context.Background()
	f := uploadFixture(t, "doc.pdf", "pdf")
	closed := uploadFixture(t, "closed.pdf", "")
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	for _, body := range []SignatureRequestSendRequest{
		{Files: []*os.File{f, nil}},
		{Files: []*os.File{closed}},
		{Files: []*os.File{f}, FileUrls: []string{"https://example.test/a.pdf"}},
	} {
		if _, resp, err := client.SignatureRequestAPI.SignatureRequestSend(ctx).SignatureRequestSendRequest(body).Execute(); err == nil || resp != nil {
			t.Error("invalid file array accepted")
		}
	}
	detect := DocumentFieldDetectionRequest{File: f, DetectionMode: "annotations"}
	detect.SetFileUrl("https://example.test/a.pdf")
	if _, resp, err := client.DocumentAPI.DocumentDetectFields(ctx).DocumentFieldDetectionRequest(detect).Execute(); err == nil || resp != nil {
		t.Error("file with file_url accepted")
	}
	bulk := SignatureRequestBulkSendWithTemplateRequest{SignerFile: f, SignerList: []SubBulkSignerList{{}}}
	if _, resp, err := client.SignatureRequestAPI.SignatureRequestBulkSendWithTemplate(ctx).SignatureRequestBulkSendWithTemplateRequest(bulk).Execute(); err == nil || resp != nil {
		t.Error("signer_file with signer_list accepted")
	}
	if len(requests) != 0 {
		t.Error("invalid request dispatched")
	}
}

func TestDownloadOwnershipAndConflict(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	ctx := context.Background()
	pdf := "%PDF-\x00\xff"
	client, _ := wireClient(t, 200, "application/pdf", pdf)
	f, _, err := client.SignatureRequestAPI.SignatureRequestFiles(ctx, "id").Execute()
	if err != nil || f == nil {
		t.Fatalf("download failed: %v", err)
	}
	data, err := io.ReadAll(f)
	if err != nil || string(data) != pdf {
		t.Errorf("downloaded %q: %v", data, err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(f.Name()); err != nil {
		t.Fatal(err)
	}

	conflict := `{"error":{"error_name":"not_ready","error_msg":"In progress"}}`
	client, _ = wireClient(t, 409, "application/json", conflict)
	f, resp, err := client.SignatureRequestAPI.SignatureRequestFiles(ctx, "id").Execute()
	var apiErr *GenericOpenAPIError
	if !errors.As(err, &apiErr) || f != nil || resp == nil || resp.StatusCode != 409 || string(apiErr.Body()) != conflict {
		t.Fatalf("expected 409 JSON error without a file: %v", err)
	}
	if model, ok := apiErr.Model().(ErrorResponse); !ok || model.Error.ErrorName != "not_ready" {
		t.Errorf("missing typed error: %v", apiErr.Model())
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
		t.Errorf("temporary download leak %v: %v", entries, err)
	}
}

func TestMultipartOptionalFields(t *testing.T) {
	client, requests := uploadClient(t)
	body := SignatureRequestSendRequest{
		Files:    []*os.File{uploadFixture(t, "a.pdf", "sample")},
		FileUrls: []string{},
	}
	body.SetExpiresAtNil()
	body.SetTitle("null")
	if _, _, err := client.SignatureRequestAPI.SignatureRequestSend(context.Background()).SignatureRequestSendRequest(body).Execute(); err != nil {
		t.Fatal(err)
	}
	req := <-requests
	readMultipart(t, req, http.MethodPost, "/signature_request/send")
	for _, key := range []string{"expires_at", "file_urls"} {
		if _, ok := req.MultipartForm.Value[key]; ok {
			t.Errorf("unexpected %s", key)
		}
	}
	if req.FormValue("title") != "null" {
		t.Error("literal string null was lost")
	}
	serialized, err := json.Marshal(body)
	if err != nil || !bytes.Contains(serialized, []byte(`"expires_at":null`)) {
		t.Fatalf("explicit null lost in JSON: %s, %v", serialized, err)
	}
}

func TestCancelledUpload(t *testing.T) {
	client, requests := uploadClient(t)
	f := uploadFixture(t, "untouched.pdf", "sample")
	body := SignatureRequestSendRequest{Files: []*os.File{f}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, resp, err := client.SignatureRequestAPI.SignatureRequestSend(ctx).SignatureRequestSendRequest(body).Execute()
	if !errors.Is(err, context.Canceled) || resp != nil || len(requests) != 0 {
		t.Fatalf("cancelled upload: %v %v", resp, err)
	}
	if _, err := (transferReader{ctx, f}).Read(make([]byte, 4)); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled read: %v", err)
	}
	if offset, err := f.Seek(0, io.SeekCurrent); err != nil || offset != 0 {
		t.Fatalf("offset %d: %v", offset, err)
	}
}
