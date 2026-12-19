package resources

import (
	"bytes"
	"context"
	"encoding/base64"
	"mime/multipart"

	"github.com/BusinnectCode/businnect_go/interfaces"
	"github.com/BusinnectCode/businnect_go/schemas"
)

type FileResource struct {
	client interfaces.ClientInterface
}

func NewFileResource(c interfaces.ClientInterface) *FileResource {
	return &FileResource{client: c}
}

// Upload stores an image and returns its link, for a blog cover or an image inside an article. mimeType is the image's
// type, such as image/png.
func (r *FileResource) Upload(ctx context.Context, data []byte, mimeType string) (*schemas.UploadedFile, error) {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	if err := w.WriteField("file", "data:"+mimeType+";base64,"+base64.StdEncoding.EncodeToString(data)); err != nil {
		return nil, err
	}
	var out schemas.UploadedFile
	if err := sendForm(ctx, r.client, "/api/v1/client/file", w, &b, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
