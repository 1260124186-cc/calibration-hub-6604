package domain

import "fmt"

type ValidationError struct {
	Field   string
	Message string
}

func (errorValue ValidationError) Error() string {
	if errorValue.Field == "" {
		return errorValue.Message
	}
	return fmt.Sprintf("%s: %s", errorValue.Field, errorValue.Message)
}

type NotFoundError struct {
	Resource string
	ID       string
}

func (errorValue NotFoundError) Error() string {
	return fmt.Sprintf("%s %q not found", errorValue.Resource, errorValue.ID)
}

type ConflictError struct {
	Message string
}

func (errorValue ConflictError) Error() string {
	return errorValue.Message
}

type RuleError struct {
	Message string
}

func (errorValue RuleError) Error() string {
	return errorValue.Message
}

func IsClientError(err error) bool {
	switch err.(type) {
	case ValidationError, NotFoundError, ConflictError, RuleError:
		return true
	default:
		return false
	}
}
