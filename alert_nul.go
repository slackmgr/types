package types

import (
	"reflect"
	"strings"
)

// RemoveNULCharacters removes NUL characters (U+0000) from every string in the alert, including nested structs,
// slices, map keys and the values of free-form maps such as [Alert.Metadata] and [Webhook.Payload].
//
// NUL characters have no meaning in Slack, and some databases cannot store them (PostgreSQL rejects them in both
// text and JSONB), so an alert containing one could never be saved. [Alert.Clean] calls this method.
func (a *Alert) RemoveNULCharacters() {
	if a == nil {
		return
	}

	removeNULs(reflect.ValueOf(a).Elem())
}

// removeNULs removes NUL characters from all strings reachable from v. v must be settable.
func removeNULs(v reflect.Value) {
	switch v.Kind() { //nolint:exhaustive // Other kinds cannot contain strings
	case reflect.String:
		if s := v.String(); strings.IndexByte(s, 0) >= 0 {
			v.SetString(strings.ReplaceAll(s, "\x00", ""))
		}
	case reflect.Pointer:
		if !v.IsNil() {
			removeNULs(v.Elem())
		}
	case reflect.Struct:
		for _, f := range v.Fields() {
			if f.CanSet() {
				removeNULs(f)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			removeNULs(v.Index(i))
		}
	case reflect.Interface:
		if v.IsNil() {
			return
		}

		// The dynamic value of an interface is not settable, so clean a copy and store it back.
		elem := reflect.New(v.Elem().Type()).Elem()
		elem.Set(v.Elem())
		removeNULs(elem)
		v.Set(elem)
	case reflect.Map:
		removeNULsFromMap(v)
	}
}

// removeNULsFromMap removes NUL characters from the keys and values of the map v. Map values are not settable, so
// each value is cleaned as a copy and stored back.
func removeNULsFromMap(v reflect.Value) {
	if v.IsNil() {
		return
	}

	for _, key := range v.MapKeys() {
		val := reflect.New(v.Type().Elem()).Elem()
		val.Set(v.MapIndex(key))
		removeNULs(val)

		newKey := reflect.New(v.Type().Key()).Elem()
		newKey.Set(key)
		removeNULs(newKey)

		if !newKey.Equal(key) {
			v.SetMapIndex(key, reflect.Value{})
		}

		v.SetMapIndex(newKey, val)
	}
}
