package types

import (
	"encoding/json"
	"reflect"
	"testing"
)

// plain reports the first field of t, walked down, that is not a string, a
// whole number, a yes or no, or a list or struct of those.
func plain(t reflect.Type, path string) string {
	switch t.Kind() {
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if t.PkgPath() != "" {
			return path + " is a named type " + t.String()
		}
		return ""
	case reflect.Slice:
		return plain(t.Elem(), path+"[]")
	case reflect.Struct:
		for i := range t.NumField() {
			f := t.Field(i)
			if bad := plain(f.Type, path+"."+f.Name); bad != "" {
				return bad
			}
		}
		return ""
	default:
		return path + " is a " + t.Kind().String()
	}
}

// TestDescriptionIsPlainData holds that a Description is plain data, that
// every type's survives JSON unchanged, and that an offered type's own
// fields come through.
func TestDescriptionIsPlainData(t *testing.T) {
	t.Parallel()
	t.Run("description_is_plain_data", func(t *testing.T) {
		t.Parallel()
		if bad := plain(reflect.TypeFor[Description](), "Description"); bad != "" {
			t.Errorf("not plain data: %s", bad)
		}
		r, err := NewRegistry(waterings(), pages())
		if err != nil {
			t.Fatal(err)
		}
		for _, typ := range r.All() {
			d := Describe(typ)
			raw, err := json.Marshal(d)
			if err != nil {
				t.Fatal(err)
			}
			var back Description
			if err := json.Unmarshal(raw, &back); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(back, d) {
				t.Errorf("%s changed through JSON:\n%+v\n%+v", typ.Key, d, back)
			}
		}
		count := Describe(Generic("total"))
		if count.Direction != "at_least" || count.Aggregate != "" || len(count.Periods) != 4 || count.StepMilli != 1000 {
			t.Errorf("count is described as %+v", count)
		}
		p, _ := r.Get("example.pages")
		got := Describe(p)
		if got.Module != "example" || got.Hand != "beside" || !got.IsCatchUpAllowed {
			t.Errorf("an offered type's own fields: module %q, hand %q, catch-up %v", got.Module, got.Hand, got.IsCatchUpAllowed)
		}
		if m := Describe(Generic("level")); m.Direction != "" || m.Aggregate != "" || !m.IsUnitKindEditable {
			t.Errorf("measure is described as %+v", m)
		}
	})
}
