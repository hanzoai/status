package endpoint

import (
	"encoding/json/v2"
	"strings"
)

// matchesJSON compares a strict, typed subset of a JSON object in one pass
// over the response. The second result describes the condition itself, so a
// bad document fails this sample without invalidating the endpoint config.
// JSON v2 rejects duplicate names (including escaped equivalents), malformed
// Unicode and trailing documents. No body values enter ConditionResults.
func matchesJSON(condition string, body []byte) (match, valid bool) {
	spec, ok := strings.CutPrefix(condition, "matchesJSON([BODY],")
	if !ok {
		return false, false
	}
	spec, ok = strings.CutSuffix(spec, ")")
	var want, got map[string]any
	if !ok || json.Unmarshal([]byte(spec), &want) != nil || !validJSONSubset(want) {
		return false, false
	}
	if json.Unmarshal(body, &got) != nil {
		return false, true
	}
	return containsJSONSubset(got, want), true
}

func validJSONSubset(want map[string]any) bool {
	if len(want) == 0 {
		return false
	}
	for _, v := range want {
		switch x := v.(type) {
		case bool, string:
		case map[string]any:
			if !validJSONSubset(x) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func containsJSONSubset(got, want map[string]any) bool {
	for k, v := range want {
		if child, ok := v.(map[string]any); ok {
			nested, ok := got[k].(map[string]any)
			if !ok || !containsJSONSubset(nested, child) {
				return false
			}
		} else if got[k] != v { // expected scalar is always a bool or string
			return false
		}
	}
	return true
}
