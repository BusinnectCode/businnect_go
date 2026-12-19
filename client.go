// Package businnect is the Businnect SDK for Go.
package businnect

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/BusinnectCode/businnect_go/resources"
)

const DefaultBaseURL = "https://api.businnect.com"

// Client talks to the Businnect API. Use it on a server; the token stays there.
type Client struct {
	baseURL    string
	apiToken   string
	httpClient *http.Client

	Account   *resources.AccountResource
	AdminBlog *resources.AdminBlogResource
	Blog      *resources.BlogResource
	Chat      *resources.ChatResource
	File      *resources.FileResource
	Micropost *resources.MicropostResource
	Webhook   *resources.WebhookResource
}

// ApiError is every non-success answer, with the HTTP status and the raw response body.
type ApiError struct {
	Status int
	// Message is the server's detail text, or "status N" when it sent none.
	Message string
	Body    string
}

func (e *ApiError) Error() string { return "api error: " + e.Message }

// NewClient makes a client. An empty baseURL uses the hosted API.
func NewClient(apiToken string, baseURL string) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	c := &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiToken:   apiToken,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
	c.Account = resources.NewAccountResource(c)
	c.AdminBlog = resources.NewAdminBlogResource(c)
	c.Blog = resources.NewBlogResource(c)
	c.Chat = resources.NewChatResource(c)
	c.File = resources.NewFileResource(c)
	c.Micropost = resources.NewMicropostResource(c)
	c.Webhook = resources.NewWebhookResource(c)
	return c
}

// Do sends a request whose URL is a path of the API. The caller closes the body.
func (c *Client) Do(req *http.Request) (io.ReadCloser, error) {
	if !req.URL.IsAbs() {
		full, err := req.URL.Parse(c.baseURL + req.URL.RequestURI())
		if err != nil {
			return nil, err
		}
		req.URL = full
		req.Host = full.Host
	}
	req.Header.Set("USER-API-TOKEN", c.apiToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 400 {
		return resp.Body, nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var answer struct {
		Detail string `json:"detail"`
	}
	_ = json.Unmarshal(body, &answer)
	if answer.Detail == "" {
		answer.Detail = fmt.Sprintf("status %d", resp.StatusCode)
	}
	return nil, &ApiError{Status: resp.StatusCode, Message: answer.Detail, Body: string(body)}
}
