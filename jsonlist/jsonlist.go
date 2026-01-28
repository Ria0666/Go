//go:build !solution

package jsonlist

import (
	"encoding/json"
	"io"
	"reflect"
)

func Marshal(w io.Writer, slice interface{}) error {
	t := reflect.TypeOf(slice)
	if t == nil || t.Kind() != reflect.Slice {
		return &json.UnsupportedTypeError{Type: t}
	}

	enc := json.NewEncoder(w)
	v := reflect.ValueOf(slice)
	n := v.Len()

	for i := 0; i < n; i++ {
		if err := enc.Encode(v.Index(i).Interface()); err != nil {
			return err
		}
	}

	return nil
}

func Unmarshal(r io.Reader, slice interface{}) error {
	t := reflect.TypeOf(slice)
	if t == nil || t.Kind() != reflect.Ptr {
		return &json.UnsupportedTypeError{Type: t}
	}

	sliceType := t.Elem()
	if sliceType.Kind() != reflect.Slice {
		return &json.UnsupportedTypeError{Type: t}
	}

	dec := json.NewDecoder(r)
	value := reflect.ValueOf(slice).Elem()
	elemType := sliceType.Elem()

	for {
		elemPtr := reflect.New(elemType)
		if err := dec.Decode(elemPtr.Interface()); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		value.Set(reflect.Append(value, elemPtr.Elem()))
	}

	return nil
}
