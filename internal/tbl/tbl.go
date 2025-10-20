package tbl

import (
	"reflect"
	"strings"

	lua "github.com/Shopify/go-lua"
	"github.com/lcrownover/goluaplay/internal/caravel"
)

// GenerateResult builds and pushes:
// { changed=bool, failed=bool, error=string, parameters=<any>, module=<any> }
func GenerateResult(L *lua.State, result caravel.CaravelResult) int {
	L.NewTable()

	L.PushBoolean(result.Changed)
	L.SetField(-2, "changed")

	L.PushBoolean(result.Failed)
	L.SetField(-2, "failed")

	if result.Error != nil {
		L.PushString(result.Error.Error())
	} else {
		L.PushNil()
	}
	L.SetField(-2, "error")

	if !pushAny(L, resultValue(result.Parameters)) {
		L.NewTable()
	}
	L.SetField(-2, "parameters")

	if !pushAny(L, resultValue(result.Module)) {
		L.NewTable()
	}
	L.SetField(-2, "module")

	return 1
}

// If the value implements a Result() map[string]any, unwrap it.
// Otherwise return the value as-is.
func resultValue(v any) any {
	if v == nil {
		return v
	}
	// Try CaravelModuleResult (your interface)
	type hasResult interface{ Result() map[string]any }
	if r, ok := v.(hasResult); ok {
		return r.Result()
	}
	return v
}

// pushAny tries to push v to Lua; returns true if pushed something meaningful.
// Tables are pushed for struct/map/slice/array; primitives as primitives.
func pushAny(L *lua.State, v any) bool {
	if v == nil {
		L.NewTable()
		return true
	}
	rv := reflect.ValueOf(v)
	return pushReflect(L, rv)
}

func pushReflect(L *lua.State, rv reflect.Value) bool {
	if !rv.IsValid() {
		L.NewTable()
		return true
	}
	// Unwrap pointers/interfaces
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			L.NewTable()
			return true
		}
		rv = rv.Elem()
	}

	switch rv.Kind() {
	case reflect.Bool:
		L.PushBoolean(rv.Bool())
		return true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		L.PushInteger(int(rv.Int()))
		return true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		L.PushInteger(int(rv.Uint()))
		return true
	case reflect.Float32, reflect.Float64:
		L.PushNumber(rv.Float())
		return true
	case reflect.String:
		L.PushString(rv.String())
		return true

	case reflect.Slice, reflect.Array:
		L.NewTable()
		// Lua is 1-based
		n := rv.Len()
		for i := 0; i < n; i++ {
			// key
			L.PushInteger(int(i + 1))
			// value
			if !pushReflect(L, rv.Index(i)) {
				L.PushNil()
			}
			L.SetTable(-3)
		}
		return true

	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			// Only support map[string]any for simple SetField path
			L.NewTable()
			return true
		}
		L.NewTable()
		iter := rv.MapRange()
		for iter.Next() {
			k := iter.Key().String()
			if !pushReflect(L, iter.Value()) {
				L.PushNil()
			}
			L.SetField(-2, k)
		}
		return true

	case reflect.Struct:
		L.NewTable()
		rt := rv.Type()
		for i := range rt.NumField() {
			sf := rt.Field(i)
			// Only exported fields
			if sf.PkgPath != "" {
				continue
			}
			name := fieldName(sf)
			if name == "-" || name == "" {
				continue
			}
			if !pushReflect(L, rv.Field(i)) {
				L.PushNil()
			}
			L.SetField(-2, name)
		}
		return true
	default:
		// Fallback: represent unsupported as empty table
		L.NewTable()
		return true
	}
}

func fieldName(sf reflect.StructField) string {
	if tag := sf.Tag.Get("lua"); tag != "" {
		if tag == "-" {
			return "-"
		}
		return tag
	}
	if tag := sf.Tag.Get("json"); tag != "" {
		parts := strings.Split(tag, ",")
		if parts[0] != "" {
			return parts[0]
		}
	}
	// default: lowerCamel the field name
	return lowerFirst(sf.Name)
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = []rune(strings.ToLower(string(r[0])))[0]
	return string(r)
}

// TableString: get string field from a Lua table at tblIndex.
func TableString(L *lua.State, tblIndex int, key string) (string, bool) {
	L.Field(tblIndex, key)
	defer L.Pop(1)
	if L.IsNoneOrNil(-1) {
		return "", false
	}
	s, _ := L.ToString(-1)
	return s, true
}
