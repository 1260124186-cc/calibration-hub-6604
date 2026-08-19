package domain

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

type IDGenerator struct {
	counter atomic.Uint64
}

func NewIDGenerator() *IDGenerator {
	generator := &IDGenerator{}
	generator.counter.Store(uint64(time.Now().UnixNano()))
	return generator
}

func (generator *IDGenerator) Next(prefix string) string {
	value := generator.counter.Add(1)
	return fmt.Sprintf("%s-%x", normalizePrefix(prefix), value)
}

func normalizePrefix(prefix string) string {
	trimmed := strings.ToLower(strings.TrimSpace(prefix))
	if trimmed == "" {
		return "item"
	}
	var builder strings.Builder
	for _, character := range trimmed {
		if (character >= 'a' && character <= 'z') || (character >= '0' && character <= '9') {
			builder.WriteRune(character)
			continue
		}
		builder.WriteByte('-')
	}
	result := strings.Trim(builder.String(), "-")
	if result == "" {
		return "item"
	}
	return result
}
