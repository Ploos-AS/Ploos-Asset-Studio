package drive

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) *http.Response

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }
func fake(t *testing.T, fn transport) *Client {
	c, err := New("fake-test")
	if err != nil {
		t.Fatal(err)
	}
	c.http.Transport = transport(func(r *http.Request) *http.Response {
		if r.Header.Get("Authorization") != "Bearer fake-test" || r.URL.Host != "www.googleapis.com" {
			t.Fatal("request boundary")
		}
		return fn(r)
	})
	return c
}
func response(status int, b string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(b))}
}
func TestListAndIntegrity(t *testing.T) {
	calls := 0
	c := fake(t, func(r *http.Request) *http.Response {
		calls++
		if r.URL.Query().Get("alt") == "media" {
			return response(200, "bad")
		}
		if r.URL.Query().Get("q") != "'parent' in parents and trashed = false" {
			t.Fatal("wrong query")
		}
		if calls == 1 {
			return response(429, "")
		}
		if calls == 2 {
			return response(200, `{"files":[{"id":"a"}],"nextPageToken":"next"}`)
		}
		if r.URL.Query().Get("pageToken") != "next" {
			t.Fatal("missing page")
		}
		return response(200, `{"files":[{"id":"b"}]}`)
	})
	files, err := c.List(t.Context(), "parent")
	if err != nil || len(files) != 2 || files[1].ID != "b" {
		t.Fatal(files, err)
	}
	if _, err = c.Download(t.Context(), File{ID: "a", Size: 3, SHA: "wrong"}, 10); err == nil {
		t.Fatal("checksum")
	}
	if _, err = c.List(t.Context(), "../escape"); err == nil {
		t.Fatal("unsafe ID")
	}
}
func TestResume(t *testing.T) {
	data := []byte("abcdef")
	sum := fmt.Sprintf("%x", sha256.Sum256(data))
	calls := 0
	c := fake(t, func(r *http.Request) *http.Response {
		calls++
		switch calls {
		case 1:
			if r.Method != "POST" || r.URL.Query().Get("uploadType") != "resumable" {
				t.Fatal("session")
			}
			resp := response(200, "")
			resp.Header.Set("Location", origin+"/upload/drive/v3/files?upload_id=fake")
			return resp
		case 2:
			return response(503, "")
		case 3:
			if r.Header.Get("Content-Range") != "bytes */6" {
				t.Fatal("no probe")
			}
			resp := response(308, "")
			resp.Header.Set("Range", "bytes=0-2")
			return resp
		case 4:
			b, _ := io.ReadAll(r.Body)
			if string(b) != "def" || r.Header.Get("Content-Range") != "bytes 3-5/6" {
				t.Fatal("invalid resume")
			}
			out, _ := json.Marshal(File{ID: "remote", Name: "cover.jpg", Size: 6, SHA: sum})
			return response(200, string(out))
		}
		t.Fatal("unexpected request")
		return nil
	})
	if _, err := c.Create(t.Context(), "parent", "cover.jpg", bytes.NewReader(data), 6, sum); err != nil {
		t.Fatal(err)
	}
}
func TestFailureBoundaries(t *testing.T) {
	calls := 0
	c := fake(t, func(r *http.Request) *http.Response { calls++; return response(500, "sensitive") })
	if _, err := c.List(t.Context(), "a"); err == nil || calls != 3 || strings.Contains(err.Error(), "sensitive") {
		t.Fatal(calls, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.List(ctx, "a"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	c = fake(t, func(r *http.Request) *http.Response {
		if r.Method != "POST" {
			t.Fatal("forwarded OAuth")
		}
		resp := response(200, "")
		resp.Header.Set("Location", "https://invalid.example/upload/drive/v3/files?upload_id=hidden")
		return resp
	})
	if _, err := c.Create(t.Context(), "p", "n", bytes.NewReader([]byte("x")), 1, ""); err == nil || strings.Contains(err.Error(), "hidden") {
		t.Fatal(err)
	}
}

func TestQuotaAndUploadIntegrity(t *testing.T) {
	calls := 0
	c := fake(t, func(r *http.Request) *http.Response {
		calls++
		if calls == 1 {
			return response(403, `{"error":{"errors":[{"reason":"rateLimitExceeded"}]}}`)
		}
		if calls == 2 {
			return response(200, `{"files":[]}`)
		}
		if r.Method == "POST" {
			resp := response(200, "")
			resp.Header.Set("Location", origin+"/upload/drive/v3/files?upload_id=opaque")
			return resp
		}
		return response(200, `{"id":"remote","name":"test","size":"1","sha256Checksum":"wrong"}`)
	})
	if _, err := c.List(t.Context(), "parent"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Create(t.Context(), "parent", "test", bytes.NewReader([]byte("a")), 1, "expected"); err == nil {
		t.Fatal("corrupt upload accepted")
	}
}
