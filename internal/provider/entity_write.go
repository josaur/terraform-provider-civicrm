package provider

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// create creates a record and returns its ID.
func (r *entityResource) create(values map[string]any) (int64, error) {
	var before map[int64]map[string]any
	if r.spec.failsAfterSaving != nil {
		var err error
		if before, err = r.matching(values); err != nil {
			return 0, err
		}
	}

	created, err := r.client.Create(r.spec.entity, values)
	if err == nil {
		if id, ok := GetInt64(created, "id"); ok {
			return id, nil
		}
		return 0, fmt.Errorf("the API returned no ID")
	}
	if r.spec.failsAfterSaving == nil {
		return 0, err
	}

	// Look for exactly one new record holding the requested values.
	after, lookupErr := r.matching(values)
	if lookupErr != nil {
		return 0, err
	}
	var found []int64
	for id, record := range after {
		if _, existed := before[id]; !existed && recordHolds(record, values) {
			found = append(found, id)
		}
	}
	if len(found) != 1 {
		return 0, err
	}
	return found[0], nil
}

// update updates the record with the given ID.
func (r *entityResource) update(id int64, values map[string]any) error {
	_, err := r.client.Update(r.spec.entity, id, values)
	if err == nil || r.spec.failsAfterSaving == nil {
		return err
	}
	record, lookupErr := r.fetch(id)
	if lookupErr != nil || record == nil || !recordHolds(record, values) {
		return err
	}
	return nil
}

// matching returns the records that share the identifying fields of values.
func (r *entityResource) matching(values map[string]any) (map[int64]map[string]any, error) {
	var where [][]any
	for _, field := range r.spec.failsAfterSaving {
		where = append(where, []any{field, "=", values[field]})
	}
	records, err := r.client.Get(r.spec.entity, where, nil)
	if err != nil {
		return nil, err
	}
	byID := map[int64]map[string]any{}
	for _, record := range records {
		if id, ok := GetInt64(record, "id"); ok {
			byID[id] = record
		}
	}
	return byID, nil
}

// recordHolds reports whether record has all the given values.
func recordHolds(record, values map[string]any) bool {
	for key, want := range values {
		// Bring both sides to the types produced by decoding JSON.
		encoded, err := json.Marshal(want)
		if err != nil {
			return false
		}
		var normalized any
		if err := json.Unmarshal(encoded, &normalized); err != nil {
			return false
		}
		got := record[key]
		if isEmptyValue(normalized) && isEmptyValue(got) {
			continue
		}
		if !reflect.DeepEqual(normalized, got) {
			return false
		}
	}
	return true
}

// isEmptyValue reports whether v is null, "" or an empty document.
func isEmptyValue(v any) bool {
	return v == "" || isEmptyDocument(v)
}
