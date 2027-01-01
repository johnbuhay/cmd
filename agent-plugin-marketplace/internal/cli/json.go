package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"reflect"
	"slices"
)

// keyOrder remembers the key order of each decoded object, by map identity.
type keyOrder map[uintptr][]string

func id(m object) uintptr { return reflect.ValueOf(m).Pointer() }

func read(r *os.Root, path string) (object, error) {
	m, _, err := readOrdered(r, path)
	return m, err
}

// readOrdered reads one JSON object, rejecting duplicate keys.
func readOrdered(r *os.Root, path string) (object, keyOrder, error) {
	data, err := r.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	order := keyOrder{}
	v, err := decode(dec, order)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	m, ok := v.(object)
	if _, err := dec.Token(); !ok || !errors.Is(err, io.EOF) {
		return nil, nil, fmt.Errorf("%s: expected one JSON object", path)
	}
	return m, order, nil
}

func decode(dec *json.Decoder, order keyOrder) (any, error) {
	token, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch token {
	case json.Delim('{'):
		m, keys := object{}, []string{}
		for dec.More() {
			k, err := dec.Token()
			if err != nil {
				return nil, err
			}
			key, _ := k.(string)
			if _, ok := m[key]; ok {
				return nil, fmt.Errorf("duplicate key %q", key)
			}
			if m[key], err = decode(dec, order); err != nil {
				return nil, err
			}
			keys = append(keys, key)
		}
		order[id(m)] = keys
		_, err = dec.Token()
		return m, err
	case json.Delim('['):
		list := []any{}
		for dec.More() {
			v, err := decode(dec, order)
			if err != nil {
				return nil, err
			}
			list = append(list, v)
		}
		_, err = dec.Token()
		return list, err
	}
	return token, nil
}

// encode writes v compactly, keeping known key order. New keys follow, sorted.
func encode(b *bytes.Buffer, v any, order keyOrder) error {
	switch v := v.(type) {
	case object:
		keys := slices.Clone(order[id(v)])
		keys = slices.DeleteFunc(keys, func(k string) bool { _, ok := v[k]; return !ok })
		for _, k := range slices.Sorted(maps.Keys(v)) {
			if !slices.Contains(keys, k) {
				keys = append(keys, k)
			}
		}
		b.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := encode(b, k, order); err != nil {
				return err
			}
			b.WriteByte(':')
			if err := encode(b, v[k], order); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	case []any:
		b.WriteByte('[')
		for i, item := range v {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := encode(b, item, order); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	default:
		enc := json.NewEncoder(b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(v); err != nil {
			return err
		}
		b.Truncate(b.Len() - 1) // Encode appends a newline.
	}
	return nil
}
