package okxdex

import (
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"
)

func encodeQuery(query any) (string, error) {
	values, err := queryValues(query)
	if err != nil {
		return "", err
	}
	return values.Encode(), nil
}

func queryValues(query any) (url.Values, error) {
	values := url.Values{}
	if query == nil {
		return values, nil
	}

	switch v := query.(type) {
	case url.Values:
		for key, vals := range v {
			for _, val := range vals {
				values.Add(key, val)
			}
		}
		return values, nil
	case map[string]string:
		for key, val := range v {
			values.Set(key, val)
		}
		return values, nil
	case map[string]any:
		for key, val := range v {
			if err := addQueryValue(values, key, reflect.ValueOf(val), false); err != nil {
				return nil, err
			}
		}
		return values, nil
	}

	rv := reflect.ValueOf(query)
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return values, nil
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil, fmt.Errorf("okxdex: query must be a struct, url.Values, or map, got %T", query)
	}

	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		if field.PkgPath != "" {
			continue
		}

		name, omitEmpty, ok := queryFieldName(field)
		if !ok {
			continue
		}
		if err := addQueryValue(values, name, rv.Field(i), omitEmpty); err != nil {
			return nil, fmt.Errorf("%s: %w", field.Name, err)
		}
	}
	return values, nil
}

func queryFieldName(field reflect.StructField) (name string, omitEmpty bool, ok bool) {
	tag := field.Tag.Get("url")
	if tag == "-" {
		return "", false, false
	}
	if tag == "" {
		tag = field.Tag.Get("json")
	}
	if tag == "-" {
		return "", false, false
	}

	parts := strings.Split(tag, ",")
	if parts[0] != "" {
		name = parts[0]
	} else {
		name = lowerFirst(field.Name)
	}
	for _, part := range parts[1:] {
		if part == "omitempty" {
			omitEmpty = true
			break
		}
	}
	return name, omitEmpty, name != ""
}

func addQueryValue(values url.Values, key string, value reflect.Value, omitEmpty bool) error {
	if !value.IsValid() {
		return nil
	}
	wasPointer := false
	for value.Kind() == reflect.Interface || value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil
		}
		wasPointer = true
		value = value.Elem()
	}
	if omitEmpty && !wasPointer && value.IsZero() {
		return nil
	}

	switch value.Kind() {
	case reflect.String:
		values.Set(key, value.String())
	case reflect.Bool:
		values.Set(key, strconv.FormatBool(value.Bool()))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		values.Set(key, strconv.FormatInt(value.Int(), 10))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		values.Set(key, strconv.FormatUint(value.Uint(), 10))
	case reflect.Float32:
		values.Set(key, strconv.FormatFloat(value.Float(), 'f', -1, 32))
	case reflect.Float64:
		values.Set(key, strconv.FormatFloat(value.Float(), 'f', -1, 64))
	case reflect.Slice, reflect.Array:
		parts := make([]string, 0, value.Len())
		for i := 0; i < value.Len(); i++ {
			item := value.Index(i)
			for item.Kind() == reflect.Interface || item.Kind() == reflect.Pointer {
				if item.IsNil() {
					item = reflect.Value{}
					break
				}
				item = item.Elem()
			}
			if !item.IsValid() {
				continue
			}
			parts = append(parts, fmt.Sprint(item.Interface()))
		}
		if len(parts) > 0 || !omitEmpty {
			values.Set(key, strings.Join(parts, ","))
		}
	default:
		if value.CanInterface() {
			values.Set(key, fmt.Sprint(value.Interface()))
			return nil
		}
		return fmt.Errorf("unsupported query value kind %s", value.Kind())
	}
	return nil
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// Bool returns a pointer to b for optional boolean query parameters.
func Bool(b bool) *bool {
	return &b
}
