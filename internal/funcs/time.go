package funcs

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	gotime "time"

	"github.com/hairyhenderson/gomplate/v5/conv"
	"github.com/hairyhenderson/gomplate/v5/env"
	"github.com/hairyhenderson/gomplate/v5/time"
)

// CreateTimeFuncs -
func CreateTimeFuncs(ctx context.Context) map[string]any {
	ns := &TimeFuncs{
		ctx:         ctx,
		ANSIC:       gotime.ANSIC,
		UnixDate:    gotime.UnixDate,
		RubyDate:    gotime.RubyDate,
		RFC822:      gotime.RFC822,
		RFC822Z:     gotime.RFC822Z,
		RFC850:      gotime.RFC850,
		RFC1123:     gotime.RFC1123,
		RFC1123Z:    gotime.RFC1123Z,
		RFC3339:     gotime.RFC3339,
		RFC3339Nano: gotime.RFC3339Nano,
		Kitchen:     gotime.Kitchen,
		Stamp:       gotime.Stamp,
		StampMilli:  gotime.StampMilli,
		StampMicro:  gotime.StampMicro,
		StampNano:   gotime.StampNano,
	}

	return map[string]any{
		"time": func() any { return ns },
	}
}

// TimeFuncs -
type TimeFuncs struct {
	ctx         context.Context
	ANSIC       string
	UnixDate    string
	RubyDate    string
	RFC822      string
	RFC822Z     string
	RFC850      string
	RFC1123     string
	RFC1123Z    string
	RFC3339     string
	RFC3339Nano string
	Kitchen     string
	Stamp       string
	StampMilli  string
	StampMicro  string
	StampNano   string
}

// ZoneName - return the local system's time zone's name
func (TimeFuncs) ZoneName() string {
	return time.ZoneName()
}

// ZoneOffset - return the local system's time zone's name
func (TimeFuncs) ZoneOffset() int {
	return time.ZoneOffset()
}

// Parse -
func (TimeFuncs) Parse(layout string, value any) (gotime.Time, error) {
	return gotime.Parse(layout, conv.ToString(value))
}

// ParseLocal -
func (f TimeFuncs) ParseLocal(layout string, value any) (gotime.Time, error) {
	tz := env.Getenv("TZ", "Local")
	return f.ParseInLocation(layout, tz, value)
}

// ParseInLocation -
func (TimeFuncs) ParseInLocation(layout, location string, value any) (gotime.Time, error) {
	loc, err := gotime.LoadLocation(location)
	if err != nil {
		return gotime.Time{}, err
	}
	return gotime.ParseInLocation(layout, conv.ToString(value), loc)
}

// Now -
func (TimeFuncs) Now() gotime.Time {
	return gotime.Now()
}

// Unix - convert UNIX time (in seconds since the UNIX epoch) into a time.Time for further processing
// Takes a string or number (int or float)
func (TimeFuncs) Unix(in any) (gotime.Time, error) {
	sec, nsec, err := parseNum(in)
	if err != nil {
		return gotime.Time{}, err
	}
	return gotime.Unix(sec, nsec), nil
}

// Nanosecond -
func (TimeFuncs) Nanosecond(n any) (gotime.Duration, error) {
	in, err := conv.ToInt64(n)
	if err != nil {
		return 0, fmt.Errorf("expected a number: %w", err)
	}

	return gotime.Nanosecond * gotime.Duration(in), nil
}

// Microsecond -
func (TimeFuncs) Microsecond(n any) (gotime.Duration, error) {
	in, err := conv.ToInt64(n)
	if err != nil {
		return 0, fmt.Errorf("expected a number: %w", err)
	}

	return gotime.Microsecond * gotime.Duration(in), nil
}

// Millisecond -
func (TimeFuncs) Millisecond(n any) (gotime.Duration, error) {
	in, err := conv.ToInt64(n)
	if err != nil {
		return 0, fmt.Errorf("expected a number: %w", err)
	}

	return gotime.Millisecond * gotime.Duration(in), nil
}

// Second -
func (TimeFuncs) Second(n any) (gotime.Duration, error) {
	in, err := conv.ToInt64(n)
	if err != nil {
		return 0, fmt.Errorf("expected a number: %w", err)
	}

	return gotime.Second * gotime.Duration(in), nil
}

// Minute -
func (TimeFuncs) Minute(n any) (gotime.Duration, error) {
	in, err := conv.ToInt64(n)
	if err != nil {
		return 0, fmt.Errorf("expected a number: %w", err)
	}

	return gotime.Minute * gotime.Duration(in), nil
}

// Hour -
func (TimeFuncs) Hour(n any) (gotime.Duration, error) {
	in, err := conv.ToInt64(n)
	if err != nil {
		return 0, fmt.Errorf("expected a number: %w", err)
	}

	return gotime.Hour * gotime.Duration(in), nil
}

// ParseDuration -
func (TimeFuncs) ParseDuration(n any) (gotime.Duration, error) {
	return gotime.ParseDuration(conv.ToString(n))
}

// Since -
func (TimeFuncs) Since(n gotime.Time) gotime.Duration {
	return gotime.Since(n)
}

// Until -
func (TimeFuncs) Until(n gotime.Time) gotime.Duration {
	return gotime.Until(n)
}

// convert a number input to a pair of int64s, representing the integer portion and the decimal remainder
// this can handle a string as well as any integer or float type
// precision is at the "nano" level (i.e. 1e+9)
func parseNum(in any) (integral int64, fractional int64, err error) {
	if s, ok := in.(string); ok {
		ss := strings.Split(s, ".")
		if len(ss) > 2 {
			return 0, 0, fmt.Errorf("can not parse '%s' as a number - too many decimal points", s)
		}
		if len(ss) == 1 {
			integral, err := strconv.ParseInt(s, 0, 64)
			return integral, 0, err
		}
		integral, err := strconv.ParseInt(ss[0], 0, 64)
		if err != nil {
			return integral, 0, err
		}
		fractional, err = strconv.ParseInt(padRight(ss[1], "0", 9), 0, 64)
		return integral, fractional, err
	}
	if s, ok := in.(fmt.Stringer); ok {
		return parseNum(s.String())
	}
	switch v := reflect.ValueOf(in); v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), 0, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		u := v.Uint()
		if u > math.MaxInt64 {
			return 0, 0, fmt.Errorf("can not parse %d - would overflow int64", u)
		}

		return int64(u), 0, nil
	}
	if f, ok := in.(float64); ok {
		return 0, 0, fmt.Errorf("can not parse floating point number (%f) - use a string instead", f)
	}
	if in == nil {
		return 0, 0, nil
	}
	return 0, 0, nil
}

// pads a number with zeroes
func padRight(in, pad string, length int) string {
	for {
		in += pad
		if len(in) > length {
			return in[0:length]
		}
	}
}
