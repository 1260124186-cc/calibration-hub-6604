package api

import (
	"net/http"
	"strings"
	"testing"
)

func TestDecodeJSONRejectsTrailingJSON(t *testing.T) {
	request, err := http.NewRequest(http.MethodPost, "/api/plans", strings.NewReader(`{"device_id":"sensor-alpha","operator":"op","target_min":10,"target_max":20,"steps":[12,18]} {"extra":true}`))
	if err != nil {
		t.Fatal(err)
	}
	var input map[string]any
	if err := decodeJSON(request, &input); err == nil {
		t.Fatal("expected trailing JSON to be rejected")
	}
}
