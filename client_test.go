package businnect

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestErrorCarriesStatusMessageAndBody(t *testing.T) {
	for _, tt := range []struct{ body, want string }{
		{`{"detail":"USER-API-TOKEN is not valid"}`, "api error: USER-API-TOKEN is not valid"},
		{`no json`, "api error: status 401"},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(tt.body))
		}))
		_, err := NewClient("test-token", server.URL).Account.Me(context.Background())
		server.Close()
		var apiErr *ApiError
		if !errors.As(err, &apiErr) || apiErr.Status != 401 || apiErr.Body != tt.body || err.Error() != tt.want {
			t.Errorf("got %v", err)
		}
	}
}

func TestLiveSmokeReadOnly(t *testing.T) {
	token := os.Getenv("BUSINNECT_TEST_TOKEN")
	if token == "" {
		t.Skip("BUSINNECT_TEST_TOKEN not set")
	}
	me, err := NewClient(token, "").Account.Me(context.Background())
	if err != nil || me.Username == "" {
		t.Fatalf("me=%v err=%v", me, err)
	}
}
