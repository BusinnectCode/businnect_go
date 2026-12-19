package resources

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strconv"
	"strings"

	"github.com/BusinnectCode/businnect_go/interfaces"
	"github.com/BusinnectCode/businnect_go/schemas"
)

const micropostPath = "/api/v1/client/micropost"

type MicropostResource struct {
	client interfaces.ClientInterface
}

// CreateMicropostRequest is a post, a comment or a nested response. Only Body is needed on a comment; a post also needs a
// Title. Fields left at their zero value are not sent.
type CreateMicropostRequest struct {
	Body          string
	Title         *string
	PostType      schemas.PostType
	CommunityName *string
	// ParentMicropostPublicID is the post this comments on.
	ParentMicropostPublicID *string
	// ParentMicropostCommentPublicID is the comment this responds to, sent together with the post's id.
	ParentMicropostCommentPublicID *string
	// AllowComments turns comments on and DisableComments turns them off. With neither, your account setting decides.
	AllowComments   bool
	DisableComments bool
	IsDraft         bool
	IsAIGenerated   bool
	IsPromotion     bool
	// Tags holds up to three keys from the fixed tag list in the API guide.
	Tags []string
	// ExternalLink is the address of a LINK post.
	ExternalLink *string
	// PollOptions holds the two to six options of a POLL post.
	PollOptions       []string
	PollMultiple      bool
	PollDurationHours *int
	// AMAStartsAt is the RFC 3339 start time of an AMA post. Left out, it starts now.
	AMAStartsAt      *string
	AMADurationHours *int
	// Language is a code such as EN. Left out, it is detected from the text.
	Language *string
	// File is the image or video of a MEDIA post.
	File *FilePayload
}

type FilePayload struct {
	Filename string
	Reader   io.Reader
	MimeType string
}

func NewMicropostResource(c interfaces.ClientInterface) *MicropostResource {
	return &MicropostResource{client: c}
}

func (p CreateMicropostRequest) fields() (url.Values, error) {
	f := url.Values{"body": {p.Body}, "post_type": {string(schemas.PostTypeText)}}
	if p.PostType != "" {
		f.Set("post_type", string(p.PostType))
	}
	setText(f, "title", p.Title)
	setText(f, "community_name", p.CommunityName)
	setText(f, "parent_micropost_public_id", p.ParentMicropostPublicID)
	setText(f, "parent_micropost_comment_public_id", p.ParentMicropostCommentPublicID)
	setText(f, "external_link", p.ExternalLink)
	setText(f, "ama_starts_at", p.AMAStartsAt)
	setText(f, "language", p.Language)
	setInt(f, "poll_duration_hours", p.PollDurationHours)
	setInt(f, "ama_duration_hours", p.AMADurationHours)
	if p.AllowComments || p.DisableComments {
		f.Set("allow_comments", strconv.FormatBool(!p.DisableComments))
	}
	for name, on := range map[string]bool{
		"is_draft": p.IsDraft, "is_ai_generated": p.IsAIGenerated, "is_promotion": p.IsPromotion, "poll_multiple": p.PollMultiple,
	} {
		if on {
			f.Set(name, "true")
		}
	}
	for name, list := range map[string][]string{"tags": p.Tags, "poll_options": p.PollOptions} {
		if len(list) > 0 {
			data, err := json.Marshal(list)
			if err != nil {
				return nil, err
			}
			f.Set(name, string(data))
		}
	}
	return f, nil
}

// Create creates a post, a comment or a nested response.
func (r *MicropostResource) Create(ctx context.Context, params CreateMicropostRequest) (*schemas.CreatedWithPublicIdAndLinkResponse, error) {
	fields, err := params.fields()
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for name := range fields {
		if err := w.WriteField(name, fields.Get(name)); err != nil {
			return nil, err
		}
	}
	if params.File != nil {
		mimeType := params.File.MimeType
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}
		name := strings.NewReplacer(`"`, "", "\r", "", "\n", "").Replace(params.File.Filename)
		part, err := w.CreatePart(textproto.MIMEHeader{
			"Content-Disposition": {fmt.Sprintf(`form-data; name="file"; filename="%s"`, name)},
			"Content-Type":        {mimeType},
		})
		if err != nil {
			return nil, err
		}
		if _, err := io.Copy(part, params.File.Reader); err != nil {
			return nil, err
		}
	}
	var out schemas.CreatedWithPublicIdAndLinkResponse
	if err := sendForm(ctx, r.client, micropostPath, w, &b, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a post or a comment you own.
func (r *MicropostResource) Delete(ctx context.Context, publicID string) error {
	return send(ctx, r.client, http.MethodDelete, micropostPath, url.Values{"public_id": {publicID}}, "", nil, nil)
}

// Vote votes, or takes your vote back when you already voted.
func (r *MicropostResource) Vote(ctx context.Context, publicID string) (*schemas.UserMicropostVoteResponse, error) {
	var out schemas.UserMicropostVoteResponse
	if err := send(ctx, r.client, http.MethodPatch, micropostPath+"/vote", url.Values{"public_id": {publicID}}, "", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
