package box

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Handlers resolved by introspection must work over HTTP/2, where the
// server's ResponseWriter is not a pointer since Go 1.27.
func TestIntrospectionOverHTTP2(t *testing.T) {
	b := NewBox()
	b.Resource("/hello").WithActions(
		Get(func(ctx context.Context, w http.ResponseWriter, r *http.Request) string {
			w.Header().Set("X-Proto", r.Proto)
			return "hi"
		}),
	)

	srv := httptest.NewUnstartedServer(b)
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/hello")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.ProtoMajor != 2 {
		t.Fatalf("wanted HTTP/2, got %s", resp.Proto)
	}
	if resp.StatusCode != http.StatusOK || strings.TrimSpace(string(body)) != `"hi"` {
		t.Fatalf("got %d %q", resp.StatusCode, body)
	}
	if resp.Header.Get("X-Proto") != "HTTP/2.0" {
		t.Fatalf("ResponseWriter not injected: %q", resp.Header.Get("X-Proto"))
	}
}
