package resources

import (
	"context"
	"net/url"

	"github.com/BusinnectCode/businnect_go/interfaces"
	"github.com/BusinnectCode/businnect_go/schemas"
)

// AdminBlogResource reads published articles. They are public data, read through the public routes.
type AdminBlogResource struct {
	client interfaces.ClientInterface
}

type ListAdminBlogsRequest struct {
	Title    *string
	Category *string
	// Language is a code such as EN or KO.
	Language *string
	Skip     *int
	Limit    *int
}

func NewAdminBlogResource(c interfaces.ClientInterface) *AdminBlogResource {
	return &AdminBlogResource{client: c}
}

// Get reads one article. The answer is nil when there is none with this slug.
func (r *AdminBlogResource) Get(ctx context.Context, slug string) (schemas.AdminBlogArticle, error) {
	var out schemas.AdminBlogArticle
	if err := get(ctx, r.client, "/api/public/admin/blog", url.Values{"slug": {slug}}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *AdminBlogResource) List(ctx context.Context) (*schemas.AdminBlogListResponse, error) {
	return r.ListWithParams(ctx, ListAdminBlogsRequest{})
}

// ListWithParams lists articles. The body of each is empty in a list.
func (r *AdminBlogResource) ListWithParams(ctx context.Context, params ListAdminBlogsRequest) (*schemas.AdminBlogListResponse, error) {
	q := PageOptions{Skip: params.Skip, Limit: params.Limit}.query()
	setText(q, "title", params.Title)
	setText(q, "category", params.Category)
	setText(q, "language", params.Language)
	var out schemas.AdminBlogListResponse
	if err := get(ctx, r.client, "/api/public/admin/blog/list", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
