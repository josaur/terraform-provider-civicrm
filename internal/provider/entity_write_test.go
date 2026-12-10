package provider

import "testing"

func TestRecordHolds(t *testing.T) {
	record := map[string]any{
		"id":            float64(4),
		"title":         "Email",
		"is_required":   true,
		"default_value": nil,
		"configuration": map[string]any{"value": "x"},
		"mapping":       []any{},
	}
	cases := []struct {
		name   string
		values map[string]any
		want   bool
	}{
		{"same values", map[string]any{"title": "Email", "is_required": true, "id": int64(4)}, true},
		{"cleared field", map[string]any{"default_value": nil}, true},
		{"empty object returned as list", map[string]any{"mapping": map[string]any{}}, true},
		{"nested value", map[string]any{"configuration": map[string]any{"value": "x"}}, true},
		{"other string", map[string]any{"title": "Name"}, false},
		{"other bool", map[string]any{"is_required": false}, false},
		{"other nested value", map[string]any{"configuration": map[string]any{"value": "y"}}, false},
		{"value not cleared", map[string]any{"title": nil}, false},
		{"value not stored", map[string]any{"default_value": "a"}, false},
	}
	for _, c := range cases {
		if got := recordHolds(record, c.values); got != c.want {
			t.Errorf("%s: recordHolds = %t, want %t", c.name, got, c.want)
		}
	}
}
