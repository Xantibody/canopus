package plan_test

import (
	"testing"

	"github.com/Xantibody/canopus/internal/plan"
)

func TestLineSignSplitsTheMarkOfAChange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		text, sign, rest string
	}{
		{"~ mode: 'basic' → 'advanced'", "~", "mode: 'basic' → 'advanced'"},
		{"+ {", "+", "{"},
		{"- OldTag: 'remove-me'", "-", "OldTag: 'remove-me'"},
		{"settings:", "", "settings:"},
		{"<- for (_, option) in cert.options", "", "<- for (_, option) in cert.options"},
	}
	for _, tt := range tests {
		sign, rest := plan.Line{Text: tt.text}.Sign()
		if sign != tt.sign || rest != tt.rest {
			t.Errorf("Line{Text: %q}.Sign() = %q, %q, want %q, %q", tt.text, sign, rest, tt.sign, tt.rest)
		}
	}
}

func TestChangeReadsAValueThatChanges(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind plan.SectionKind
		text string
		want plan.Change
		ok   bool
	}{
		{plan.ExecutionPlan, "storage_class: Standard → InfrequentAccess", plan.Change{Name: "storage_class", Before: "Standard", After: "InfrequentAccess"}, true},
		{plan.ExecutionPlan, "port: 443 → 8443 (forces replacement)", plan.Change{Name: "port", Before: "443", After: "8443", ForcesReplacement: true}, true},
		{plan.DirectiveUpdates, "prevent_destroy: true -> false", plan.Change{Name: "prevent_destroy", Before: "true", After: "false"}, true},
		{plan.ExecutionPlan, "prevent_destroy: true -> false", plan.Change{}, false},
		{plan.ExecutionPlan, "config:", plan.Change{}, false},
		{plan.ExecutionPlan, "<- for (_, option) in a → b", plan.Change{}, false},
	}
	for _, tt := range tests {
		got, ok := tt.kind.Change(tt.text)
		if got != tt.want || ok != tt.ok {
			t.Errorf("%v.Change(%q) = %#v, %v, want %#v, %v", tt.kind, tt.text, got, ok, tt.want, tt.ok)
		}
	}
}
