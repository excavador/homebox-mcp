package server

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"runtime/debug"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const internalError = "internal error: this call failed; a change may have been made, so check before you try again"

// recovered answers a tool call that panicked with an error. The SDK does not: a
// panic would end the process, and with it the calls of everybody. A goroutine
// that a tool starts is not covered; none does so now.
//
// http.ErrAbortHandler needs no exception: tools run on the SDK's goroutines,
// where no HTTP server would catch it.
func recovered(log *slog.Logger) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (res mcp.Result, err error) {
			call, ok := req.GetParams().(*mcp.CallToolParamsRaw)
			if !ok {
				return next(ctx, method, req)
			}

			defer func() {
				p := recover()
				if p == nil {
					return
				}

				// The value may hold inventory data or a token, so only the type
				// is logged. The errors of the runtime name indexes and types.
				what := fmt.Sprintf("%T", p)
				if err, ok := p.(runtime.Error); ok {
					what = err.Error()
				}

				log.Error("panic in a tool", "tool", call.Name, "panic", what, "stack", string(debug.Stack()))
				res, err = &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: internalError}}}, nil
			}()

			return next(ctx, method, req)
		}
	}
}
