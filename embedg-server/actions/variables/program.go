package variables

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/dgraph-io/ristretto"
	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// programs caches compiled expressions, which are most of the cost of evaluating one. A compiled
// program only depends on the expression and the types of the env's values, which decide how
// fields are read, see fieldPatcher. The values are read when the program runs.
var programs = sync.OnceValue(func() *ristretto.Cache {
	cache, err := ristretto.NewCache(&ristretto.Config{
		NumCounters: 100_000,
		// Bytes, as estimated by programCost. The cache only keeps hashes of keys.
		MaxCost: 32 << 20,
		// Otherwise ristretto adds the size of its own entry to the cost.
		IgnoreInternalCost: true,
		BufferItems:        64,
	})
	if err != nil {
		panic(err)
	}
	return cache
})

// programCost estimates the memory of a program, which grows with its expression: about 2 KB for
// user.mention, and up to 850 KB for 10,000 characters of +x+x, as it keeps the parsed expression.
func programCost(expression string) int64 {
	return 1<<10 + 100*int64(len(expression))
}

// compiled is a cached compile result. Errors are cached too, since text written for other bots,
// like {Click here}, fails to compile every time it's sent.
type compiled struct {
	program *vm.Program
	err     error
}

func compile(expression string, env Env) (*vm.Program, error) {
	key := programKey(expression, env)
	if c, ok := programs().Get(key); ok {
		return c.(compiled).program, c.(compiled).err
	}

	program, err := compileUncached(expression, env)
	programs().Set(key, compiled{program, err}, programCost(expression))
	return program, err
}

func compileUncached(expression string, env Env) (*vm.Program, error) {
	opts := []expr.Option{
		expr.Env(env),
		expr.AllowUndefinedVariables(),
		expr.Timezone("UTC"),
	}
	opts = append(opts, functions...)
	opts = append(opts, patchOptions()...)

	return expr.Compile(expression, opts...)
}

// programKey is the expression with the types of the env's values by name.
func programKey(expression string, env Env) string {
	names := make([]string, 0, len(env))
	for name := range env {
		names = append(names, name)
	}
	slices.Sort(names)

	var b strings.Builder
	b.WriteString(expression)
	b.WriteByte(0)
	for _, name := range names {
		b.WriteByte(0)
		b.WriteString(name)
		b.WriteByte('=')
		writeType(&b, reflect.TypeOf(env[name]))
	}
	return b.String()
}

// writeType writes the address of t, which identifies it. Its name doesn't, as two types can
// have the same name in different packages. Types are never freed.
func writeType(b *strings.Builder, t reflect.Type) {
	if t == nil {
		b.WriteString("nil")
		return
	}
	var buf [16]byte
	b.Write(strconv.AppendUint(buf[:0], uint64(reflect.ValueOf(t).Pointer()), 16))
}
