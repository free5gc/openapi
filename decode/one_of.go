package decode

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"

	"github.com/pkg/errors"
)

// BranchSelector can be implemented, in a hand-written file, by a oneOf type whose alternatives
// the Go types cannot tell apart, for example two arrays of {op, path, value} objects that only
// differ in the pattern of "path". OneOfBranch returns the index of the struct field to decode data
// into, or false when it cannot decide; OneOf then selects the field from the types.
type BranchSelector interface {
	OneOfBranch(data []byte) (field int, ok bool)
}

// OneOf decodes data into one field of the struct v points to, each field being one alternative
// of a oneOf.
//
// The fields are first tried in order with unknown members rejected: the first alternative that
// matches exactly wins, as before. When none does, unknown members are accepted, because "Unknown
// attributes and values shall be ignored by the receiving entity" (3GPP TS 29.500 clause 6.6.2):
// among the fields that decode without a type error and know at least one member of the data,
// OneOf picks the one that leaves the fewest members unknown. When several fields fit equally
// well, the data is ambiguous and OneOf returns an error, as before, rather than guess.
func OneOf(data []byte, v any) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() || rv.Elem().Kind() != reflect.Struct {
		return errors.New("v must be a pointer to a struct")
	}

	rv = rv.Elem()

	if s, ok := v.(BranchSelector); ok {
		if i, ok := s.OneOfBranch(data); ok && i >= 0 && i < rv.NumField() {
			return decodeField(rv.Field(i), data, false)
		}
	}

	// Exact match: for each field in order, try to unmarshal the data into it.
	for i := range rv.NumField() {
		if decodeField(rv.Field(i), data, true) == nil {
			return nil
		}
	}

	// Tolerant match: the field that leaves the fewest members unknown.
	var generic any
	if err := json.Unmarshal(data, &generic); err != nil {
		return errors.New("unmarshal error for oneof field")
	}
	best, bestUnknown, tie := -1, 0, false
	for i := range rv.NumField() {
		t := rv.Field(i).Type()
		if json.Unmarshal(data, reflect.New(t).Interface()) != nil {
			continue // type error
		}
		known, unknown := members(generic, t)
		if unknown > 0 && known == 0 {
			continue // the data is not this alternative at all
		}
		switch {
		case best < 0 || unknown < bestUnknown:
			best, bestUnknown, tie = i, unknown, false
		case unknown == bestUnknown:
			tie = true
		}
	}
	if best < 0 {
		return errors.New("unmarshal error for oneof field")
	}
	if tie {
		return errors.New("unmarshal error for oneof field: ambiguous data")
	}
	return decodeField(rv.Field(best), data, false)
}

// decodeField unmarshals data into a new value of the field type and stores it in the field.
func decodeField(field reflect.Value, data []byte, strict bool) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	if strict {
		dec.DisallowUnknownFields()
	}

	// New value of the field
	fv := reflect.New(field.Type())
	if err := dec.Decode(fv.Interface()); err != nil {
		return err
	}
	field.Set(fv.Elem())
	return nil
}

var unmarshalerType = reflect.TypeFor[json.Unmarshaler]()

// members counts, at any depth, the object members of data that match a field of type t (known)
// and the ones that encoding/json would ignore when unmarshaling data into t (unknown). The value of
// a type with its own UnmarshalJSON, or of an interface type, is not looked into.
func members(data any, t reflect.Type) (known, unknown int) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if reflect.PointerTo(t).Implements(unmarshalerType) {
		return 0, 0
	}
	add := func(k, u int) { known, unknown = known+k, unknown+u }
	switch d := data.(type) {
	case map[string]any:
		switch t.Kind() {
		case reflect.Struct:
			for name, value := range d {
				f, ok := fieldByJSONName(t, name)
				if !ok {
					unknown++
					continue
				}
				known++
				add(members(value, f.Type))
			}
		case reflect.Map:
			for _, value := range d {
				add(members(value, t.Elem()))
			}
		}
	case []any:
		if t.Kind() == reflect.Slice || t.Kind() == reflect.Array {
			for _, value := range d {
				add(members(value, t.Elem()))
			}
		}
	}
	return known, unknown
}

// fieldByJSONName returns the field of struct type t that encoding/json fills with the object
// member name: an exact match of the JSON name first, else a case-insensitive one. Fields of
// embedded structs without a JSON name are promoted, as in encoding/json.
func fieldByJSONName(t reflect.Type, name string) (reflect.StructField, bool) {
	var folded *reflect.StructField
	for i := range t.NumField() {
		f := t.Field(i)
		tagName, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if tagName == "-" {
			continue
		}
		if f.Anonymous && tagName == "" {
			et := f.Type
			for et.Kind() == reflect.Pointer {
				et = et.Elem()
			}
			if et.Kind() == reflect.Struct {
				if ef, ok := fieldByJSONName(et, name); ok {
					return ef, true
				}
				continue
			}
		}
		if !f.IsExported() {
			continue
		}
		jsonName := f.Name
		if tagName != "" {
			jsonName = tagName
		}
		if jsonName == name {
			return f, true
		}
		if folded == nil && strings.EqualFold(jsonName, name) {
			folded = &f
		}
	}
	if folded != nil {
		return *folded, true
	}
	return reflect.StructField{}, false
}
