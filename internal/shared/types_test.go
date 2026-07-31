package shared

import "testing"

func TestPagination_Defaults_AppliedWhenZero(t *testing.T) {
	p := Pagination{Page: 0, PageSize: 0}.Defaults()
	if p.Page != 1 {
		t.Errorf("Page: got %d, want 1 (default applied)", p.Page)
	}
	if p.PageSize != 30 {
		t.Errorf("PageSize: got %d, want 30 (default applied)", p.PageSize)
	}
}

func TestPagination_Defaults_PreserveExplicitValues(t *testing.T) {
	p := Pagination{Page: 5, PageSize: 10}.Defaults()
	if p.Page != 5 {
		t.Errorf("Page: got %d, want 5 (explicit value preserved)", p.Page)
	}
	if p.PageSize != 10 {
		t.Errorf("PageSize: got %d, want 10 (explicit value preserved)", p.PageSize)
	}
}

func TestOwnerRepo_CarriesIdentity(t *testing.T) {
	or := OwnerRepo{Owner: "manuog1994", Repo: "mcp-gitea"}
	if or.Owner != "manuog1994" {
		t.Errorf("Owner: got %q, want %q", or.Owner, "manuog1994")
	}
	if or.Repo != "mcp-gitea" {
		t.Errorf("Repo: got %q, want %q", or.Repo, "mcp-gitea")
	}
}
