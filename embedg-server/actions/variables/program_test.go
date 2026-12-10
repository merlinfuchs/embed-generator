package variables

import (
	"fmt"
	"reflect"
	"testing"
)

// A cached program reads the values of the env it runs with, not the one it was compiled with.
func TestCachedProgramUsesNewValues(t *testing.T) {
	for _, name := range []string{"a", "b"} {
		env := Env{
			"user": &UserEnv{Username: name},
			"n":    len(name),
			"m":    map[string]any{"k": name},
		}
		expression := `user.username + m.k + string(n)`
		res, err := Eval(expression, env)
		if err != nil {
			t.Fatal(err)
		}
		if res != name+name+"1" {
			t.Errorf("got %v, want %v", res, name+name+"1")
		}
		requireCached(t, expression, env)
	}
}

// The same expression compiles again when the types of the env differ, as they decide how fields
// are read.
func TestCachedProgramPerEnvTypes(t *testing.T) {
	expression := `server?.id ?? "none"`

	for _, c := range []struct {
		env  Env
		want string
	}{
		{Env{"server": &ServerEnv{ID: "1"}}, "1"},
		{Env{"server": map[string]any{"id": "2"}}, "2"},
		{Env{"server": nil}, "none"},
		{Env{}, "none"},
	} {
		res, err := Eval(expression, c.env)
		if err != nil {
			t.Fatal(err)
		}
		if res != c.want {
			t.Errorf("got %v, want %v", res, c.want)
		}
		requireCached(t, expression, c.env)
	}
}

func TestProgramKey(t *testing.T) {
	a := programKey("x", Env{"user": &UserEnv{ID: "1"}, "n": 1})
	if a != programKey("x", Env{"n": 2, "user": &UserEnv{ID: "2"}}) {
		t.Error("the key depends on the values of the env")
	}
	for _, other := range []string{
		programKey("y", Env{"user": &UserEnv{}, "n": 1}),
		programKey("x", Env{"user": &UserEnv{}, "n": "1"}),
		programKey("x", Env{"user": &UserEnv{}}),
	} {
		if a == other {
			t.Error("different expressions or env types have the same key")
		}
	}
}

func TestProgramCacheSize(t *testing.T) {
	for i := range 1000 {
		if _, err := Eval(fmt.Sprintf("%d + 1", i), Env{}); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 1000 {
		requireCached(t, fmt.Sprintf("%d + 1", i), Env{})
	}
}

// requireCached waits for the buffered Set of ristretto, so the next Eval uses the cached program.
func requireCached(t *testing.T, expression string, env Env) {
	t.Helper()
	programs().Wait()
	if _, ok := programs().Get(programKey(expression, env)); !ok {
		t.Fatalf("%s isn't cached", expression)
	}
}

// Every field of lazyFields is computed by lazyField and the other way around, so the editor
// lists exactly the fields that exist.
func TestLazyFieldsMatch(t *testing.T) {
	for _, env := range []lazyFielder{ServerEnv{}, ChannelEnv{}, RoleEnv{}} {
		fields := reflect.TypeOf(env.lazyFields())
		for i := range fields.NumField() {
			name := fields.Field(i).Tag.Get("expr")
			if _, ok, _ := env.lazyField(name); !ok {
				t.Errorf("%T lists %s, but doesn't compute it", env, name)
			}
		}
		if _, ok, _ := env.lazyField("nope"); ok {
			t.Errorf("%T computes an unknown field", env)
		}
	}
}
