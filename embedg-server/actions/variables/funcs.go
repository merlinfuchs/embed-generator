package variables

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/expr-lang/expr"
)

// functions are added to expr's builtins, which already have now(), date(), upper(), join(), map()
// and the like.
var functions = []expr.Option{
	expr.Function("discordTimestamp", discordTimestamp),
	expr.Function("formatTime", formatTime),
	expr.Function("randInt", randInt),
}

// discordTimestamp formats a time or Unix timestamp in seconds as Discord's <t:...> markup, which
// every reader sees in their own timezone: discordTimestamp(now(), "R").
func discordTimestamp(params ...any) (any, error) {
	if len(params) < 1 || len(params) > 2 {
		return nil, errors.New("discordTimestamp takes a time and an optional style")
	}

	unix, err := unixSeconds(params[0])
	if err != nil {
		return nil, err
	}

	if len(params) == 1 {
		return discord.TimestampMention(unix), nil
	}

	style, _ := params[1].(string)
	switch style {
	case "t", "T", "d", "D", "f", "F", "R":
		return discord.FormattedTimestampMention(unix, discord.TimestampStyle(style)), nil
	}
	return nil, fmt.Errorf("unknown timestamp style %v, use one of t, T, d, D, f, F or R", params[1])
}

func unixSeconds(v any) (int64, error) {
	switch t := v.(type) {
	case time.Time:
		return t.Unix(), nil
	case int:
		return int64(t), nil
	case int64:
		return t, nil
	case float64:
		if math.IsNaN(t) || math.IsInf(t, 0) {
			return 0, fmt.Errorf("%v is not a Unix timestamp", t)
		}
		return int64(t), nil
	case string:
		unix, err := strconv.ParseInt(t, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("%q is not a Unix timestamp", t)
		}
		return unix, nil
	}
	return 0, fmt.Errorf("expected a time or Unix timestamp, got %T", v)
}

// formatTime formats a time with a pattern like YYYY-MM-DD, in UTC or the named timezone:
// formatTime(now(), "D MMMM YYYY", "Europe/Berlin"). See formatPattern for the pattern.
func formatTime(params ...any) (any, error) {
	if len(params) < 1 || len(params) > 3 {
		return nil, errors.New("formatTime takes a time, an optional pattern and an optional timezone")
	}

	t, ok := params[0].(time.Time)
	if !ok {
		unix, err := unixSeconds(params[0])
		if err != nil {
			return nil, err
		}
		t = time.Unix(unix, 0).UTC()
	}

	pattern := "YYYY-MM-DD HH:mm"
	if len(params) >= 2 {
		if pattern, ok = params[1].(string); !ok {
			return nil, fmt.Errorf("the pattern must be text, got %T", params[1])
		}
	}

	if len(params) == 3 {
		name, ok := params[2].(string)
		if !ok {
			return nil, fmt.Errorf("the timezone must be text, got %T", params[2])
		}
		location, err := loadLocation(name)
		if err != nil {
			return nil, fmt.Errorf("unknown timezone %q", name)
		}
		t = t.In(location)
	}

	return formatPattern(t, pattern), nil
}

// patternTokens are the parts of a formatTime pattern, longest first so YYYY wins over YY. They're
// the ones most date libraries use, like Day.js and Moment.js.
var patternTokens = []struct {
	token  string
	format func(t time.Time) string
}{
	{"YYYY", func(t time.Time) string { return fmt.Sprintf("%04d", t.Year()) }},
	{"YY", func(t time.Time) string { return fmt.Sprintf("%02d", t.Year()%100) }},
	{"MMMM", func(t time.Time) string { return t.Month().String() }},
	{"MMM", func(t time.Time) string { return t.Month().String()[:3] }},
	{"MM", func(t time.Time) string { return fmt.Sprintf("%02d", int(t.Month())) }},
	{"M", func(t time.Time) string { return strconv.Itoa(int(t.Month())) }},
	{"dddd", func(t time.Time) string { return t.Weekday().String() }},
	{"ddd", func(t time.Time) string { return t.Weekday().String()[:3] }},
	{"DD", func(t time.Time) string { return fmt.Sprintf("%02d", t.Day()) }},
	{"D", func(t time.Time) string { return strconv.Itoa(t.Day()) }},
	{"HH", func(t time.Time) string { return fmt.Sprintf("%02d", t.Hour()) }},
	{"H", func(t time.Time) string { return strconv.Itoa(t.Hour()) }},
	{"hh", func(t time.Time) string { return fmt.Sprintf("%02d", hour12(t)) }},
	{"h", func(t time.Time) string { return strconv.Itoa(hour12(t)) }},
	{"mm", func(t time.Time) string { return fmt.Sprintf("%02d", t.Minute()) }},
	{"m", func(t time.Time) string { return strconv.Itoa(t.Minute()) }},
	{"ss", func(t time.Time) string { return fmt.Sprintf("%02d", t.Second()) }},
	{"s", func(t time.Time) string { return strconv.Itoa(t.Second()) }},
	{"A", func(t time.Time) string { return t.Format("PM") }},
	{"a", func(t time.Time) string { return t.Format("pm") }},
}

func hour12(t time.Time) int {
	if h := t.Hour() % 12; h != 0 {
		return h
	}
	return 12
}

// formatPattern writes t in pattern, replacing each token of patternTokens. Text in square brackets
// is kept as written, so [at] isn't read as the a of am and pm. Everything else is kept, too.
func formatPattern(t time.Time, pattern string) string {
	var b strings.Builder
	for i := 0; i < len(pattern); {
		if pattern[i] == '[' {
			if end := strings.IndexByte(pattern[i:], ']'); end != -1 {
				b.WriteString(pattern[i+1 : i+end])
				i += end + 1
				continue
			}
		}

		matched := false
		for _, tok := range patternTokens {
			if strings.HasPrefix(pattern[i:], tok.token) {
				b.WriteString(tok.format(t))
				i += len(tok.token)
				matched = true
				break
			}
		}
		if !matched {
			b.WriteByte(pattern[i])
			i++
		}
	}
	return b.String()
}

// randInt returns a random integer from min to max, both included: randInt(1, 6) rolls a die.
// Without a minimum, it starts at 1, so randInt(6) does too.
func randInt(params ...any) (any, error) {
	if len(params) < 1 || len(params) > 2 {
		return nil, errors.New("randInt takes an optional minimum and a maximum")
	}

	bounds := make([]int, len(params))
	for i, param := range params {
		n, ok := param.(int)
		if !ok {
			return nil, fmt.Errorf("randInt takes whole numbers, got %T", param)
		}
		bounds[i] = n
	}

	minimum, maximum := 1, bounds[0]
	if len(bounds) == 2 {
		minimum, maximum = bounds[0], bounds[1]
	}
	if maximum < minimum {
		return nil, errors.New("the maximum of randInt can't be less than the minimum")
	}
	// The difference is negative when it overflows, and one more than it can't be held either.
	span := maximum - minimum
	if span < 0 || span == math.MaxInt {
		return nil, errors.New("the range of randInt is too large")
	}

	return minimum + rand.IntN(span+1), nil
}

// locations caches loaded timezones, as time.LoadLocation reads the tz database every time.
// Only names that load are kept, so the cache is bounded by the about 600 timezones.
var locations sync.Map

func loadLocation(name string) (*time.Location, error) {
	if l, ok := locations.Load(name); ok {
		return l.(*time.Location), nil
	}
	l, err := time.LoadLocation(name)
	if err != nil {
		return nil, err
	}
	locations.Store(name, l)
	return l, nil
}
