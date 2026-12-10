package provider

import "github.com/hashicorp/terraform-plugin-framework/types"

// optionalString returns the string field, or null if it is unset or empty.
func optionalString(m map[string]any, key string) types.String {
	if s, ok := GetString(m, key); ok && s != "" {
		return types.StringValue(s)
	}
	return types.StringNull()
}
