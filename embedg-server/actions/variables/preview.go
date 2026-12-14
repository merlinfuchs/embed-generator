package variables

import (
	"errors"
	"slices"
	"unicode/utf16"

	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/parser"
)

// Why a placeholder stays as written, for the editor to explain.
const (
	// ReasonUnknown is a name that isn't a variable anywhere, like text written for another bot.
	ReasonUnknown = "unknown"
	// ReasonUnavailable is a variable that the scope doesn't have, like user in a scheduled
	// message.
	ReasonUnavailable = "unavailable"
	// ReasonInvalid is an expression that doesn't compile, like a misspelled function.
	ReasonInvalid = "invalid"
	// ReasonFailed is an expression that failed for the values it ran with.
	ReasonFailed = "failed"
	// ReasonEmpty is an expression without a value, like a field that isn't set.
	ReasonEmpty = "empty"
	// ReasonTooLong is a placeholder that takes the text past what placeholders may add.
	ReasonTooLong = "too_long"
)

// PlaceholderPreview is what a placeholder of a text is replaced with, or why it stays as written.
type PlaceholderPreview struct {
	// Start and End are offsets in UTF-16 code units, as JavaScript counts them, and include the
	// braces.
	Start int     `json:"start"`
	End   int     `json:"end"`
	Value *string `json:"value"`
	// StandIn is a value that stands in for one only known when the text is sent, like
	// [args.reason] for a command option.
	StandIn bool `json:"stand_in,omitempty"`
	// Reason is one of the Reason constants when Value is nil.
	Reason string `json:"reason,omitempty"`
	// Detail is the name for ReasonUnknown and ReasonUnavailable, and the error for ReasonInvalid
	// and ReasonFailed.
	Detail string `json:"detail,omitempty"`
}

// Preview fills in the placeholders of text like ParseAndExecute and tells why the others stay as
// written. A text over MaxTemplateLength has no preview, as it can't be sent.
func (c *Context) Preview(text string) []PlaceholderPreview {
	res := []PlaceholderPreview{}
	if len(text) > MaxTemplateLength {
		return res
	}

	emitted := 0
	offset, units := 0, 0
	for _, segment := range Scan(text) {
		units += utf16Len(text[offset:segment.Start])
		start := units
		units += utf16Len(text[segment.Start:segment.End])
		offset = segment.End
		if !segment.Placeholder {
			continue
		}

		p := c.preview(segment.Text)
		p.Start, p.End = start, units
		if p.Value != nil {
			emitted += len(*p.Value)
			if emitted > c.MaxOutput {
				p.Value, p.Reason = nil, ReasonTooLong
			}
		}
		res = append(res, p)
	}
	return res
}

func (c *Context) preview(expression string) PlaceholderPreview {
	value, err := Eval(expression, c.env)
	if err == nil {
		if text, ok := format(value); ok {
			_, standIn := value.(placeholderValue)
			return PlaceholderPreview{Value: &text, StandIn: standIn}
		}
	}

	// A name that isn't a variable here explains the failure better than what it caused.
	for _, name := range unknownNames(expression, c.env) {
		if _, ok := lookupVariable(name); ok {
			return PlaceholderPreview{Reason: ReasonUnavailable, Detail: name}
		}
		return PlaceholderPreview{Reason: ReasonUnknown, Detail: name}
	}

	var compileErr *CompileError
	switch {
	case errors.As(err, &compileErr):
		return PlaceholderPreview{Reason: ReasonInvalid, Detail: compileErr.Error()}
	case err != nil:
		return PlaceholderPreview{Reason: ReasonFailed, Detail: err.Error()}
	}
	return PlaceholderPreview{Reason: ReasonEmpty}
}

// unknownNames are the variables an expression reads that the env doesn't have. expr compiles
// them to nil, as AllowUndefinedVariables is set.
func unknownNames(expression string, env Env) []string {
	tree, err := parser.Parse(expression)
	if err != nil {
		return nil
	}
	v := &nameVisitor{env: env, declared: map[string]bool{}, callees: map[ast.Node]bool{}}
	ast.Walk(&tree.Node, v)
	return v.unknown
}

type nameVisitor struct {
	env      Env
	declared map[string]bool
	callees  map[ast.Node]bool
	unknown  []string
}

func (v *nameVisitor) Visit(node *ast.Node) {
	switch n := (*node).(type) {
	case *ast.CallNode:
		v.callees[n.Callee] = true
	case *ast.VariableDeclaratorNode:
		v.declared[n.Name] = true
	case *ast.IdentifierNode:
		if v.callees[n] || v.declared[n.Value] {
			return
		}
		if _, ok := v.env[n.Value]; !ok {
			v.unknown = append(v.unknown, n.Value)
		}
	}
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// placeholderValue stands in for a variable in the editor's preview that only has a value when the
// text is sent, like a command option. It shows as its path in brackets, and so do its fields.
type placeholderValue struct {
	path string
}

func (p placeholderValue) String() string {
	return "[" + p.path + "]"
}

func (p placeholderValue) lazyFields() any {
	return struct{}{}
}

func (p placeholderValue) lazyField(name string) (any, bool, error) {
	return placeholderValue{path: p.path + "." + name}, true, nil
}

// NewPlaceholderProvider adds every variable of the scope that the providers before it didn't, as
// its name in brackets, like [args.reason] for a command option.
func NewPlaceholderProvider(scope Scope) Provider {
	return func(env Env) {
		for _, v := range topLevel {
			if _, ok := env[v.name]; ok || !slices.Contains(v.scopes, scope) {
				continue
			}
			env[v.name] = placeholderValue{path: v.name}
		}
	}
}
