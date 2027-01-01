package plugin_test

import (
	"reflect"
	"testing"

	"github.com/ogudf/guilan/plugin"
	"github.com/ogudf/guilan/server"
)

// Every server hook must have an On method that receives it.
func TestEveryHookHasAnEvent(t *testing.T) {
	s, m := start(t)
	called := map[string]bool{}
	err := m.Load(plugin.Api{Name: "tudo", OnEnable: func(c *plugin.Context) error {
		hooks := reflect.TypeFor[server.Hooks]()
		for i := range hooks.NumField() {
			field := hooks.Field(i)
			on := reflect.ValueOf(c).MethodByName("On" + field.Name)
			if !on.IsValid() || !listens(on.Type().In(0), hookFunc(field.Type)) || !on.Type().IsVariadic() {
				t.Errorf("no On%s", field.Name)
				continue
			}
			ft := on.Type().In(0)
			on.Call([]reflect.Value{reflect.MakeFunc(ft, func([]reflect.Value) (out []reflect.Value) {
				called[field.Name] = true
				for range ft.NumOut() {
					out = append(out, reflect.ValueOf(true))
				}
				return out
			})})
		}
		return nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	hooks := reflect.ValueOf(&s.Hooks).Elem()
	for i := range hooks.NumField() {
		name := hooks.Type().Field(i).Name
		list := hooks.Field(i)
		if list.Kind() == reflect.Struct { // a server.Hook
			list = list.Addr().MethodByName("All").Call(nil)[0]
		}
		if list.Len() == 0 {
			t.Errorf("%s not dispatched", name)
			continue
		}
		fn := list.Index(list.Len() - 1)
		var args []reflect.Value
		for j := range fn.Type().NumIn() {
			args = append(args, reflect.Zero(fn.Type().In(j)))
		}
		fn.Call(args)
		if !called[name] {
			t.Errorf("On%s not called", name)
		}
	}
}

// listens tells if a listener takes what the hook gives and returns whether the
// chain goes on.
func listens(fn, hook reflect.Type) bool {
	if fn.NumIn() != hook.NumIn() || fn.NumOut() != 1 || fn.Out(0).Kind() != reflect.Bool {
		return false
	}
	for i := range fn.NumIn() {
		if fn.In(i) != hook.In(i) {
			return false
		}
	}
	return true
}

// hookFunc is the type of the functions of a field of server.Hooks.
func hookFunc(t reflect.Type) reflect.Type {
	if t.Kind() == reflect.Slice {
		return t.Elem()
	}
	all, _ := reflect.PointerTo(t).MethodByName("All")
	return all.Type.Out(0).Elem()
}
