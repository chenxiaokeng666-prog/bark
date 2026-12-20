package git

import (
	"strings"
	"testing"
)

func TestFilterDiffKeepsHeadersWhenReviewedFileRenamedToIgnored(t *testing.T) {
	diff := strings.Join([]string{
		"diff --git a/api.go b/api.pb.go",
		"similarity index 95%",
		"rename from api.go",
		"rename to api.pb.go",
		"--- a/api.go",
		"+++ b/api.pb.go",
		"@@ -1,2 +1,2 @@",
		"-old line",
		"+new line",
		"diff --git a/keep.go b/keep.go",
		"--- a/keep.go",
		"+++ b/keep.go",
		"@@ -1 +1 @@",
		"-a",
		"+b",
	}, "\n")
	rules, err := parseIgnore("*.pb.go\n")
	if err != nil {
		t.Fatal(err)
	}
	kept, ignored, removed := filterDiff(diff, rules)

	if !strings.Contains(kept, "rename from api.go") || !strings.Contains(kept, "rename to api.pb.go") {
		t.Fatalf("kept diff missing rename headers:\n%s", kept)
	}
	if strings.Contains(kept, "-old line") || strings.Contains(kept, "+new line") {
		t.Fatalf("kept diff should omit ignored target body hunks:\n%s", kept)
	}
	if !strings.Contains(kept, "diff --git a/keep.go b/keep.go") {
		t.Fatalf("kept diff missing subsequent non-ignored file:\n%s", kept)
	}
	if !strings.Contains(removed, "+new line") {
		t.Fatalf("removed diff missing ignored target body:\n%s", removed)
	}
	if len(ignored) != 1 || ignored[0] != "api.pb.go" {
		t.Fatalf("ignored = %v, want [api.pb.go]", ignored)
	}
}

func TestFilterDiffDropsRenameWhenBothPathsIgnored(t *testing.T) {
	diff := strings.Join([]string{
		"diff --git a/a.pb.go b/b.pb.go",
		"similarity index 100%",
		"rename from a.pb.go",
		"rename to b.pb.go",
	}, "\n")
	rules, err := parseIgnore("*.pb.go\n")
	if err != nil {
		t.Fatal(err)
	}
	kept, ignored, _ := filterDiff(diff, rules)
	if strings.TrimSpace(kept) != "" {
		t.Fatalf("expected fully ignored rename to be dropped, got:\n%s", kept)
	}
	if len(ignored) != 1 || ignored[0] != "b.pb.go" {
		t.Fatalf("ignored = %v, want [b.pb.go]", ignored)
	}
}
