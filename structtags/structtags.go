//go:build !solution

package structtags

import (
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync"
)

type fieldInfo struct {
	index []int
}

type typeInfo struct {
	fields map[string]fieldInfo
}

var typeCache sync.Map

func Unpack(req *http.Request, ptr interface{}) error {
	if err := req.ParseForm(); err != nil {
		return err
	}

	v := reflect.ValueOf(ptr)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return fmt.Errorf("structtags: expected pointer to struct")
	}

	strct := v.Elem()
	t := strct.Type()
	if t.Kind() != reflect.Struct {
		return fmt.Errorf("structtags: expected pointer to struct")
	}

	info := cachedTypeInfo(t)

	for name, values := range req.Form {
		finfo, ok := info.fields[name]
		if !ok {
			continue
		}

		fv := strct.FieldByIndex(finfo.index)
		for _, s := range values {
			if err := populate(fv, s); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
	}

	return nil
}

func cachedTypeInfo(t reflect.Type) *typeInfo {
	if v, ok := typeCache.Load(t); ok {
		return v.(*typeInfo)
	}

	fields := make(map[string]fieldInfo, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}

		tag := f.Tag.Get("http")
		if tag == "" {
			tag = strings.ToLower(f.Name)
		}
		if tag == "-" {
			continue
		}

		fields[tag] = fieldInfo{index: f.Index}
	}

	ti := &typeInfo{fields: fields}
	if actual, loaded := typeCache.LoadOrStore(t, ti); loaded {
		return actual.(*typeInfo)
	}

	return ti
}

func populate(v reflect.Value, s string) error {
	switch v.Kind() {
	case reflect.String:
		v.SetString(s)
		return nil

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		bits := v.Type().Bits()
		i, err := strconv.ParseInt(s, 10, bits)
		if err != nil {
			return err
		}
		v.SetInt(i)
		return nil

	case reflect.Bool:
		b, err := strconv.ParseBool(s)
		if err != nil {
			return err
		}
		v.SetBool(b)
		return nil

	case reflect.Slice:
		elem := reflect.New(v.Type().Elem()).Elem()
		if err := populate(elem, s); err != nil {
			return err
		}
		v.Set(reflect.Append(v, elem))
		return nil

	default:
		return fmt.Errorf("unsupported kind %s", v.Kind())
	}
}
