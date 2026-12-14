package variables

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/expr-lang/expr"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
)

const (
	// MaxExpressionLength bounds a single expression handed to expr.Compile, which allocates AST
	// nodes proportional to its input.
	MaxExpressionLength = 10_000

	// MaxTemplateLength bounds a whole text before its placeholders are evaluated. Each
	// placeholder is bounded by MaxExpressionLength, but a text may contain many of them.
	MaxTemplateLength = 100_000

	// DefaultMaxOutput bounds what the placeholders of one text expand to. Every placeholder runs
	// in its own expr VM with its own memory budget, so only this bounds the total.
	DefaultMaxOutput = 4000
)

// CompileError means an expression is invalid, like a misspelled function, as opposed to failing
// for the values it ran with.
type CompileError struct {
	Err error
}

func (e *CompileError) Error() string { return e.Err.Error() }

func (e *CompileError) Unwrap() error { return e.Err }

var (
	ErrExpressionTooLong = errors.New("expression too long")
	ErrTemplateTooLong   = errors.New("text too long")
	ErrOutputTooLong     = errors.New("variables expanded to too much text")
)

// Env holds the variables of an expression by name.
type Env map[string]any

// Eval runs one expression.
func Eval(expression string, env Env) (any, error) {
	if len(expression) > MaxExpressionLength {
		return nil, fmt.Errorf("%w: %d characters, limit is %d", ErrExpressionTooLong, len(expression), MaxExpressionLength)
	}

	program, err := compile(expression, env)
	if err != nil {
		return nil, &CompileError{err}
	}

	// The env has to be handed to Run as a plain map[string]any, not as Env. expr's OpLoadFast
	// opcode type-asserts the env to map[string]any without a comma-ok, so a named map type
	// panics on every identifier lookup.
	return expr.Run(program, map[string]any(env))
}

// Context renders the placeholders of message texts with the variables of its providers.
type Context struct {
	env Env

	MaxOutput int
}

func NewContext(providers ...Provider) *Context {
	env := Env{}
	for _, provider := range providers {
		provider(env)
	}

	return &Context{env: env, MaxOutput: DefaultMaxOutput}
}

func (c *Context) ParseAndExecuteMessage(m *actions.MessageWithActions) error {
	return m.RenderText(c.ParseAndExecute)
}

// EscapeMessage escapes every text of a message so it's sent as written, like one restored from
// Discord, whose texts are what was sent and not what was written.
func EscapeMessage(m *actions.MessageWithActions) {
	_ = m.RenderText(func(text string) (string, error) {
		return Escape(text), nil
	})
}

// FillChannelMessage fills in the placeholders of a message sent to a channel outside of an
// interaction, with the server and channel as variables. channel may be nil. internalErr is a
// lookup that failed on our side. err is the user's to fix, which can only be the message growing
// too long, as a placeholder that doesn't resolve is sent as written.
func FillChannelMessage(ctx context.Context, guildState *guildstate.Provider, guildID, channelID common.ID, channel discord.GuildChannel, m *actions.MessageWithActions) (internalErr, err error) {
	src := NewSource(ctx, guildState)
	err = NewContext(
		NewGuildProvider(src, guildID, nil),
		NewChannelProvider(src, channelID, channel),
	).ParseAndExecuteMessage(m)
	return src.Err(), err
}

// ParseAndExecute replaces the placeholders of text with their values.
//
// A placeholder that doesn't resolve is sent as it was written, instead of failing like other
// invalid input does. Text like {reason} was written for other bots long before placeholders
// existed and has to keep sending unchanged, and a placeholder can't be told apart from such text
// before it runs. The editor warns about these instead.
func (c *Context) ParseAndExecute(text string) (string, error) {
	if !strings.Contains(text, "{") {
		return text, nil
	}
	if len(text) > MaxTemplateLength {
		return "", fmt.Errorf("%w: %d characters, limit is %d", ErrTemplateTooLong, len(text), MaxTemplateLength)
	}

	var b strings.Builder
	b.Grow(len(text))

	// Literal text is already bounded by the input, so only what placeholders expand to counts.
	emitted := 0
	for _, segment := range Scan(text) {
		if !segment.Placeholder {
			b.WriteString(segment.Text)
			continue
		}

		value, ok := c.resolve(segment.Text)
		if !ok {
			b.WriteString(segment.Source())
			continue
		}

		emitted += len(value)
		if emitted > c.MaxOutput {
			return "", fmt.Errorf("%w: limit is %d characters", ErrOutputTooLong, c.MaxOutput)
		}
		b.WriteString(value)
	}

	return b.String(), nil
}

// resolve returns the text of an expression, or false if it fails or has no value.
func (c *Context) resolve(expression string) (string, bool) {
	value, err := Eval(expression, c.env)
	if err != nil {
		return "", false
	}
	return format(value)
}

// format returns the text a value is sent as, or false for nil.
func format(value any) (string, bool) {
	if value == nil {
		return "", false
	}

	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Pointer && rv.IsNil() {
		return "", false
	}

	switch v := value.(type) {
	case string:
		return v, true
	case time.Time:
		// Discord shows it in the timezone of whoever reads the message.
		return discord.TimestampMention(v.Unix()), true
	case fmt.Stringer:
		return v.String(), true
	case bool:
		return strconv.FormatBool(v), true
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32), true
	}

	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		items := make([]string, 0, rv.Len())
		for i := range rv.Len() {
			if item, ok := format(rv.Index(i).Interface()); ok {
				items = append(items, item)
			}
		}
		return strings.Join(items, ", "), true
	case reflect.Map, reflect.Struct:
		raw, err := json.Marshal(value)
		if err != nil {
			return "", false
		}
		return string(raw), true
	}

	return fmt.Sprint(value), true
}
