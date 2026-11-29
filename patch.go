package main

import (
	"fmt"
	"reflect"
	"strings"
)

// jsonFieldName returns the JSON property name of a struct field.
func jsonFieldName(f reflect.StructField) string {
	tag := strings.Split(f.Tag.Get("json"), ",")[0]
	if tag == "-" {
		return ""
	}
	return tag
}

// fieldByJSONName looks up a struct field by its JSON property name.
func fieldByJSONName(v reflect.Value, name string) reflect.Value {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		if jsonFieldName(t.Field(i)) == name {
			return v.Field(i)
		}
	}
	return reflect.Value{}
}

// patchString returns a pointer to a *string patch field by JSON name.
func patchString(p *Patch, name string) **string {
	v := fieldByJSONName(reflect.ValueOf(p).Elem(), name)
	if !v.IsValid() || v.Kind() != reflect.Ptr || v.Type().Elem().Kind() != reflect.String {
		return nil
	}
	return v.Addr().Interface().(**string)
}

// copyPatchFields copies every provided fileEdit property into the matching
// Patch property. Matching is by JSON name and exact Go type.
func copyPatchFields(src fileEdit, dst *Patch) error {
	from := reflect.ValueOf(src)
	to := reflect.ValueOf(dst).Elem()
	st := from.Type()
	for i := 0; i < st.NumField(); i++ {
		name := jsonFieldName(st.Field(i))
		if name == "" || name == "path" {
			continue
		}
		target := fieldByJSONName(to, name)
		if !target.IsValid() {
			return fmt.Errorf("internal: Patch has no field %q", name)
		}
		value := from.Field(i)
		if target.Type() != value.Type() {
			return fmt.Errorf("internal: field %q has type %s in input and %s in Patch",
				name, value.Type(), target.Type())
		}
		target.Set(value)
	}
	return nil
}
