package provider

import "testing"

func TestStripEntityDefaults(t *testing.T) {
	const fromServer = `{"columns":[{"index":true,"key":"id","type":"field"}],"data_mode":"table","primaryKey":["id"]}`

	for name, tc := range map[string]struct{ prior, want string }{
		"not configured": {
			prior: `{"columns":[{"key":"id","type":"field"}]}`,
			want:  `{"columns":[{"key":"id","type":"field"}]}`,
		},
		"import": {
			prior: "",
			want:  `{"columns":[{"key":"id","type":"field"}]}`,
		},
		"configured keys are kept": {
			prior: `{"columns":[{"index":false,"key":"id","type":"field"}],"data_mode":"view"}`,
			want:  `{"columns":[{"index":true,"key":"id","type":"field"}],"data_mode":"table"}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			decoded, err := decodeJSONAttribute(fromServer)
			if err != nil {
				t.Fatal(err)
			}
			got, err := encodeJSONAttribute(stripEntityDefaults(decoded, tc.prior))
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got  %s\nwant %s", got, tc.want)
			}
		})
	}
}
