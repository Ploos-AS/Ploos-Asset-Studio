// Package drive implements the small create-only subset of Drive API v3
// used by collection synchronization.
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
	"net/url"
	"regexp"
	"strings"
	"time"
)

type File struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	SHA  string `json:"sha256Checksum"`
	Size int64  `json:"size,string"`
}

type API interface {
	List(context.Context, string) ([]File, error)
	Download(context.Context, File, int64) ([]byte, error)
	Create(context.Context, string, string, io.ReaderAt, int64, string) (File, error)
}

type Client struct {
	http  *http.Client
	token string
}

const origin = "https://www.googleapis.com"
const fields = "id,name,size,sha256Checksum"

var identifier = regexp.MustCompile(`^[A-Za-z0-9_-]{1,200}$`)

func ValidID(s string) bool { return identifier.MatchString(s) }

func New(token string) (*Client, error) {
	if token == "" || strings.ContainsAny(token, " \t\r\n") {
		return nil, errors.New("external Drive OAuth access token required")
	}
	return &Client{&http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, token}, nil
}

var transient = errors.New("Drive transfer interrupted or rate limited")

// Never propagate URLs, session IDs, response bodies or transport errors.
func (c *Client) request(ctx context.Context, method, path string, body []byte, headers map[string]string, limit int64) ([]byte, http.Header, int, error) {
	req, err := http.NewRequestWithContext(ctx, method, origin+path, bytes.NewReader(body))
	if err != nil {
		return nil, nil, 0, errors.New("invalid Drive request")
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, 0, transient
	}
	defer resp.Body.Close()
	code := resp.StatusCode
	if code == http.StatusForbidden {
		// Drive also reports per-user throttling as HTTP 403.
		var problem struct {
			Error struct{ Errors []struct{ Reason string } }
		}
		if json.NewDecoder(io.LimitReader(resp.Body, 16384)).Decode(&problem) == nil {
			for _, detail := range problem.Error.Errors {
				if detail.Reason == "rateLimitExceeded" || detail.Reason == "userRateLimitExceeded" {
					return nil, nil, code, transient
				}
			}
		}
	}
	if code == 429 || code == 408 || code >= 500 {
		return nil, nil, code, transient
	}
	if code != 200 && code != 201 && code != 308 {
		return nil, nil, code, fmt.Errorf("Drive returned HTTP %d", code)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, nil, code, transient
	}
	if int64(len(data)) > limit {
		return nil, nil, code, errors.New("oversized Drive response")
	}
	return data, resp.Header, code, nil
}

func wait(ctx context.Context, n int) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After((100 * time.Millisecond) << n):
		return nil
	}
}

func (c *Client) do(ctx context.Context, method, path string, body []byte, headers map[string]string, limit int64) ([]byte, http.Header, error) {
	for i := 0; i < 3; i++ {
		if i > 0 {
			if err := wait(ctx, i-1); err != nil {
				return nil, nil, err
			}
		}
		data, h, status, err := c.request(ctx, method, path, body, headers, limit)
		if ctx.Err() != nil {
			return nil, nil, ctx.Err()
		}
		if status == 308 {
			return nil, nil, errors.New("unexpected Drive redirect")
		}
		if err != transient {
			return data, h, err
		}
	}
	return nil, nil, transient
}

func (c *Client) List(ctx context.Context, parent string) ([]File, error) {
	if !ValidID(parent) {
		return nil, errors.New("invalid Drive parent")
	}
	q := url.Values{"q": {"'" + parent + "' in parents and trashed = false"}, "fields": {"nextPageToken,incompleteSearch,files(" + fields + ")"}, "pageSize": {"1000"}, "supportsAllDrives": {"true"}, "includeItemsFromAllDrives": {"true"}}
	var files []File
	for page := 0; page < 100; page++ {
		b, _, err := c.do(ctx, "GET", "/drive/v3/files?"+q.Encode(), nil, nil, 4<<20)
		if err != nil {
			return nil, err
		}
		var r struct {
			NextPageToken    string
			IncompleteSearch bool
			Files            []File
		}
		if json.Unmarshal(b, &r) != nil || r.IncompleteSearch {
			return nil, errors.New("incomplete Drive listing")
		}
		files = append(files, r.Files...)
		if r.NextPageToken == "" {
			return files, nil
		}
		q.Set("pageToken", r.NextPageToken)
	}
	return nil, errors.New("Drive pagination limit reached")
}
func (c *Client) Download(ctx context.Context, f File, limit int64) ([]byte, error) {
	if !ValidID(f.ID) || f.Size <= 0 || f.Size > limit {
		return nil, errors.New("invalid Drive input")
	}
	b, _, err := c.do(ctx, "GET", "/drive/v3/files/"+f.ID+"?alt=media&supportsAllDrives=true", nil, nil, f.Size)
	if err != nil {
		return nil, err
	}
	if int64(len(b)) != f.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
		return nil, errors.New("Drive download checksum mismatch")
	}
	return b, nil
}
