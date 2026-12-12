package drive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
)

// Create initiates a fresh session only once. After a lost response, query
// that session's committed offset instead of creating another file.
func (c *Client) Create(ctx context.Context, parent, name string, src io.ReaderAt, size int64, sum string) (File, error) {
	var f File
	if !ValidID(parent) || size <= 0 || size > 2<<30 {
		return f, errors.New("invalid Drive output")
	}
	meta, _ := json.Marshal(map[string]any{"name": name, "parents": []string{parent}})
	_, h, err := c.do(ctx, "POST", "/upload/drive/v3/files?uploadType=resumable&supportsAllDrives=true&fields="+fields, meta, map[string]string{"Content-Type": "application/json", "X-Upload-Content-Length": strconv.FormatInt(size, 10), "X-Upload-Content-Type": "application/octet-stream"}, 1<<16)
	if err != nil {
		return f, err
	}
	u, err := url.Parse(h.Get("Location"))
	if err != nil || u.Scheme != "https" || u.Host != "www.googleapis.com" || u.User != nil || u.Path != "/upload/drive/v3/files" || u.Query().Get("upload_id") == "" {
		return f, errors.New("untrusted Drive upload session")
	}
	var offset int64
	probe := false
	failures := 0
	for {
		if ctx.Err() != nil {
			return f, ctx.Err()
		}
		if failures >= 3 {
			return f, transient
		}
		var chunk []byte
		span := fmt.Sprintf("bytes */%d", size)
		if !probe {
			chunk = make([]byte, min(8<<20, size-offset))
			if _, err = src.ReadAt(chunk, offset); err != nil {
				return f, errors.New("local output read failed")
			}
			span = fmt.Sprintf("bytes %d-%d/%d", offset, offset+int64(len(chunk))-1, size)
		}
		b, h, code, err := c.request(ctx, "PUT", u.RequestURI(), chunk, map[string]string{"Content-Range": span, "Content-Type": "application/octet-stream"}, 1<<16)
		if err == transient {
			failures++
			if err = wait(ctx, failures-1); err != nil {
				return f, err
			}
			probe = true
			continue
		}
		if err != nil {
			return f, err
		}
		if code != 308 {
			if json.Unmarshal(b, &f) != nil || !ValidID(f.ID) || f.Name != name || f.Size != size || f.SHA != sum {
				return File{}, errors.New("Drive upload checksum or identity mismatch")
			}
			return f, nil
		}
		var next int64
		if r := h.Get("Range"); r != "" {
			last, e := strconv.ParseInt(strings.TrimPrefix(r, "bytes=0-"), 10, 64)
			if !strings.HasPrefix(r, "bytes=0-") || e != nil || last < 0 || last >= size {
				return f, errors.New("invalid Drive resume range")
			}
			next = last + 1
		}
		if next < offset || next >= size || next > offset+(8<<20) {
			return f, errors.New("unexpected Drive offset")
		}
		if next == offset {
			failures++
		} else {
			failures = 0
		}
		offset = next
		probe = false
	}
}
