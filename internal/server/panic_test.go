package server

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/excavador/homebox-mcp/internal/homebox"
)

// A tool that panics fails that one call. The log says where and never what: the
// value may hold inventory data or a token.
func TestAPanicFailsOneCall(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	t.Cleanup(srv.Close)

	var log bytes.Buffer

	s := New(homebox.New(srv.URL, "t"), "test", WithLogger(slog.New(slog.NewJSONHandler(&log, nil))))
	mcp.AddTool(s, &mcp.Tool{Name: "boom"}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
		panic(errors.New("grey pigeons"))
	})
	mcp.AddTool(s, &mcp.Tool{Name: "index"}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
		var none []int
		return nil, none[len(none)], nil
	})

	ct, st := mcp.NewInMemoryTransports()

	ss, err := s.Connect(t.Context(), st, nil)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = ss.Close() })

	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(t.Context(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = cs.Close() })

	for _, name := range []string{"boom", "index"} {
		res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: name})
		if err != nil {
			t.Fatal(err)
		}

		got := res.Content[0].(*mcp.TextContent).Text
		if !res.IsError || got != internalError || strings.Contains(got, "pigeons") {
			t.Errorf("the answer of %s: %v %s", name, res.IsError, got)
		}
	}

	res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "homebox_list_tags"})
	if err != nil || res.IsError {
		t.Fatalf("the next call: %v %+v", err, res)
	}

	got := log.String()
	for _, want := range []string{`"tool":"boom"`, `"panic":"*errors.errorString"`, "index out of range", "panic_test.go"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in the log: %s", want, got)
		}
	}

	if strings.Contains(got, "pigeons") {
		t.Errorf("the value is in the log: %s", got)
	}
}
