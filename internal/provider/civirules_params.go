package provider

import (
	"fmt"
	"net/http"
	"reflect"
)

// CiviRules reads action_params, condition_params and trigger_params with PHP's
// unserialize(). Who produces that encoding depends on the CiviRules version:
// newer releases (observed: 3.46) declare action_params and condition_params as
// serialized fields, so APIv4 expects the decoded structure and encodes it
// itself. Older releases (observed: 3.32), and trigger_params on every version
// checked, store the string exactly as sent.

// fieldIsSerialized reports whether CiviCRM serializes the given field itself.
// The answer is cached for the lifetime of the client.
func (c *Client) fieldIsSerialized(entity, field string) (bool, error) {
	key := entity + "." + field
	if cached, ok := c.serializedFields.Load(key); ok {
		return cached.(bool), nil
	}

	resp, err := c.doRequest(http.MethodPost, c.buildEndpoint(entity, "getFields"), map[string]any{
		"where": [][]any{{"name", "=", field}},
	})
	if err != nil {
		return false, fmt.Errorf("could not read field metadata for %s: %w", key, err)
	}
	if len(resp.Values) == 0 {
		return false, fmt.Errorf("CiviCRM does not report a field %s", key)
	}

	serialize, ok := GetInt64(resp.Values[0], "serialize")
	serialized := ok && serialize != 0
	c.serializedFields.Store(key, serialized)
	return serialized, nil
}

// civiRulesParamsValue converts a JSON attribute into the value to send for a
// CiviRules params field, so that it ends up PHP-serialized exactly once.
func (c *Client) civiRulesParamsValue(entity, field, rawJSON string) (any, error) {
	decoded, err := decodeJSONAttribute(rawJSON)
	if err != nil {
		return nil, fmt.Errorf("%s must be valid JSON (e.g. produced by jsonencode(...)): %w", field, err)
	}
	serialized, err := c.fieldIsSerialized(entity, field)
	if err != nil {
		return nil, err
	}
	if serialized {
		return decoded, nil
	}
	return phpSerialize(decoded), nil
}

// civiRulesParamsJSON converts a params value returned by APIv4 into the JSON
// stored in state. The value is either already decoded by CiviCRM or a PHP
// serialize() string. ok is false when there are no params.
//
// A record that was encoded twice comes back as a list holding one string. It
// is passed through unchanged, so it differs from the config and the next
// apply rewrites it.
func civiRulesParamsJSON(raw any) (encoded string, ok bool, err error) {
	value := raw
	switch v := raw.(type) {
	case nil:
		return "", false, nil
	case string:
		if v == "" || v == "null" {
			return "", false, nil
		}
		value, err = phpUnserialize(v)
		if err != nil {
			return "", false, fmt.Errorf("CiviRules returned a value that is not valid PHP serialize() data: %w", err)
		}
	}
	encoded, err = encodeJSONAttribute(value)
	if err != nil {
		return "", false, err
	}
	return encoded, true, nil
}

func isPHPSerialized(s string) bool {
	_, err := phpUnserialize(s)
	return err == nil
}

// triggerParamsValue converts the trigger_params attribute into the string to
// store. JSON is serialized by the provider. A PHP-serialized string, which was
// the only working format in earlier provider versions, is passed through.
func triggerParamsValue(raw string) (string, error) {
	if isPHPSerialized(raw) {
		return raw, nil
	}
	decoded, err := decodeJSONAttribute(raw)
	if err != nil {
		return "", fmt.Errorf("trigger_params must be JSON (e.g. produced by jsonencode(...)) or a PHP serialize() string: %w", err)
	}
	return phpSerialize(decoded), nil
}

// triggerParamsState converts the stored trigger_params into the state value,
// keeping the format and spelling of prior (the planned or previous value) when
// it means the same thing.
func triggerParamsState(stored, prior string) (string, error) {
	if isPHPSerialized(prior) {
		return stored, nil
	}

	storedValue, err := phpUnserialize(stored)
	if err != nil {
		// Not PHP data, e.g. raw JSON written by an earlier provider version,
		// which CiviRules cannot read. Quote it so it differs from the config
		// and the next apply rewrites it.
		return encodeJSONAttribute(stored)
	}

	if prior != "" {
		if decoded, err := decodeJSONAttribute(prior); err == nil {
			// Compare after the same PHP round trip, which folds differences
			// PHP cannot represent (an empty object and an empty list).
			if normalized, err := phpUnserialize(phpSerialize(decoded)); err == nil && reflect.DeepEqual(normalized, storedValue) {
				return prior, nil
			}
		}
	}
	return encodeJSONAttribute(storedValue)
}
