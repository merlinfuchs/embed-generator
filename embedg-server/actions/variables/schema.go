package variables

import (
	"reflect"
	"slices"
)

// Variable is a variable or a field of one, for the editor's picker.
type Variable struct {
	Name string `json:"name"`
	Desc string `json:"description,omitempty"`
	// Type is text, number, boolean, object or list. A list has the fields of its items.
	Type   string     `json:"type"`
	Fields []Variable `json:"fields,omitempty"`
}

// VariablesFor returns the variables a text in the scope can use, with their fields.
func VariablesFor(scope Scope) []Variable {
	res := []Variable{}
	for _, v := range topLevel {
		if !slices.Contains(v.scopes, scope) {
			continue
		}
		info := describe(reflect.TypeOf(v.value))
		info.Name = v.name
		info.Desc = v.desc[scope]
		res = append(res, info)
	}
	return res
}

func describe(t reflect.Type) Variable {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	switch t.Kind() {
	case reflect.String:
		return Variable{Type: "text"}
	case reflect.Bool:
		return Variable{Type: "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return Variable{Type: "number"}
	case reflect.Slice, reflect.Array:
		item := describe(t.Elem())
		return Variable{Type: "list", Fields: item.Fields}
	case reflect.Struct:
		return Variable{Type: "object", Fields: fields(t)}
	}
	return Variable{Type: "object"}
}

// fields are the fields of an env: its own, then those it computes when read, then those of
// embedded structs like the created fields.
func fields(t reflect.Type) []Variable {
	var own, embedded []Variable
	for i := range t.NumField() {
		f := t.Field(i)
		if f.Anonymous {
			embedded = append(embedded, fields(f.Type)...)
			continue
		}
		name := f.Tag.Get("expr")
		if name == "" {
			continue
		}
		info := describe(f.Type)
		info.Name = name
		info.Desc = f.Tag.Get("desc")
		own = append(own, info)
	}

	if t.Implements(lazyFielderType) {
		lazy := reflect.Zero(t).Interface().(lazyFielder).lazyFields()
		own = append(own, fields(reflect.TypeOf(lazy))...)
	}
	return append(own, embedded...)
}
