package resources_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	businnect "github.com/BusinnectCode/businnect_go"
	"github.com/BusinnectCode/businnect_go/resources"
	"github.com/BusinnectCode/businnect_go/schemas"
)

const (
	id        = "11111111-2222-3333-4444-555555555555"
	blog      = `{"id":"` + id + `","title":"T","slug":"t","body":"B","category":"GUIDE","cover":null,"status":"DRAFT","vote_count":2}`
	hook      = `{"id":"` + id + `","name":"n","url":"https://x.test","event_types":["COMMENT_CREATED"],"is_active":true,"secret":"s"}`
	hooksPath = "/api/v1/client/outbound-webhooks"
)

var ctx = context.Background()

func ptr[T any](v T) *T { return &v }

// mock answers every call with a fixed status and body and records the last request.
type seen struct{ line, token, body string }

func mock(t *testing.T, status int, body string) (*businnect.Client, *seen) {
	t.Helper()
	s := &seen{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		*s = seen{r.Method + " " + r.URL.RequestURI(), r.Header.Get("USER-API-TOKEN"), string(data)}
		w.WriteHeader(status)
		if status != http.StatusNoContent {
			_, _ = io.WriteString(w, body)
		}
	}))
	t.Cleanup(server.Close)
	return businnect.NewClient("test-token", server.URL+"/"), s
}

func page(row string) string { return `{"list":[` + row + `],"total_list":1,"total_pages":1}` }

func check(t *testing.T, err error, s *seen, line string, parts ...string) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if s.line != line {
		t.Fatalf("got %q, want %q", s.line, line)
	}
	for _, part := range parts {
		if !strings.Contains(s.body, part) {
			t.Fatalf("body %q lacks %q", s.body, part)
		}
	}
}

func field(name, value string) string { return `name="` + name + "\"\r\n\r\n" + value + "\r\n" }

func TestCreatePostLeavesOutWhatIsNotSet(t *testing.T) {
	c, s := mock(t, 201, `{"public_id":"p1","link":"/post/p1"}`)
	post, err := c.Micropost.Create(ctx, resources.CreateMicropostRequest{
		Title: ptr("Hello"), Body: "First post", Tags: []string{"product", "ai"}, IsPromotion: true,
	})
	check(t, err, s, "POST /api/v1/client/micropost", field("title", "Hello"), field("post_type", "TEXT"),
		field("tags", `["product","ai"]`), field("is_promotion", "true"))
	if post.PublicID != "p1" || s.token != "test-token" || strings.Contains(s.body, "allow_comments") {
		t.Fatalf("post=%v seen=%v", post, s)
	}
}

func TestCreateCommentWithFile(t *testing.T) {
	c, s := mock(t, 201, `{"public_id":"p2","link":"/post/p2"}`)
	_, err := c.Micropost.Create(ctx, resources.CreateMicropostRequest{
		Body: "Nice", PostType: schemas.PostTypeMedia, DisableComments: true,
		ParentMicropostPublicID: ptr("p1"), ParentMicropostCommentPublicID: ptr("c1"),
		File: &resources.FilePayload{Filename: "a.png", Reader: strings.NewReader("abc"), MimeType: "image/png"},
	})
	check(t, err, s, "POST /api/v1/client/micropost", field("parent_micropost_public_id", "p1"),
		field("parent_micropost_comment_public_id", "c1"), field("allow_comments", "false"),
		"filename=\"a.png\"\r\nContent-Type: image/png\r\n\r\nabc\r\n")
}

func TestDeleteAndVoteNameThePostInTheQuery(t *testing.T) {
	c, s := mock(t, 204, "")
	check(t, c.Micropost.Delete(ctx, "a b"), s, "DELETE /api/v1/client/micropost?public_id=a+b")

	c, s = mock(t, 200, `{"user_voted":true}`)
	vote, err := c.Micropost.Vote(ctx, id)
	check(t, err, s, "PATCH /api/v1/client/micropost/vote?public_id="+id)
	if !vote.UserVoted {
		t.Fatal("vote was not read")
	}
}

