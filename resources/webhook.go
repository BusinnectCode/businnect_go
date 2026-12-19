package resources

import (
	"context"
	"net/http"
	"net/url"

	"github.com/BusinnectCode/businnect_go/interfaces"
	"github.com/BusinnectCode/businnect_go/schemas"
)

const webhookPath = "/api/v1/client/outbound-webhooks"

type WebhookResource struct {
	client interfaces.ClientInterface
}

func NewWebhookResource(c interfaces.ClientInterface) *WebhookResource {
	return &WebhookResource{client: c}
}

func one(id string) string { return webhookPath + "/" + url.PathEscape(id) }

func (r *WebhookResource) endpoint(ctx context.Context, method, path string, body any) (*schemas.WebhookEndpoint, error) {
	var out schemas.WebhookEndpoint
	if err := sendJSON(ctx, r.client, method, path, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *WebhookResource) List(ctx context.Context) ([]schemas.WebhookEndpoint, error) {
	var out []schemas.WebhookEndpoint
	err := get(ctx, r.client, webhookPath, nil, &out)
	return out, err
}

// Create answers with the signing Secret. Store it at once; later reads leave it out.
func (r *WebhookResource) Create(ctx context.Context, request schemas.CreateWebhookRequest) (*schemas.WebhookEndpoint, error) {
	return r.endpoint(ctx, http.MethodPost, webhookPath, request)
}

func (r *WebhookResource) Get(ctx context.Context, id string) (*schemas.WebhookEndpoint, error) {
	var out schemas.WebhookEndpoint
	if err := get(ctx, r.client, one(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes only the fields you set.
func (r *WebhookResource) Update(ctx context.Context, id string, changes schemas.UpdateWebhookRequest) (*schemas.WebhookEndpoint, error) {
	return r.endpoint(ctx, http.MethodPatch, one(id), changes)
}

func (r *WebhookResource) Delete(ctx context.Context, id string) error {
	return send(ctx, r.client, http.MethodDelete, one(id), nil, "", nil, nil)
}

// Deliveries lists what was sent to an endpoint. Nil limit and offset use the server's defaults.
func (r *WebhookResource) Deliveries(ctx context.Context, id string, limit, offset *int) ([]schemas.WebhookDelivery, error) {
	q := url.Values{}
	setInt(q, "limit", limit)
	setInt(q, "offset", offset)
	var out struct {
		List []schemas.WebhookDelivery `json:"list"`
	}
	err := get(ctx, r.client, one(id)+"/deliveries", q, &out)
	return out.List, err
}

// RotateSecret makes a new signing secret. The old one stops working.
func (r *WebhookResource) RotateSecret(ctx context.Context, id string) (*schemas.WebhookEndpoint, error) {
	return r.endpoint(ctx, http.MethodPost, one(id)+"/rotate-secret", struct{}{})
}
