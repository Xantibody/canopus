package comment_test

import (
	"errors"
	"flag"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/Xantibody/canopus/internal/comment"
	"github.com/Xantibody/canopus/internal/plan"
)

var update = flag.Bool("update", false, "rewrite the expected comments in testdata from the current output")

// Each sample in testdata is a plan's stdout (<name>.txt), and optionally its
// stderr (<name>.err) and a budget (<name>.budget); <name>.golden is the comment
// expected for it.
func TestRenderMatchesTheSamples(t *testing.T) {
	t.Parallel()

	testdata := openTestdata(t)
	samples, err := fs.Glob(testdata.FS(), "*.txt")
	if err != nil || len(samples) == 0 {
		t.Fatalf("no samples in testdata: %v", err)
	}
	for _, sample := range samples {
		name := strings.TrimSuffix(sample, ".txt")
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			matchSample(t, testdata, name)
		})
	}
}

func matchSample(t *testing.T, testdata *os.Root, name string) {
	t.Helper()

	got := comment.Render(
		plan.Parse(read(t, testdata, name+".txt")),
		plan.Errors(read(t, testdata, name+".err")),
		budget(t, testdata, name),
	)

	if *update {
		if err := testdata.WriteFile(name+".golden", []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	if want := read(t, testdata, name+".golden"); got != want {
		t.Errorf("Render(%s.txt) =\n%s\nwant (%s.golden)\n%s", name, got, name, want)
	}
}

func openTestdata(t *testing.T) *os.Root {
	t.Helper()
	root, err := os.OpenRoot("../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	return root
}

// budget returns the sample's budget, or the default when it has none.
func budget(t *testing.T, testdata *os.Root, name string) int {
	t.Helper()
	b := strings.TrimSpace(read(t, testdata, name+".budget"))
	if b == "" {
		return comment.DefaultBudget
	}
	n, err := strconv.Atoi(b)
	if err != nil {
		t.Fatalf("%s.budget: %v", name, err)
	}
	return n
}

// read returns the file's content, or "" when there is no such file.
func read(t *testing.T, root *os.Root, name string) string {
	t.Helper()
	b, err := root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
