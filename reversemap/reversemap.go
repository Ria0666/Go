//go:build !solution

package reversemap

import "reflect"

func ReverseMap(m interface{}) interface{} {
	v := reflect.ValueOf(m)
	if v.Kind() != reflect.Map {
		panic("ReverseMap: value is not a map")
	}

	t := v.Type()
	keyType := t.Key()
	valType := t.Elem()

	outType := reflect.MapOf(valType, keyType)
	out := reflect.MakeMapWithSize(outType, v.Len())

	iter := v.MapRange()
	for iter.Next() {
		out.SetMapIndex(iter.Value(), iter.Key())
	}

	return out.Interface()
}
