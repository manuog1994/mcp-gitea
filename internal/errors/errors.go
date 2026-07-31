// Package errors maps Gitea API failures into user-facing MCP tool errors.
//
// A tool handler calls the Gitea SDK and receives (data, *gitea.Response, err).
// When the call fails (transport error or HTTP status >= 400), the handler
// hands the response/error pair to ToMCPError, which returns a *mcp.CallToolResult
// with IsError=true and a human-readable message. The model can then read the
// error and self-correct.
//
// The hard error returned by a handler (its second return value) is reserved
// for programmer or SDK bugs, never for ordinary API statuses.
package errors

import (
	"fmt"

	"code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ToMCPError maps a Gitea response/error pair to an MCP CallToolResult that
// reports IsError=true in every branch. It is the single place that translates
// Gitea statuses into model-facing messages, so handlers in any tool domain can
// share one mapping.
//
// Discriminator: resp is the source of truth. The Gitea SDK returns BOTH a
// populated *Response (with StatusCode set) AND a non-nil error on non-2xx
// statuses (see statusCodeToErr), so we map by status whenever we got an HTTP
// response at all. Only a nil response means a true transport/unreachable
// failure, in which case err carries the network detail.
// Recognized statuses (401/403/404/409/422) map to specific messages; 5xx maps
// to a server-error message; anything else maps to an unexpected-status message.
func ToMCPError(resp *gitea.Response, err error) *mcp.CallToolResult {
	r := &mcp.CallToolResult{}
	switch {
	case resp == nil: // transport / unreachable: no HTTP response received
		r.SetError(fmt.Errorf("unable to reach Gitea: %w", err))
	default:
		switch resp.StatusCode {
		case 401:
			r.SetError(fmt.Errorf("unauthorized: check GITEA_TOKEN"))
		case 403:
			r.SetError(fmt.Errorf("forbidden: token lacks the required scope"))
		case 404:
			r.SetError(fmt.Errorf("not found"))
		case 409:
			r.SetError(fmt.Errorf("conflict: resource already exists"))
		case 422:
			r.SetError(fmt.Errorf("validation error (422)"))
		default:
			if resp.StatusCode >= 500 {
				r.SetError(fmt.Errorf("Gitea server error (%d)", resp.StatusCode))
			} else {
				r.SetError(fmt.Errorf("unexpected Gitea status (%d)", resp.StatusCode))
			}
		}
	}
	return r
}
