package provider

import (
	"encoding/json"
	"testing"
)

func TestSameSetting(t *testing.T) {
	for _, c := range []struct {
		a, b string
		same bool
	}{
		{`5`, `"5"`, true},
		{`true`, `1`, true},
		{`false`, `"0"`, true},
		{`"a"`, `"b"`, false},
		{`["a","b"]`, `["a","b"]`, true},
		{`["a","b"]`, `["b","a"]`, false},
		{`{"x":1}`, `{"x":"1"}`, true},
		{`{"x":1}`, `{"y":1}`, false},
		{`""`, `null`, false},
	} {
		var a, b any
		if json.Unmarshal([]byte(c.a), &a) != nil || json.Unmarshal([]byte(c.b), &b) != nil {
			t.Fatalf("bad test data %s %s", c.a, c.b)
		}
		if got := sameSetting(a, b); got != c.same {
			t.Errorf("sameSetting(%s, %s) = %t", c.a, c.b, got)
		}
	}
}
