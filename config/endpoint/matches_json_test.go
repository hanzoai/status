package endpoint

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const jsonCheck Condition = `matchesJSON([BODY], {"ready":true,"disabled":false,"driver":"native-bmq","stats":{"running":true}})`
const goodBody = `{"ready":true,"disabled":false,"driver":"native-bmq","stats":{"running":true,"more":1},"extra":[1,"two"]}`

func TestMatchesJSON(t *testing.T) {
	if err := jsonCheck.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, body string
		want       bool
	}{
		{"exact subset", goodBody, true},
		{"missing", "", false},
		{"masked", "<html>ready</html>", false},
		{"wrong root", "true", false},
		{"null", "null", false},
		{"array", "[" + goodBody + "]", false},
		{"wrong case", strings.Replace(goodBody, "ready", "Ready", 1), false},
		{"quoted true", strings.Replace(goodBody, "true", `"true"`, 1), false},
		{"quoted false", strings.Replace(goodBody, "false", `"false"`, 1), false},
		{"number", strings.Replace(goodBody, "true", "1", 1), false},
		{"missing false", strings.Replace(goodBody, `"disabled":false,`, "", 1), false},
		{"null false", strings.Replace(goodBody, "false", "null", 1), false},
		{"pattern", strings.Replace(goodBody, "native-bmq", "pat(*)", 1), false},
		{"alternative", strings.Replace(goodBody, "native-bmq", "any(native-bmq)", 1), false},
		{"object", strings.Replace(goodBody, "true", "{}", 1), false},
		{"missing nested", strings.Replace(goodBody, "running", "idle", 1), false},
		{"scalar parent", strings.Replace(goodBody, `{"running":true,"more":1}`, "true", 1), false},
		{"duplicate", strings.Replace(goodBody, `"ready"`, `"ready":false,"ready"`, 1), false},
		{"escaped duplicate", strings.Replace(goodBody, `"running"`, `"runn\u0069ng":false,"running"`, 1), false},
		{"duplicate ignored field", strings.Replace(goodBody, `"more":1`, `"more":1,"more":2`, 1), false},
		{"two documents", goodBody + goodBody, false},
		{"malformed", goodBody[:len(goodBody)-1], false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &Result{Body: []byte(tc.body)}
			if got := jsonCheck.evaluate(r, false, true, nil); got != tc.want || len(r.Errors) > 0 || len(r.ConditionResults) != 1 || r.ConditionResults[0].Condition != string(jsonCheck) {
				t.Fatalf("matched=%t errors=%v", got, r.Errors)
			}
		})
	}
}
func TestMatchesJSONInvalidConfig(t *testing.T) {
	for _, spec := range []string{`{}`, `null`, `{"a":null}`, `{"a":1}`, `{"a":[]}`, `{"a":{}}`, `{"a":true,"a":false}`, `{"a":false}{}`, `{"a":}`} {
		if Condition("matchesJSON([BODY], "+spec+")").Validate() == nil {
			t.Fatalf("accepted %s", spec)
		}
	}
}
func TestMatchesJSONEndpoint(t *testing.T) {
	for _, tc := range []struct {
		code int
		body string
		want bool
	}{
		{200, goodBody, true}, {503, goodBody, false}, {200, "", false}, {200, "OK", false}, {200, `{"ready":true}`, false},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.code); fmt.Fprint(w, tc.body) }))
		e := Endpoint{Name: "bridge", URL: s.URL, Conditions: []Condition{"[STATUS] == 200", jsonCheck}}
		if err := e.ValidateAndSetDefaults(); err != nil {
			t.Fatal(err)
		}
		result := e.EvaluateHealth()
		s.Close()
		if result.Success != tc.want {
			t.Fatalf("status=%d body=%s success=%v errors=%v", tc.code, tc.body, result.Success, result.Errors)
		}
	}
}

// A connection may end early on a valid-looking JSON boundary. A read error
// must still hold the probe even if the stored bytes alone would match.
func TestMatchesJSONTruncatedHTTP(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(goodBody)+10))
		fmt.Fprint(w, goodBody)
	}))
	defer s.Close()
	e := Endpoint{Name: "bridge", URL: s.URL, Conditions: []Condition{"[STATUS] == 200", jsonCheck}}
	if err := e.ValidateAndSetDefaults(); err != nil {
		t.Fatal(err)
	}
	result := e.EvaluateHealth()
	if result.Success || len(result.Errors) == 0 {
		t.Fatal("incomplete HTTP document passed")
	}
}
