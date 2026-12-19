package schemas

import "encoding/json"

type WebhookEndpoint struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	URL        string   `json:"url"`
	EventTypes []string `json:"event_types"`
	IsActive   bool     `json:"is_active"`
	// Secret is only set in the answers of Create and RotateSecret.
	Secret    *string `json:"secret"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt *string `json:"updated_at"`
}

type WebhookDelivery struct {
	ID         string `json:"id"`
	EndpointID string `json:"endpoint_id"`
	EventID    string `json:"event_id"`
	EventType  string `json:"event_type"`
	// Payload is the JSON body that was sent.
	Payload            json.RawMessage `json:"payload"`
	ResponseStatusCode *int            `json:"response_status_code"`
	ResponseBody       *string         `json:"response_body"`
	AttemptCount       int             `json:"attempt_count"`
	DispatchedAt       string          `json:"dispatched_at"`
	SucceededAt        *string         `json:"succeeded_at"`
	FailedAt           *string         `json:"failed_at"`
	LastError          *string         `json:"last_error"`
}

// CreateWebhookRequest needs Name, URL and EventTypes. Event names are in the webhook guide, such as COMMENT_CREATED.
type CreateWebhookRequest struct {
	Name       string   `json:"name"`
	URL        string   `json:"url"`
	EventTypes []string `json:"event_types"`
	// IsActive left out means active.
	IsActive *bool `json:"is_active,omitempty"`
}

type UpdateWebhookRequest struct {
	Name       *string  `json:"name,omitempty"`
	URL        *string  `json:"url,omitempty"`
	EventTypes []string `json:"event_types,omitempty"`
	IsActive   *bool    `json:"is_active,omitempty"`
}
