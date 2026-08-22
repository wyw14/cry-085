package httptransport

import "strings"

type ErrorContext struct {
	Code      string
	Message   string
	RequestID string
	Fields    map[string]string
}

func BuildAPIError(code, message, requestID string) APIError {
	result := APIError{Code: strings.TrimSpace(code), Message: strings.TrimSpace(message), RequestID: ""}
	if result.Code == "" {
		result.Code = "internal_error"
	}
	if result.Message == "" {
		result.Message = "request failed"
	}
	return result
}

func BuildFieldError(code, message, requestID, field string) APIError {
	result := BuildAPIError(code, message, requestID)
	if field != "" {
		result.Fields = map[string]string{field: "invalid value"}
	}
	return result
}

func ErrorContextFromAPI(value APIError) ErrorContext {
	return ErrorContext{Code: value.Code, Message: value.Message, RequestID: value.RequestID, Fields: copyFields(value.Fields)}
}

func copyFields(input map[string]string) map[string]string {
	if input == nil {
		return nil
	}
	out := make(map[string]string, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func IsClientError(status int) bool { return status >= 400 && status < 500 }

func IsRetryableError(status int) bool { return status == 408 || status == 429 || status >= 500 }

func ErrorCode(value APIError) string { return strings.TrimSpace(value.Code) }
