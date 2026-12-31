package dropboxsign

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestRequiredResultAndNoContent(t *testing.T) {
	ctx := context.Background()
	for _, body := range []string{"", "  ", "null", " null\n"} {
		client, _ := wireClient(t, 200, "application/json", body)
		account, resp, err := client.AccountAPI.AccountGet(ctx).Execute()
		var apiErr *GenericOpenAPIError
		if account != nil || resp == nil || resp.StatusCode != 200 || !errors.As(err, &apiErr) || string(apiErr.Body()) != body {
			t.Fatalf("accountGet accepted %q or lost response: %v", body, err)
		}
	}
	client, _ := wireClient(t, 204, "", "")
	if resp, err := client.TemplateAPI.TemplateDelete(ctx, "id").Execute(); err != nil || resp.StatusCode != 204 {
		t.Fatalf("204 should be valid for a no-result operation: %v", err)
	}
}

func TestDownloadMediaAndLength(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	for _, tc := range []struct {
		media, body string
		valid       bool
	}{
		{"application/pdf", "", false},
		{"text/html", "<html>bad gateway</html>", false},
		{"application/json", `{"error":"expired"}`, false},
		{"", "\xff", false},
		{"application/zip; name=archive.zip", "PK\x03\x04", true},
		{"application/octet-stream", "\xff\x00\x01", true},
	} {
		client, _ := wireClient(t, 200, tc.media, tc.body)
		f, resp, err := client.SignatureRequestAPI.SignatureRequestFiles(context.Background(), "id").Execute()
		if resp == nil || resp.StatusCode != 200 {
			t.Fatalf("lost response for %s", tc.media)
		}
		if tc.valid {
			if err != nil || f == nil {
				t.Fatalf("expected %s: %v", tc.media, err)
			}
			data, err := io.ReadAll(f)
			if err != nil || string(data) != tc.body {
				t.Errorf("wrong file contents %q: %v", data, err)
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(f.Name()); err != nil {
				t.Fatal(err)
			}
		} else {
			var apiErr *GenericOpenAPIError
			if f != nil || !errors.As(err, &apiErr) || string(apiErr.Body()) != tc.body {
				t.Fatalf("invalid download %s: %v", tc.media, err)
			}
		}
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("leaked files %v: %v", entries, err)
	}
}

func TestResponseErrors(t *testing.T) {
	for _, tc := range []struct {
		code                 int
		media, body, message string
		typed                bool
	}{
		{400, "application/json", `{"error":{"error_name":"invalid","error_msg":"Check value","error_path":"signers[0]"}}`, "400 Bad Request: invalid (signers[0]): Check value", true},
		{400, "application/json", "", "400 Bad Request", false},
		{400, "application/json", "null", "400 Bad Request", false},
		{400, "application/json", `{"error":null}`, "400 Bad Request", false},
		{403, "text/html", "<html>sensitive</html>", "403 Forbidden", false},
		{500, "application/json", "unexpected secret", "500 Internal Server Error", false},
	} {
		client, _ := wireClient(t, tc.code, tc.media, tc.body)
		_, resp, err := client.AccountAPI.AccountGet(context.Background()).Execute()
		var apiErr *GenericOpenAPIError
		if resp == nil || resp.StatusCode != tc.code || !errors.As(err, &apiErr) || err.Error() != tc.message || string(apiErr.Body()) != tc.body {
			t.Fatalf("error handling %d: %v", tc.code, err)
		}
		if _, ok := apiErr.Model().(ErrorResponse); ok != tc.typed || !ok && apiErr.Model() != nil {
			t.Errorf("unexpected error model %T", apiErr.Model())
		}
	}
}

func TestRejectUnsafePathID(t *testing.T) {
	client, requests := wireClient(t, 204, "", "")
	for _, id := range []string{"", " ", ".", "..", "a/b", `a\b`} {
		if resp, err := client.TemplateAPI.TemplateDelete(context.Background(), id).Execute(); err == nil || resp != nil || len(requests) != 0 {
			t.Fatalf("unsafe identifier %q dispatched", id)
		}
	}
	if _, err := client.TemplateAPI.TemplateDelete(context.Background(), "a?#b").Execute(); err != nil {
		t.Fatal(err)
	}
	if got := (<-requests).URL.EscapedPath(); got != "/template/delete/a%3F%23b" {
		t.Errorf("path %s", got)
	}
}

func TestOAuthPublicOperationsAndDebug(t *testing.T) {
	var logs bytes.Buffer
	old := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(old)
	client, requests := wireClient(t, 200, "application/json", `{"access_token":"response-secret"}`)
	cfg := client.GetConfig()
	cfg.Debug = true
	cfg.AddDefaultHeader("authorization", "default-secret")
	cfg.AddDefaultHeader("X-Private", "header-secret")
	ctx := context.WithValue(context.Background(), ContextAccessToken, "token-secret")
	ctx = context.WithValue(ctx, ContextBasicAuth, BasicAuth{UserName: "basic-secret"})
	if _, _, err := client.OAuthAPI.OauthTokenRefresh(ctx).OAuthTokenRefreshRequest(OAuthTokenRefreshRequest{RefreshToken: "request-secret"}).Execute(); err != nil {
		t.Fatal(err)
	}
	refresh := <-requests
	if refresh.Header.Get("Authorization") != "" || refresh.URL.RawQuery != "refresh" {
		t.Error("OAuth refresh leaked authorization or changed the bare flag")
	}
	if _, _, err := client.OAuthAPI.OauthTokenGenerate(ctx).OAuthTokenGenerateRequest(OAuthTokenGenerateRequest{ClientSecret: "request-secret"}).Execute(); err != nil {
		t.Fatal(err)
	}
	if generate := <-requests; generate.Header.Get("Authorization") != "" || generate.URL.RawQuery != "" {
		t.Error("OAuth generate sent an authorization header or query")
	}
	upload, uploads := wireClient(t, 200, "application/json", `{"api_app":{}}`)
	upload.GetConfig().Debug = true
	body := ApiAppUpdateRequest{CustomLogoFile: uploadFixture(t, "name-secret.png", "document-secret")}
	if _, _, err := upload.ApiAppAPI.ApiAppUpdate(ctx, "path-secret").ApiAppUpdateRequest(body).Execute(); err != nil {
		t.Fatal(err)
	}
	<-uploads
	if strings.Contains(logs.String(), "secret") || !strings.Contains(logs.String(), "HTTP 200") {
		t.Error("unsafe or absent debug diagnostics")
	}
}

func TestConfigurationDefaults(t *testing.T) {
	var zero Configuration
	zero.AddDefaultHeader("x-example", "first")
	zero.AddDefaultHeader("X-Example", "last")
	if len(zero.DefaultHeader) != 1 || zero.DefaultHeader["X-Example"] != "last" {
		t.Fatal("header not updated on zero config")
	}
	custom := &http.Client{}
	zero.HTTPClient = custom
	if cfg := NewAPIClient(&zero).GetConfig(); cfg.HTTPClient != custom || custom.Timeout != 0 {
		t.Fatal("custom client overwritten")
	}
	client, requests := uploadClient(t)
	cfg := client.GetConfig()
	if cfg.HTTPClient.Timeout <= 0 {
		t.Fatal("missing default timeout")
	}
	cfg.AddDefaultHeader("user-agent", "explicit-agent")
	cfg.AddDefaultHeader("Content-Type", "ignored")
	cfg.AddDefaultHeader("aUThorization", "ignored")
	cfg.AddDefaultHeader("X-Extra", "kept")
	ctx := context.WithValue(context.Background(), ContextAccessToken, "token")
	ctx = context.WithValue(ctx, ContextBasicAuth, BasicAuth{UserName: "basic"})
	if _, _, err := client.ApiAppAPI.ApiAppUpdate(ctx, "id").ApiAppUpdateRequest(ApiAppUpdateRequest{}).Execute(); err != nil {
		t.Fatal(err)
	}
	req := <-requests
	for name, want := range map[string]string{"Authorization": "Bearer token", "User-Agent": "explicit-agent", "Content-Type": "application/json", "X-Extra": "kept"} {
		if values := req.Header.Values(name); len(values) != 1 || values[0] != want {
			t.Errorf("unexpected %s header", name)
		}
	}
}

type transferRoundTrip func(*http.Request) (*http.Response, error)

func (fn transferRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func TestUploadSpoolAndReplay(t *testing.T) {
	original := uploadFixture(t, "test.pdf", "file contents")
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	cfg := NewConfiguration()
	cfg.Servers = ServerConfigurations{{URL: "https://example.invalid"}}
	failed := errors.New("simulated network failure")
	cfg.HTTPClient = &http.Client{Transport: transferRoundTrip(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 1 {
			t.Fatalf("expected one multipart spool: %v %v", entries, err)
		}
		info, err := entries[0].Info()
		if err != nil || info.Mode().Perm()&0077 != 0 || info.Size() != r.ContentLength {
			t.Fatal("incorrect multipart permissions or length")
		}
		data, err := io.ReadAll(r.Body)
		if err != nil || !bytes.Contains(data, []byte("file contents")) || r.GetBody == nil {
			t.Fatal("missing upload or replay")
		}
		second, err := r.GetBody()
		if err != nil {
			t.Fatal(err)
		}
		defer second.Close()
		replay, err := io.ReadAll(second)
		if err != nil || !bytes.Equal(data, replay) {
			t.Error("replay changed request")
		}
		return nil, failed
	})}
	client := NewAPIClient(cfg)
	request := SignatureRequestSendRequest{Files: []*os.File{original}}
	_, _, err := client.SignatureRequestAPI.SignatureRequestSend(context.Background()).SignatureRequestSendRequest(request).Execute()
	if !errors.Is(err, failed) {
		t.Fatalf("expected transport failure: %v", err)
	}
	if err := original.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := client.SignatureRequestAPI.SignatureRequestSend(context.Background()).SignatureRequestSendRequest(request).Execute(); err == nil {
		t.Fatal("closed input accepted")
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("leaked spool files %v: %v", entries, err)
	}
}

// An io.ReadAll implementation grows its read buffer with the file size.
// Reject any such attempt and exercise a mid-stream read failure as well.
type boundedDownload struct {
	remaining int
	terminal  error
	closed    bool
}

func (b *boundedDownload) Read(p []byte) (int, error) {
	if len(p) > 64<<10 {
		return 0, errors.New("unbounded read")
	}
	if b.remaining == 0 {
		return 0, b.terminal
	}
	n := min(len(p), b.remaining)
	for i := range p[:n] {
		p[i] = 0xff
	}
	b.remaining -= n
	return n, nil
}

func (b *boundedDownload) Close() error { b.closed = true; return nil }

func TestStreamingDownloadAndCleanup(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	const size = 4 << 20
	for _, terminal := range []error{io.EOF, io.ErrUnexpectedEOF} {
		stream := &boundedDownload{remaining: size, terminal: terminal}
		cfg := NewConfiguration()
		cfg.Servers = ServerConfigurations{{URL: "https://example.invalid"}}
		cfg.HTTPClient = &http.Client{Transport: transferRoundTrip(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/pdf"}}, Body: stream}, nil
		})}
		f, resp, err := NewAPIClient(cfg).SignatureRequestAPI.SignatureRequestFiles(context.Background(), "id").Execute()
		if !stream.closed || stream.remaining != 0 {
			t.Fatalf("incomplete transfer: %v", err)
		}
		if terminal == io.EOF {
			if err != nil || f == nil {
				t.Fatalf("download: %v", err)
			}
			if n, err := io.Copy(io.Discard, resp.Body); err != nil || n != size {
				t.Fatalf("response body size %d: %v", n, err)
			}
			if err := resp.Body.Close(); err != nil {
				t.Fatal(err)
			}
			if n, err := io.Copy(io.Discard, f); err != nil || n != size {
				t.Fatalf("file cursor was advanced, got %d: %v", n, err)
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(f.Name()); err != nil {
				t.Fatal(err)
			}
		} else if f != nil || !errors.Is(err, terminal) {
			t.Fatalf("partial download: %v", err)
		}
		if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
			t.Fatalf("leaked download %v: %v", entries, err)
		}
	}
}
