package variables

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"sync"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/expr-lang/expr"
)

// functions are added to expr's builtins, which already have now(), date(), upper(), join(), map()
// and the like.
var functions = []expr.Option{
	expr.Function("discord_timestamp", discordTimestamp),
	expr.Function("format_time", formatTime),
	expr.Function("rand_int", randInt),
}

// discordTimestamp formats a time or Unix timestamp in seconds as Discord's <t:...> markup, which
// every reader sees in their own timezone: discord_timestamp(now(), "R").
func discordTimestamp(params ...any) (any, error) {
	if len(params) < 1 || len(params) > 2 {
		return nil, errors.New("discord_timestamp takes a time and an optional style")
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

// formatTime formats a time with a Go layout, in UTC or the named timezone:
// format_time(now(), "2006-01-02", "Europe/Berlin").
func formatTime(params ...any) (any, error) {
	if len(params) < 1 || len(params) > 3 {
		return nil, errors.New("format_time takes a time, an optional layout and an optional timezone")
	}

	t, ok := params[0].(time.Time)
	if !ok {
		unix, err := unixSeconds(params[0])
		if err != nil {
			return nil, err
		}
		t = time.Unix(unix, 0).UTC()
	}

	layout := time.RFC822
	if len(params) >= 2 {
		if layout, ok = params[1].(string); !ok {
			return nil, fmt.Errorf("the layout must be text, got %T", params[1])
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

	return t.Format(layout), nil
}

// randInt returns a random integer from min up to but not including max: rand_int(10) is 0 to 9,
// rand_int(1, 7) is 1 to 6.
func randInt(params ...any) (any, error) {
	if len(params) < 1 || len(params) > 2 {
		return nil, errors.New("rand_int takes an optional minimum and a maximum")
	}

	bounds := make([]int, len(params))
	for i, param := range params {
		n, ok := param.(int)
		if !ok {
			return nil, fmt.Errorf("rand_int takes whole numbers, got %T", param)
		}
		bounds[i] = n
	}

	minimum, maximum := 0, bounds[0]
	if len(bounds) == 2 {
		minimum, maximum = bounds[0], bounds[1]
	}
	// The difference is negative when it overflows, too.
	if maximum <= minimum || maximum-minimum <= 0 {
		return nil, errors.New("the maximum of rand_int must be greater than the minimum")
	}

	return minimum + rand.IntN(maximum-minimum), nil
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
