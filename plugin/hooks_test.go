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
			if !on.IsValid() || on.Type().In(0) != field.Type.Elem() || !on.Type().IsVariadic() {
				t.Errorf("no On%s", field.Name)
				continue
			}
			ft := field.Type.Elem()
			on.Call([]reflect.Value{reflect.MakeFunc(ft, func([]reflect.Value) (out []reflect.Value) {
				called[field.Name] = true
				for i := range ft.NumOut() {
					out = append(out, reflect.Zero(ft.Out(i)))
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
