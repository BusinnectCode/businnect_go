package resources

import (
	"context"
	"net/http"

	"github.com/BusinnectCode/businnect_go/interfaces"
	"github.com/BusinnectCode/businnect_go/schemas"
)

type ChatResource struct {
	client interfaces.ClientInterface
}

func NewChatResource(c interfaces.ClientInterface) *ChatResource {
	return &ChatResource{client: c}
}

// SendMessage sends a text message as you to a group you belong to. The id is the one in its address, /chat/thread/{id}.
func (r *ChatResource) SendMessage(ctx context.Context, threadPublicID, message string) (*schemas.CreatedWithPublicIdAndLinkResponse, error) {
	body := map[string]string{"thread_public_id": threadPublicID, "message": message}
	var out schemas.CreatedWithPublicIdAndLinkResponse
	if err := sendJSON(ctx, r.client, http.MethodPost, "/api/v1/client/chat/thread/message", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
