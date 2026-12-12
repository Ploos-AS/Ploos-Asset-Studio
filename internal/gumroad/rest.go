package gumroad

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const api = "https://api.gumroad.com/v2"

type REST struct {
	token  string
	client *http.Client
}

func NewREST(token string) (*REST, error) {
	if token == "" || strings.ContainsAny(token, " \t\n\r") {
		return nil, errors.New("external Gumroad OAuth access token required")
	}
	return &REST{token, &http.Client{Timeout: 5 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

// REST exposes presence but no trusted remote SHA-256 or selling readiness.
// Never advertise automatic publication without both.
func (*REST) Capabilities() Capabilities {
	return Capabilities{Create: true, Update: true, Delivery: true}
}
func (*REST) Publish(context.Context, string) error { return manual }

type product struct {
	ID, Name, Description, Category, Currency string
	ShortURL                                  string `json:"short_url"`
	Summary                                   string `json:"custom_summary"`
	Tags                                      []string
	Price                                     int64
	Published                                 *bool
	Deleted                                   bool
	Variable                                  bool `json:"customizable_price"`
	Files                                     *[]struct {
		ID, Name, Filetype string
		Size               int64
	}
	Covers *[]struct{ ID string }
}
type response struct {
	Success bool
	User    struct {
		ID        string
		Alternate string `json:"user_id"`
	}
	Product  product
	Products *[]product
	Next     string `json:"next_page_key"`
	NextURL  string `json:"next_page_url"`
	UploadID string `json:"upload_id"`
	Key      string
	FileURL  string `json:"file_url"`
	Parts    []struct {
		Number int    `json:"part_number"`
		URL    string `json:"presigned_url"`
	}
}

// Only GET is retryable. Keep even malformed responses and transport errors
// (which may include bearer or signed URLs) out of operator output.
func (g *REST) call(ctx context.Context, method, path string, form url.Values) (response, error) {
	return g.request(ctx, method, path, form.Encode())
}
func (g *REST) request(ctx context.Context, method, path, encoded string) (response, error) {
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return response{}, ctx.Err()
			case <-time.After(time.Duration(attempt) * 250 * time.Millisecond):
			}
		}
		req, err := http.NewRequestWithContext(ctx, method, api+path, strings.NewReader(encoded))
		if err != nil {
			return response{}, remoteError
		}
		req.Header.Set("Authorization", "Bearer "+g.token)
		if encoded != "" {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		resp, err := g.client.Do(req)
		if ctx.Err() != nil {
			if resp != nil {
				resp.Body.Close()
			}
			return response{}, ctx.Err()
		}
		if err != nil || resp.StatusCode == 429 || resp.StatusCode >= 500 {
			if resp != nil {
				resp.Body.Close()
			}
			if method == "GET" {
				continue
			}
			return response{}, remoteError
		}
		b, err := io.ReadAll(io.LimitReader(resp.Body, (8<<20)+1))
		resp.Body.Close()
		var result response
		if err != nil || resp.StatusCode < 200 || resp.StatusCode >= 300 || len(b) > 8<<20 || json.Unmarshal(b, &result) != nil || !result.Success {
			return response{}, remoteError
		}
		return result, nil
	}
	return response{}, remoteError
}

func (g *REST) Account(ctx context.Context) (Account, error) {
	result, err := g.call(ctx, "GET", "/user", nil)
	if err != nil {
		return Account{}, err
	}
	id := result.User.ID
	if id == "" {
		id = result.User.Alternate
	}
	if !identifier.MatchString(id) {
		return Account{}, mismatch
	}
	return Account{ID: id}, nil
}
func (g *REST) Products(ctx context.Context) ([]Snapshot, error) {
	path := "/products"
	var list []Snapshot
	for range 100 {
		result, err := g.call(ctx, "GET", path, nil)
		if err != nil || result.Products == nil {
			return nil, remoteError
		}
		for _, item := range *result.Products {
			if !identifier.MatchString(item.ID) || item.Name == "" {
				return nil, remoteError
			}
			list = append(list, Snapshot{ID: item.ID, Listing: Listing{Title: item.Name}})
		}
		if result.Next == "" {
			if result.NextURL != "" {
				return nil, remoteError
			}
			return list, nil
		}
		path = "/products?page_key=" + url.QueryEscape(result.Next)
	}
	return nil, remoteError
}

func (g *REST) Get(ctx context.Context, id string) (Snapshot, error) {
	if !identifier.MatchString(id) {
		return Snapshot{}, mismatch
	}
	// The product detail schema lacks a seller ID. Require membership
	// in the authenticated creator's catalog as a separate ownership check.
	list, err := g.Products(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	owned := false
	for _, item := range list {
		if item.ID == id {
			owned = true
			break
		}
	}
	if !owned {
		return Snapshot{}, mismatch
	}
	result, err := g.call(ctx, "GET", "/products/"+id, nil)
	if err != nil {
		return Snapshot{}, err
	}
	p := result.Product
	if p.ID != id || p.Published == nil || p.Deleted || p.Name == "" {
		return Snapshot{}, mismatch
	}
	r := Snapshot{ID: id, URL: p.ShortURL, Published: *p.Published, Variable: p.Variable, Files: -1, Covers: -1, Revision: fingerprint(p)}
	r.Listing = Listing{Title: p.Name, Description: p.Description, Category: p.Category, Tags: p.Tags, Summary: p.Summary, Price: p.Price, Currency: strings.ToUpper(p.Currency)}
	if p.Files != nil {
		r.Files = len(*p.Files)
		if r.Files == 1 {
			r.ZIP.Name = (*p.Files)[0].Name
			r.FileSize = (*p.Files)[0].Size
		}
	}
	if p.Covers != nil {
		r.Covers = len(*p.Covers)
	}
	return r, nil
}

func metadata(l Listing) url.Values {
	return url.Values{"name": {l.Title}, "description": {l.Description}, "custom_summary": {l.Summary}, "category": {l.Category}, "tags[]": l.Tags, "price": {strconv.FormatInt(l.Price, 10)}, "price_currency_type": {strings.ToLower(l.Currency)}, "customizable_price": {"false"}}
}
func (g *REST) Create(ctx context.Context, l Listing) (string, error) {
	values := metadata(l)
	values.Set("draft", "true")
	values.Set("native_type", "digital")
	result, err := g.call(ctx, "POST", "/products", values)
	p := result.Product
	if err != nil || p.Published == nil || *p.Published || !identifier.MatchString(p.ID) {
		return "", remoteError
	}
	return p.ID, nil
}
func (g *REST) Update(ctx context.Context, id string, l Listing) error {
	if !identifier.MatchString(id) {
		return mismatch
	}
	_, err := g.call(ctx, "PUT", "/products/"+id, metadata(l))
	return err
}

const partSize = 100 << 20
const bucket = "https://gumroad-specials.s3.amazonaws.com/"

// Upload uses Gumroad's documented multipart flow, never a public staging URL.
// Only a fresh, empty product file list can be populated (PUT replaces it).
func (g *REST) Upload(ctx context.Context, id, kind string, ref Reference, src io.Reader, size int64) error {
	if kind != "delivery" || !identifier.MatchString(id) || size <= 0 || size > 2<<30 {
		return manual
	}
	before, err := g.Get(ctx, id)
	if err != nil || before.Published || before.Files != 0 {
		return conflict
	}
	user, err := g.Account(ctx)
	if err != nil {
		return err
	}
	start, err := g.call(ctx, "POST", "/files/presign", url.Values{"filename": {ref.Name}, "file_size": {strconv.FormatInt(size, 10)}})
	if err != nil {
		return err
	}
	segments := strings.Split(start.Key, "/")
	if len(segments) != 5 || segments[0] != "attachments" || segments[1] != user.ID || !identifier.MatchString(segments[2]) ||
		segments[3] != "original" || segments[4] != ref.Name || start.FileURL != bucket+start.Key ||
		start.UploadID == "" || int64(len(start.Parts)) != (size+partSize-1)/partSize {
		return remoteError
	}
	// Preserve array ordering across part numbers and ETags.
	encoded := "upload_id=" + url.QueryEscape(start.UploadID) + "&key=" + url.QueryEscape(start.Key)
	h := sha256.New()
	src = io.TeeReader(src, h)
	for i, part := range start.Parts {
		u, e := url.Parse(part.URL)
		if e != nil || u.Scheme != "https" || u.Host != "gumroad-specials.s3.amazonaws.com" || u.User != nil || u.Path != "/"+start.Key || part.Number != i+1 || u.Query().Get("uploadId") != start.UploadID || u.Query().Get("partNumber") != strconv.Itoa(i+1) {
			return remoteError
		}
		n := min(size, int64(partSize))
		req, e := http.NewRequestWithContext(ctx, "PUT", part.URL, io.LimitReader(src, n))
		if e != nil {
			return remoteError
		}
		req.ContentLength = n
		res, e := g.client.Do(req)
		if e != nil {
			return remoteError
		}
		res.Body.Close()
		tag := res.Header.Get("ETag")
		if res.StatusCode != 200 || tag == "" {
			return remoteError
		}
		encoded += "&parts[][part_number]=" + strconv.Itoa(i+1) + "&parts[][etag]=" + url.QueryEscape(tag)
		size -= n
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != ref.SHA {
		return conflict
	}
	done, err := g.request(ctx, "POST", "/files/complete", encoded)
	if err != nil || done.FileURL != start.FileURL {
		return remoteError
	}
	now, err := g.Get(ctx, id)
	if err != nil || now.Revision != before.Revision || now.Files != 0 || now.Published {
		return conflict
	}
	_, err = g.call(ctx, "PUT", "/products/"+id, url.Values{"files[][url]": {done.FileURL}})
	return err
}
