# Businnect Go SDK

A Go client for the Businnect API. It uses the standard library only, and every call takes a `context.Context`.

## API Documentation

For the underlying REST API, endpoints and authentication, see the official documentation:

- API guide: https://docs.businnect.com/developers/api/
- Blog endpoints: https://docs.businnect.com/developers/blog-endpoints/
- Outbound webhooks: https://docs.businnect.com/developers/outbound-webhooks/

## Features

- Posts: Create posts, comments and nested responses, with tags, polls, AMAs, links and media. Vote and delete.
- Blog Articles: Read published articles, and write, edit and list your own.
- Image Upload: Store an image for a cover or an article and get its link.
- Group Messages: Send a message to a group you belong to.
- Outbound Webhooks: Create, update and delete endpoints, read deliveries and rotate the secret.
- Account: Your username, your communities, and revoking the token.
- Error Handling: Non-success responses return an error with the HTTP status and the raw response body.

## API Token

Create a token in your account settings, as shown in https://docs.businnect.com/developers/create-api-token/. The API needs an active paid membership. Keep the token on your server, never in a browser or an app.

## Installation

```bash
go get github.com/BusinnectCode/businnect_go
```

## Quick Start

### Initialize the Client

```go
import (
	businnect "github.com/BusinnectCode/businnect_go"
	"github.com/BusinnectCode/businnect_go/resources"
	"github.com/BusinnectCode/businnect_go/schemas"
)

ctx := context.Background()
client := businnect.NewClient(os.Getenv("BUSINNECT_API_TOKEN"), "")
```

### Create a Post

```go
title := "We just launched"
post, err := client.Micropost.Create(ctx, resources.CreateMicropostRequest{
	Title: &title,
	Body:  "Our new product is live.",
	Tags:  []string{"product"},
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(post.PublicID, post.Link)
```

### Comment, Vote and Delete

```go
_, err = client.Micropost.Create(ctx, resources.CreateMicropostRequest{
	Body:                    "Thank you all.",
	ParentMicropostPublicID: &post.PublicID,
})
_, err = client.Micropost.Vote(ctx, post.PublicID)
err = client.Micropost.Delete(ctx, post.PublicID)
```

### Write a Blog Article

```go
data, err := os.ReadFile("cover.png")
cover, err := client.File.Upload(ctx, data, "image/png")
article, err := client.Blog.Create(ctx, schemas.CreateBlogRequest{
	Title:           "How we started",
	Category:        schemas.AdminBlogCategoryGuide,
	Body:            "# Our first month",
	CoverImage:      &cover.File,
	SubmitForReview: false,
})
published, err := client.AdminBlog.List(ctx)
```

Set the review field to true to publish at once. With false the article stays a private draft.

### Receive Webhooks

```go
endpoint, err := client.Webhook.Create(ctx, schemas.CreateWebhookRequest{
	Name:       "My server",
	URL:        "https://example.com/webhooks",
	EventTypes: []string{"COMMENT_CREATED"},
})
fmt.Println(*endpoint.Secret)
```

Store the secret when it is created. Later reads leave it out.

## Error Handling

```go
_, err = client.Account.Me(ctx)
var apiErr *businnect.ApiError
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.Status, apiErr.Message, apiErr.Body)
}
```

`401` means the token is not valid, `402` means there is no active paid membership, `422` means a field is not accepted, and `429` means too many requests.

## Rate Limits

Each token may send 60 requests per minute.

## Tests

```bash
go test ./...
```

The tests use a local mock and send nothing to Businnect. Set `BUSINNECT_TEST_TOKEN` to also run one live test, which only reads your username.

## License

MIT
