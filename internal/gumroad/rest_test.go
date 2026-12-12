package gumroad

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) *http.Response

func (fn transport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r), nil }
func reply(code int, b string) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(b))}
}
func mock(t *testing.T, fn transport) *REST {
	g, err := NewREST("test-only")
	must(t, err)
	g.client.Transport = transport(func(r *http.Request) *http.Response {
		if r.URL.Scheme != "https" {
			t.Fatal("TLS required")
		}
		switch r.URL.Host {
		case "api.gumroad.com":
			if r.Header.Get("Authorization") != "Bearer test-only" || strings.Contains(r.URL.RawQuery, "test-only") {
				t.Fatal("auth")
			}
		case "gumroad-specials.s3.amazonaws.com":
			if r.Header.Get("Authorization") != "" {
				t.Fatal("forwarded authorization")
			}
		default:
			t.Fatal("unexpected host")
		}
		return fn(r)
	})
	return g
}

func TestRESTDraftAndPricing(t *testing.T) {
	c, _ := fixture(t)
	g := mock(t, func(r *http.Request) *http.Response {
		if r.Method == "GET" {
			if r.URL.Query().Get("page_key") == "cursor" {
				return reply(200, `{"success":true,"products":[{"id":"two","name":"B"}]}`)
			}
			return reply(200, `{"success":true,"products":[{"id":"one","name":"A"}],"next_page_key":"cursor","next_page_url":"https://invalid.example"}`)
		}
		must(t, r.ParseForm())
		if r.Method == "POST" && (r.FormValue("draft") != "true" || r.FormValue("native_type") != "digital") {
			t.Fatal("unsafe create")
		}
		if r.FormValue("price") != "199" || r.FormValue("price_currency_type") != "usd" || len(r.Form["tags[]"]) != 2 || r.FormValue("category") != "design" || r.FormValue("customizable_price") != "false" || r.Form.Has("files") {
			t.Fatal("wrong metadata")
		}
		return reply(200, `{"success":true,"product":{"id":"draft","published":false}}`)
	})
	list, err := g.Products(t.Context())
	must(t, err)
	if len(list) != 2 {
		t.Fatal("pagination")
	}
	id, err := g.Create(t.Context(), c.Config.Listing)
	must(t, err)
	must(t, g.Update(t.Context(), id, c.Config.Listing))
	if g.Capabilities().Publish || g.Capabilities().Integrity || g.Capabilities().Cover {
		t.Fatal("unsupported capability")
	}
}
func TestRESTTransfer(t *testing.T) {
	for _, host := range []string{"gumroad-specials.s3.amazonaws.com", "invalid.example"} {
		const key = "attachments/seller/guid/original/file.zip"
		attached := false
		g := mock(t, func(r *http.Request) *http.Response {
			switch r.URL.Path {
			case "/v2/user":
				return reply(200, `{"success":true,"user":{"id":"seller"}}`)
			case "/v2/products":
				return reply(200, `{"success":true,"products":[{"id":"draft","name":"Rain"}]}`)
			case "/v2/products/draft":
				if r.Method == "PUT" {
					if r.FormValue("files[][url]") != bucket+key {
						t.Fatal("wrong attachment")
					}
					attached = true
					return reply(200, `{"success":true}`)
				}
				return reply(200, `{"success":true,"product":{"id":"draft","name":"Rain","published":false,"files":[],"covers":[]}}`)
			case "/v2/files/presign":
				return reply(200, fmt.Sprintf(`{"success":true,"upload_id":"abc","key":%q,"file_url":%q,"parts":[{"part_number":1,"presigned_url":"https://%s/%s?uploadId=abc&partNumber=1"}]}`, key, bucket+key, host, key))
			case "/" + key:
				b, err := io.ReadAll(r.Body)
				must(t, err)
				if string(b) != "bytes" || r.Method != "PUT" {
					t.Fatal("transfer")
				}
				res := reply(200, "")
				res.Header.Set("ETag", "part-tag")
				return res
			case "/v2/files/complete":
				if r.FormValue("parts[][etag]") != "part-tag" {
					t.Fatal("missing ETag")
				}
				return reply(200, fmt.Sprintf(`{"success":true,"file_url":%q}`, bucket+key))
			}
			t.Fatal("unexpected route")
			return nil
		})
		err := g.Upload(t.Context(), "draft", "delivery", Reference{"file.zip", fmt.Sprintf("%x", sha256.Sum256([]byte("bytes")))}, strings.NewReader("bytes"), 5)
		if host == "invalid.example" {
			if err == nil || attached {
				t.Fatal("untrusted target")
			}
		} else {
			must(t, err)
			if !attached {
				t.Fatal("not attached")
			}
		}
	}
}

func TestRedactionAndRetries(t *testing.T) {
	calls := 0
	g := mock(t, func(r *http.Request) *http.Response {
		calls++
		return reply(503, "Bearer test-only https://secret.example")
	})
	_, err := g.Create(t.Context(), Listing{})
	if err == nil || calls != 1 || strings.Contains(err.Error(), "test-only") {
		t.Fatal("write retry or disclosure")
	}
	_, err = g.Account(t.Context())
	if calls != 4 || err == nil {
		t.Fatal("read attempts", calls)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = g.Account(ctx); err == nil {
		t.Fatal("cancellation")
	}
	c, _ := fixture(t)
	b, _ := json.Marshal(c.Config)
	if _, err = Parse(append(b, []byte("{}")...)); err == nil {
		t.Fatal("trailing data")
	}
}
