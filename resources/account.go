package resources

import (
	"context"
	"net/http"

	"github.com/BusinnectCode/businnect_go/interfaces"
	"github.com/BusinnectCode/businnect_go/schemas"
)

type AccountResource struct {
	client interfaces.ClientInterface
}

func NewAccountResource(c interfaces.ClientInterface) *AccountResource {
	return &AccountResource{client: c}
}

// Me returns the username the token belongs to.
func (r *AccountResource) Me(ctx context.Context) (*schemas.Me, error) {
	var out schemas.Me
	if err := get(ctx, r.client, "/api/v1/client/me", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Communities lists the communities you are a member of.
func (r *AccountResource) Communities(ctx context.Context, options PageOptions) (*schemas.CommunityListResponse, error) {
	var out schemas.CommunityListResponse
	if err := get(ctx, r.client, "/api/v1/client/community/list", options.query(), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RevokeToken revokes the token this client uses. Every later call answers 401.
func (r *AccountResource) RevokeToken(ctx context.Context) error {
	return send(ctx, r.client, http.MethodDelete, "/api/v1/client/api-token", nil, "", nil, nil)
}
