package claims

import (
	"slices"
	"testing"
)

func TestReconcileFileLocations(t *testing.T) {
	const file = "internal/diff/policy.go"
	for _, mention := range []string{
		"policy.go:42",
		"policy.go:42:8",
		"`internal/diff/policy.go:42-58`",
		"(./internal/diff/policy.go:10:4-25:8),",
		"policy.go#L10",
		"internal\\diff\\policy.go#L10-L25.",
	} {
		got := Reconcile(Input{Summary: "Updated " + mention, Changed: []string{file}})
		if !slices.Equal(got.Verified, []string{file}) || len(got.Unreported) != 0 {
			t.Errorf("mention %q: %+v", mention, got)
		}
	}
}

func TestReconcileIgnoresURLsAndIncompleteRanges(t *testing.T) {
	got := Reconcile(Input{
		Summary: "https://example.org/main/policy.go#L1-L5 policy.go:2- policy.go#L1-L other.go:5-9",
		Changed: []string{"policy.go"},
	})
	if !slices.Equal(got.Unreported, []string{"policy.go"}) || !slices.Equal(got.Phantom, []string{"other.go"}) {
		t.Fatalf("unexpected reconciliation: %+v", got)
	}
}

func TestReconcile(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   Input
		want Result
	}{
		{
			name: "changed, omitted, unchanged and unknown files",
			in: Input{
				Summary: "Edited main.go and results.snap, added missing.go and main.go.",
				Changed: []string{"z.go", "cmd/main.go", "a.go"},
				Known:   []string{"testdata/results.snap"},
			},
			want: Result{
				Verified:   []string{"cmd/main.go"},
				Unreported: []string{"a.go", "z.go"},
				Phantom:    []string{"missing.go", "results.snap"},
			},
		},
		{
			name: "frameworks, abbreviations and URLs are prose",
			in: Input{
				Summary: "Node.js and next.js, e.g. https://example.com/app.go i.e. https://example.com/missing.go",
				Changed: []string{"app.go"},
				Known:   []string{"e.g", "i.e"},
			},
			want: Result{Unreported: []string{"app.go"}},
		},
		{
			name: "relative paths and suffixes match at directory boundaries",
			in: Input{
				Summary: "Updated ./cmd/main.go:12, internal\\diff\\policy.go:9:3 and diff/input.go. See `main.go`.",
				Changed: []string{"internal/diff/policy.go", "internal/diff/input.go", "cmd/main.go", "other/diffinput.go", "domain.go"},
			},
			want: Result{
				Verified:   []string{"cmd/main.go", "internal/diff/input.go", "internal/diff/policy.go"},
				Unreported: []string{"domain.go", "other/diffinput.go"},
			},
		},
		{
			name: "identifiers match by full name or final component",
			in: Input{
				Summary:     "Called `Run()`, `pkg.Parse()`, `pkg.Write`, `Run` and `pkg.Missing()`. Unquoted is prose.",
				IdentInDiff: func(id string) bool { return id == "Run" || id == "Parse" || id == "pkg.Write" },
			},
			want: Result{
				IdentsVerified:   []string{"Run", "pkg.Parse", "pkg.Write"},
				IdentsUnverified: []string{"pkg.Missing"},
			},
		},
		{
			name: "without a diff lookup identifiers stay unverified",
			in:   Input{Summary: "Changed `pkg.Run()` and `Count`."},
			want: Result{IdentsUnverified: []string{"Count", "pkg.Run"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Reconcile(tc.in)
			if !slices.Equal(got.Verified, tc.want.Verified) ||
				!slices.Equal(got.Unreported, tc.want.Unreported) ||
				!slices.Equal(got.Phantom, tc.want.Phantom) ||
				!slices.Equal(got.IdentsVerified, tc.want.IdentsVerified) ||
				!slices.Equal(got.IdentsUnverified, tc.want.IdentsUnverified) {
				t.Errorf("Reconcile(%q) = %+v, want %+v", tc.in.Summary, got, tc.want)
			}
		})
	}
}