func TestChatAccountAndFile(t *testing.T) {
	c, s := mock(t, 201, `{"public_id":"m1","link":"/chat/thread/7"}`)
	_, err := c.Chat.SendMessage(ctx, "7", "Hello")
	check(t, err, s, "POST /api/v1/client/chat/thread/message", `"thread_public_id":"7"`, `"message":"Hello"`)

	c, s = mock(t, 200, `{"username":"someone"}`)
	me, err := c.Account.Me(ctx)
	check(t, err, s, "GET /api/v1/client/me")

	c, s = mock(t, 200, page(`{"name":"founders","total_members":3}`))
	list, err := c.Account.Communities(ctx, resources.PageOptions{Limit: ptr(5)})
	check(t, err, s, "GET /api/v1/client/community/list?limit=5")
	if me.Username != "someone" || list.List[0].TotalMembers != 3 {
		t.Fatal("answers were not read")
	}

	c, s = mock(t, 204, "")
	check(t, c.Account.RevokeToken(ctx), s, "DELETE /api/v1/client/api-token")

	c, s = mock(t, 201, `{"id":"1","file":"https://x.test/a.png"}`)
	file, err := c.File.Upload(ctx, []byte("abc"), "image/jpeg")
	check(t, err, s, "POST /api/v1/client/file", field("file", "data:image/jpeg;base64,YWJj"))
	if file.File != "https://x.test/a.png" {
		t.Fatal("link was not read")
	}
}

func TestBlogs(t *testing.T) {
	c, s := mock(t, 200, page(blog))
	list, err := c.AdminBlog.ListWithParams(ctx, resources.ListAdminBlogsRequest{Category: ptr("GUIDE"), Limit: ptr(5)})
	check(t, err, s, "GET /api/public/admin/blog/list?category=GUIDE&limit=5")
	if list.List[0].VoteCount != 2 {
		t.Fatal("list was not read")
	}
	mine, err := c.Blog.ListMine(ctx, resources.PageOptions{Skip: ptr(0), Limit: ptr(20)})
	check(t, err, s, "GET /api/v1/client/blog/list?limit=20&skip=0")
	if mine.List[0].ID != id {
		t.Fatal("own list was not read")
	}

	c, s = mock(t, 200, "null")
	article, err := c.AdminBlog.Get(ctx, "none")
	check(t, err, s, "GET /api/public/admin/blog?slug=none")
	if article != nil {
		t.Fatal("expected no article")
	}

	request := schemas.CreateBlogRequest{Title: "T", Category: schemas.AdminBlogCategoryGuide, Body: "B"}
	c, s = mock(t, 201, blog)
	_, err = c.Blog.Create(ctx, request)
	check(t, err, s, "POST /api/v1/client/blog")
	if s.body != `{"title":"T","category":"GUIDE","body":"B","submit_for_review":false}` {
		t.Fatal(s.body)
	}
	_, err = c.Blog.Update(ctx, schemas.UpdateBlogRequest{ID: id, CreateBlogRequest: request})
	check(t, err, s, "PATCH /api/v1/client/blog", `{"id":"`+id+`","title":"T"`)
}

func TestWebhooks(t *testing.T) {
	c, s := mock(t, 200, "["+hook+"]")
	hooks, err := c.Webhook.List(ctx)
	check(t, err, s, "GET "+hooksPath)
	if len(hooks) != 1 || hooks[0].EventTypes[0] != "COMMENT_CREATED" {
		t.Fatal("hooks were not read")
	}

	c, s = mock(t, 200, hook)
	made, err := c.Webhook.Create(ctx, schemas.CreateWebhookRequest{Name: "n", URL: "https://x.test", EventTypes: []string{"COMMENT_CREATED"}})
	check(t, err, s, "POST "+hooksPath)
	if *made.Secret != "s" || s.body != `{"name":"n","url":"https://x.test","event_types":["COMMENT_CREATED"]}` {
		t.Fatal(s.body)
	}
	_, err = c.Webhook.Get(ctx, id)
	check(t, err, s, "GET "+hooksPath+"/"+id)
	_, err = c.Webhook.Update(ctx, id, schemas.UpdateWebhookRequest{IsActive: ptr(false)})
	check(t, err, s, "PATCH "+hooksPath+"/"+id, `{"is_active":false}`)
	_, err = c.Webhook.RotateSecret(ctx, id)
	check(t, err, s, "POST "+hooksPath+"/"+id+"/rotate-secret")

	c, s = mock(t, 204, "")
	check(t, c.Webhook.Delete(ctx, id), s, "DELETE "+hooksPath+"/"+id)

	c, s = mock(t, 200, `{"list":[{"id":"d","payload":{"event_id":"e"},"attempt_count":1}]}`)
	sent, err := c.Webhook.Deliveries(ctx, id, ptr(10), nil)
	check(t, err, s, "GET "+hooksPath+"/"+id+"/deliveries?limit=10")
	if string(sent[0].Payload) != `{"event_id":"e"}` {
		t.Fatal("payload was not read")
	}
}
