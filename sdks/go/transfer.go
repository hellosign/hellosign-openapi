package dropboxsign

import (
	"bytes"
	"context"
	"io"
	"mime"
	"net/http"
	"os"
)

// Check for cancellation between reads without closing caller-owned files.
type transferReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r transferReader) Read(p []byte) (int, error) {
	if r.ctx != nil && r.ctx.Err() != nil {
		return 0, r.ctx.Err()
	}
	return r.reader.Read(p)
}

// Spool multipart bodies before dispatch so unreadable files fail locally,
// Content-Length is exact and the transport can rewind for a redirect.
type multipartUpload struct {
	*io.SectionReader
	file *os.File
}

// callAPI owns the file. The transport only owns an individual cursor.
func (*multipartUpload) Close() error { return nil }

func (u *multipartUpload) replay() (io.ReadCloser, error) {
	return io.NopCloser(io.NewSectionReader(u.file, 0, u.Size())), nil
}

func (u *multipartUpload) remove() {
	_ = u.file.Close()
	_ = os.Remove(u.file.Name())
}

// Stream a successful binary response to one caller-owned file. The
// restored response body reads the same file without advancing its offset.
func saveDownload(ctx context.Context, resp *http.Response) (*os.File, error) {
	body := resp.Body
	resp.Body = http.NoBody
	defer body.Close()
	media, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || (media != "application/pdf" && media != "application/zip" && media != "application/octet-stream") {
		// Keep a bounded diagnostic sample for an unexpected 2xx response.
		data, err := io.ReadAll(io.LimitReader(body, 64<<10))
		if err != nil {
			return nil, err
		}
		resp.Body = io.NopCloser(bytes.NewReader(data))
		return nil, &GenericOpenAPIError{body: data, error: "expected PDF, ZIP or octet-stream download"}
	}
	file, err := os.CreateTemp("", "dropbox-sign-download-*")
	if err != nil {
		return nil, err
	}
	n, err := io.Copy(file, transferReader{ctx, body})
	if err == nil && n == 0 {
		err = &GenericOpenAPIError{error: "empty download"}
	}
	if err == nil {
		_, err = file.Seek(0, io.SeekStart)
	}
	if err != nil {
		_ = file.Close()
		_ = os.Remove(file.Name())
		return nil, err
	}
	resp.Body = io.NopCloser(io.NewSectionReader(file, 0, n))
	return file, nil
}
