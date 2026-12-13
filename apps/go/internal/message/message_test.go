package message

import "testing"

func TestEnglishMessages(t *testing.T) {
	if got := Text("validation.required"); got != "This field is required." {
		t.Fatalf("default message: %q", got)
	}
	if got := Text("missing"); got != "missing" {
		t.Fatalf("missing key: %q", got)
	}
}
