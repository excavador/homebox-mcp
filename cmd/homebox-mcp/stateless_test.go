package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// A client that connected before a restart must still be served after it.
func TestClientSurvivesAServerRestart(t *testing.T) {
	newHandler := func() *http.Handler {
		s := mcp.NewServer(&mcp.Implementation{Name: "server", Version: "0"}, nil)
		mcp.AddTool(s, &mcp.Tool{Name: "ping", Description: "ping"}, func(
			context.Context, *mcp.CallToolRequest, struct{},
		) (*mcp.CallToolResult, any, error) {
			return &mcp.CallToolResult{}, nil, nil
		})
		h := mcpMux(streamableHandler(s))

		return &h
	}

	var current atomic.Pointer[http.Handler]
	current.Store(newHandler())

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		(*current.Load()).ServeHTTP(w, r)
	}))
	defer srv.Close()

	client := mcp.NewClient(&mcp.Implementation{Name: "client", Version: "0"}, nil)

	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: srv.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()

	current.Store(newHandler()) // the restart

	if _, err := session.ListTools(t.Context(), nil); err != nil {
		t.Fatalf("list tools after a restart: %v", err)
	}
}
