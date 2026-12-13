package dto

import (
	"encoding/json"
	"testing"
)

func TestTodoPageResponseUsesSpringPagedModelShape(t *testing.T) {
	response := TodoPageResponse{
		Content: []TodoResponse{},
		Page:    PageMetadata{Size: 20, Number: 0, TotalElements: 0, TotalPages: 0},
	}

	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal paged response: %v", err)
	}
	const want = `{"content":[],"page":{"size":20,"number":0,"totalElements":0,"totalPages":0}}`
	if string(encoded) != want {
		t.Fatalf("paged response JSON = %s, want %s", encoded, want)
	}
}

func TestLoginResponseUsesCamelCase(t *testing.T) {
	data, err := json.Marshal(LoginResponse{TokenType: "Bearer", AccessToken: "token", ExpiresIn: 1800}) //nolint:gosec // Deliberate serialization of a fake token verifies the response contract.
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"tokenType", "accessToken", "expiresIn", "refreshToken"} {
		if _, ok := fields[key]; !ok {
			t.Errorf("missing %s in %s", key, data)
		}
	}
	if len(fields) != 4 {
		t.Errorf("unexpected response fields: %s", data)
	}
}
