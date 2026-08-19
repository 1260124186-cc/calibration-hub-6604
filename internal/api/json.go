package api

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func decodeJSON(request *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid JSON request: %w", err)
	}
	// 拒绝合法 JSON 之后的残留内容：More 跳过尾随空白，只要还有非空白内容就报错
	if decoder.More() {
		return fmt.Errorf("invalid JSON request: unexpected trailing content")
	}
	return nil
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(value); err != nil {
		return
	}
}
