package service

import "github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat"

// ResponsesInputHasFunctionCallOutputNamed reports whether the top-level input
// array holds an object item whose type is "function_call_output" and whose
// name starts with one of namePrefixes. Keys and string values are compared
// after JSON unescaping, through a zero-copy view of body. When a member is
// duplicated, the first occurrence is read; callers that decode the body
// treat duplicate members separately.
func ResponsesInputHasFunctionCallOutputNamed(body []byte, namePrefixes ...string) bool {
	return apicompat.ResponsesInputHasFunctionCallOutputNamed(body, namePrefixes...)
}
