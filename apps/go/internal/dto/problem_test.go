package dto

import (
	"net/http"
	"testing"
)

func TestUnknownProblemCodesPreserveHTTPStatus(t *testing.T) {
	if got := APIErrorCode("UNKNOWN").HTTPStatus(); got != http.StatusInternalServerError {
		t.Fatalf("unknown code status = %d, want 500", got)
	}
	problem := ProblemForStatus(499)
	if problem.Status != 499 || problem.Code != "HTTP_499" || problem.Error() != problem.Detail {
		t.Fatalf("unknown HTTP problem = %+v", problem)
	}
	if got := ValidationMessageKey("unrecognized"); got != "validation.invalid" {
		t.Fatalf("unknown field message key = %q", got)
	}
}
