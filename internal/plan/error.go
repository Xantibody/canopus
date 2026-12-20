package plan

import "strings"

// Errors returns the lines starting with "Error" from what `carina plan`
// printed to stderr.
func Errors(stderr string) []string {
	var errors []string
	for line := range strings.Lines(stderr) {
		if strings.HasPrefix(line, "Error") {
			errors = append(errors, strings.TrimSuffix(line, "\n"))
		}
	}
	return errors
}
