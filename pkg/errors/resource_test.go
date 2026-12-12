package errors_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/spy16/droplets/pkg/errors"
)

func TestResourceErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, rType, rID string
		build            func(string, string) error
		wantType         string
		wantCode         int
	}{
		{"post not found", "post", "42", errors.ResourceNotFound, errors.TypeResourceNotFound, http.StatusNotFound},
		{"user conflict", "user", "alice", errors.Conflict, errors.TypeResourceConflict, http.StatusConflict},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.build(tc.rType, tc.rID)
			if got := errors.Type(err); got != tc.wantType {
				t.Fatalf("Type(err) = %q, want %q", got, tc.wantType)
			}
			if e, ok := err.(*errors.Error); !ok || e.Code != tc.wantCode {
				t.Fatalf("err = %#v, want *errors.Error with Code %d", err, tc.wantCode)
			}
			wantCtx := map[string]interface{}{"resource_type": tc.rType, "resource_id": tc.rID}
			assertErrorJSON(t, err, tc.wantType, wantCtx)
		})
	}
}

func assertErrorJSON(t *testing.T, err error, wantType string, wantCtx map[string]interface{}) {
	t.Helper()
	raw, mErr := json.Marshal(err)
	if mErr != nil {
		t.Fatalf("json.Marshal: %v", mErr)
	}
	var payload map[string]interface{}
	if uErr := json.Unmarshal(raw, &payload); uErr != nil {
		t.Fatalf("json.Unmarshal: %v", uErr)
	}
	if payload["type"] != wantType {
		t.Fatalf("json type = %v, want %q", payload["type"], wantType)
	}
	if !reflect.DeepEqual(payload["context"], wantCtx) {
		t.Fatalf("json context = %#v, want %#v", payload["context"], wantCtx)
	}
	_, hasLower := payload["code"]
	_, hasUpper := payload["Code"]
	if hasLower || hasUpper {
		t.Fatalf("json must omit code field: %s", raw)
	}
}
