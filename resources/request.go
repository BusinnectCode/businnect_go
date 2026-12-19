package resources

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"

	"github.com/BusinnectCode/businnect_go/interfaces"
)

// send makes one call and decodes the answer into out, unless out is nil.
func send(ctx context.Context, c interfaces.ClientInterface, method, path string, query url.Values, contentType string, body io.Reader, out any) error {
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, path, body)
	if err != nil {
		return err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	answer, err := c.Do(req)
	if err != nil {
		return err
	}
	defer answer.Close()
	if out == nil {
		return nil
	}
	return json.NewDecoder(answer).Decode(out)
}

func get(ctx context.Context, c interfaces.ClientInterface, path string, query url.Values, out any) error {
	return send(ctx, c, http.MethodGet, path, query, "", nil, out)
}

func sendJSON(ctx context.Context, c interfaces.ClientInterface, method, path string, body, out any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return send(ctx, c, method, path, nil, "application/json", bytes.NewReader(data), out)
}

func sendForm(ctx context.Context, c interfaces.ClientInterface, path string, w *multipart.Writer, b *bytes.Buffer, out any) error {
	if err := w.Close(); err != nil {
		return err
	}
	return send(ctx, c, http.MethodPost, path, nil, w.FormDataContentType(), b, out)
}

func setText(q url.Values, name string, value *string) {
	if value != nil {
		q.Set(name, *value)
	}
}

func setInt(q url.Values, name string, value *int) {
	if value != nil {
		q.Set(name, strconv.Itoa(*value))
	}
}

// PageOptions chooses a page of a list. Nil fields use the server's defaults.
type PageOptions struct {
	Skip  *int
	Limit *int
}

func (o PageOptions) query() url.Values {
	q := url.Values{}
	setInt(q, "skip", o.Skip)
	setInt(q, "limit", o.Limit)
	return q
}
