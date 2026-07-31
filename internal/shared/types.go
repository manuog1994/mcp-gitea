// Package shared defines reusable input types shared across every tool domain.
//
// These types live in the foundation package (not under a specific tool domain
// like tools/repos) so that any future domain can depend on them without
// pulling in repositories-specific code.
package shared

// OwnerRepo identifies a single repository by its owner login and name.
// It is embedded into tool input structs that target one repository.
type OwnerRepo struct {
	Owner string `json:"owner" jsonschema:"description=Repository owner login"`
	Repo  string `json:"repo"  jsonschema:"description=Repository name"`
}

// Pagination carries list-paging parameters. Both fields are optional: when a
// caller omits them (zero value), Defaults normalizes them before the request
// is built, so the JSON schema and the Gitea ListOptions agree.
type Pagination struct {
	Page     int `json:"page,omitempty"      jsonschema:"description=1-based page (default 1)"`
	PageSize int `json:"page_size,omitempty" jsonschema:"description=Items per page (default 30)"`
}

// Defaults returns a copy of p with empty paging fields normalized:
// page 0 becomes 1, and page_size 0 becomes 30. Explicit values are preserved.
// Normalization happens in-handler before building gitea.ListOptions, which
// keeps the mapping testable and independent of the SDK's Page-vs-*Page shape.
func (p Pagination) Defaults() Pagination {
	if p.Page == 0 {
		p.Page = 1
	}
	if p.PageSize == 0 {
		p.PageSize = 30
	}
	return p
}
