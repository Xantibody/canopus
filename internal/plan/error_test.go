package plan_test

import (
	"reflect"
	"testing"

	"github.com/Xantibody/canopus/internal/plan"
)

func TestErrorsKeepsTheErrorLinesOfWhatPlanPrintedToStderr(t *testing.T) {
	t.Parallel()

	got := plan.Errors(`Installing r2 ...
Error: r2.Bucket.jobs: resource has prevent_destroy set
  caused by: the configuration
Error: 1 resource(s) are protected from destruction
`)

	want := []string{
		"Error: r2.Bucket.jobs: resource has prevent_destroy set",
		"Error: 1 resource(s) are protected from destruction",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Errors() = %#v, want %#v", got, want)
	}
}

func TestErrorsFindsNoneInAnEmptyStderr(t *testing.T) {
	t.Parallel()

	if got := plan.Errors(""); len(got) != 0 {
		t.Errorf("Errors(\"\") = %#v, want none", got)
	}
}
