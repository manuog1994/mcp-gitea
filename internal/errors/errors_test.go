package errors

import (
	"net/http"
	"strings"
	"testing"

	"code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// resp returns a gitea.Response carrying an http.Response with the given status.
func resp(status int) *gitea.Response {
	return &gitea.Response{Response: &http.Response{StatusCode: status}}
}

func TestToMCPError(t *testing.T) {
	tests := []struct {
		name      string
		resp      *gitea.Response
		err       error
		wantInMsg string
	}{
		{"transport error when resp nil", nil, errUnreachable{}, "unable to reach Gitea"},
		{"unreachable when resp nil even without err", nil, nil, "unable to reach Gitea"},
		{"401 unauthorized", resp(401), nil, "unauthorized"},
		{"403 forbidden", resp(403), nil, "forbidden"},
		{"404 not found", resp(404), nil, "not found"},
		{"409 conflict", resp(409), nil, "conflict"},
		{"422 validation error", resp(422), nil, "validation error"},
		{"500 server error", resp(500), nil, "Gitea server error"},
		{"503 server error", resp(503), nil, "Gitea server error"},
		{"other status is unexpected", resp(418), nil, "unexpected Gitea status"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := ToMCPError(tt.resp, tt.err)
			if r == nil {
				t.Fatal("expected a non-nil CallToolResult")
			}
			if !r.IsError {
				t.Error("expected IsError=true, got false")
			}
			text := resultText(t, r)
			if !strings.Contains(text, tt.wantInMsg) {
				t.Errorf("message: got %q, want it to contain %q", text, tt.wantInMsg)
			}
		})
	}
}

// resultText extracts the joined text content from a CallToolResult.
func resultText(t *testing.T, r *mcp.CallToolResult) string {
	t.Helper()
	var out string
	for _, c := range r.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			out += tc.Text
		}
	}
	if out == "" {
		t.Fatalf("expected non-empty text content, got %v", r.Content)
	}
	return out
}

type errUnreachable struct{}

func (errUnreachable) Error() string { return "dial tcp: connection refused" }
