package engines

import "testing"

func TestOptionalIgnoreErrorsLine(t *testing.T) {
	if got := optionalIgnoreErrorsLine(true); got != "  ignore_errors: true\n" {
		t.Fatalf("optionalIgnoreErrorsLine(true) = %q, want ignore_errors line", got)
	}
	if got := optionalIgnoreErrorsLine(false); got != "" {
		t.Fatalf("optionalIgnoreErrorsLine(false) = %q, want empty string", got)
	}
}
