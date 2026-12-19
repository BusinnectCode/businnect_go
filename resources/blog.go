package resources

import (
	"context"
	"net/http"

	"github.com/BusinnectCode/businnect_go/interfaces"
	"github.com/BusinnectCode/businnect_go/schemas"
)

const blogPath = "/api/v1/client/blog"

// BlogResource writes and lists your own articles.
type BlogResource struct {
	client interfaces.ClientInterface
}

func NewBlogResource(c interfaces.ClientInterface) *BlogResource {
	return &BlogResource{client: c}
}

func (r *BlogResource) Create(ctx context.Context, request schemas.CreateBlogRequest) (*schemas.MyBlog, error) {
	var out schemas.MyBlog
	if err := sendJSON(ctx, r.client, http.MethodPost, blogPath, request, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update edits an article of your own. Title, category and body are sent in full, and SubmitForReview decides the new
// status.
func (r *BlogResource) Update(ctx context.Context, request schemas.UpdateBlogRequest) (*schemas.MyBlog, error) {
	var out schemas.MyBlog
	if err := sendJSON(ctx, r.client, http.MethodPatch, blogPath, request, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListMine lists your own articles in every status, newest first.
func (r *BlogResource) ListMine(ctx context.Context, options PageOptions) (*schemas.MyBlogListResponse, error) {
	var out schemas.MyBlogListResponse
	if err := get(ctx, r.client, blogPath+"/list", options.query(), &out); err != nil {
		return nil, err
	}
	return &out, nil
}
