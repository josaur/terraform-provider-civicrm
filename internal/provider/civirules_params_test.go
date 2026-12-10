package provider

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestCiviRulesParamsValue(t *testing.T) {
	for name, tc := range map[string]struct {
		metadata string
		want     any
	}{
		"CiviCRM serializes":  {`{"values":[{"name":"action_params","serialize":4}]}`, map[string]any{"a": float64(1)}},
		"provider serializes": {`{"values":[{"name":"action_params","serialize":null}]}`, `a:1:{s:1:"a";i:1;}`},
		"no serialize key":    {`{"values":[{"name":"action_params"}]}`, `a:1:{s:1:"a";i:1;}`},
	} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls++
				_, _ = w.Write([]byte(tc.metadata))
			}))
			defer server.Close()
			client, err := NewClient(server.URL, "key", false)
			if err != nil {
				t.Fatal(err)
			}
			for range 2 {
				got, err := client.civiRulesParamsValue("CiviRulesRuleAction", "action_params", `{"a":1}`)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("got %#v, want %#v", got, tc.want)
				}
			}
			if calls != 1 {
				t.Fatalf("field metadata requested %d times, want 1", calls)
			}
		})
	}
}

func TestCiviRulesParamsJSON(t *testing.T) {
	for name, tc := range map[string]struct {
		raw  any
		want string
		ok   bool
	}{
		"decoded object":  {map[string]any{"a": float64(1)}, `{"a":1}`, true},
		"PHP string":      {`a:1:{s:1:"a";i:1;}`, `{"a":1}`, true},
		"double encoded":  {[]any{`a:0:{}`}, `["a:0:{}"]`, true},
		"null":            {nil, "", false},
		"empty string":    {"", "", false},
		"string \"null\"": {"null", "", false},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok, err := civiRulesParamsJSON(tc.raw)
			if err != nil || ok != tc.ok || got != tc.want {
				t.Fatalf("got (%q, %v, %v), want (%q, %v, nil)", got, ok, err, tc.want, tc.ok)
			}
		})
	}
}

func TestTriggerParams(t *testing.T) {
	const php = `a:1:{s:8:"group_id";i:4;}`

	for input, want := range map[string]string{php: php, `{"group_id":4}`: php} {
		if got, err := triggerParamsValue(input); err != nil || got != want {
			t.Errorf("triggerParamsValue(%q) = (%q, %v), want %q", input, got, err, want)
		}
	}
	if _, err := triggerParamsValue("group_id=4"); err == nil {
		t.Error("triggerParamsValue accepted a value that is neither JSON nor PHP data")
	}

	for name, tc := range map[string]struct{ stored, prior, want string }{
		"JSON spelling is kept": {php, `{ "group_id": 4 }`, `{ "group_id": 4 }`},
		"PHP format is kept":    {php, php, php},
		"import yields JSON":    {php, "", `{"group_id":4}`},
		"drift is visible":      {php, `{"group_id":5}`, `{"group_id":4}`},
		"empty object":          {`a:0:{}`, `{}`, `{}`},
		"unreadable raw JSON":   {`{"group_id":4}`, `{"group_id":4}`, `"{\"group_id\":4}"`},
	} {
		if got, err := triggerParamsState(tc.stored, tc.prior); err != nil || got != tc.want {
			t.Errorf("%s: got (%q, %v), want %q", name, got, err, tc.want)
		}
	}
}
