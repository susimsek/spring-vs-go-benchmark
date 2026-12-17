package dto

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestResponseJSONOmitsOptionalNullAndKeepsFalse(t *testing.T) {
	problemJSON, err := json.Marshal(ProblemForStatus(http.StatusBadRequest))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(problemJSON), `"violations"`) || strings.Contains(string(problemJSON), ":null") {
		t.Fatalf("unexpected null in problem response: %s", problemJSON)
	}
	todoJSON, err := json.Marshal(TodoResponse{Completed: false})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(todoJSON), `"completed":false`) || strings.Contains(string(todoJSON), ":null") {
		t.Fatalf("unexpected todo response: %s", todoJSON)
	}
}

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
