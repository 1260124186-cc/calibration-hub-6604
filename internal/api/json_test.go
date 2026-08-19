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

func TestDecodeJSONRejectsTrailingGarbage(t *testing.T) {
	cases := map[string]string{
		"plain garbage": `{"a":1} xxx`,
		"partial json":  `{"a":1} {bad`,
		"scalar extra":  `{"a":1} 123`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			request, err := http.NewRequest(http.MethodPost, "/api/plans", strings.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			var input map[string]any
			if err := decodeJSON(request, &input); err == nil {
				t.Fatal("expected trailing content to be rejected")
			}
		})
	}
}

func TestDecodeJSONAcceptsSingleJSON(t *testing.T) {
	cases := map[string]string{
		"plain":      `{"device_id":"sensor-alpha","operator":"op"}`,
		"with space": `{"device_id":"sensor-alpha"}   `,
		"with nl":    "{\"device_id\":\"sensor-alpha\"}\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			request, err := http.NewRequest(http.MethodPost, "/api/plans", strings.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			var input map[string]any
			if err := decodeJSON(request, &input); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
