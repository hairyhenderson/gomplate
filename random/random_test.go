package random

import (
	"math"
	"strconv"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMatchChars(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping slow test")
	}

	t.Parallel()

	testdata := []struct {
		in       string
		expected string
	}{
		{"[a-g]", "abcdefg"},
		{"[a-zA-Z0-9_.-]", defaultSet},
		{"[[:alpha:]]", "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"},
	}

	for i, d := range testdata {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()

			out, err := matchChars(d.in)
			require.NoError(t, err)
			assert.EqualValues(t, d.expected, out)
		})
	}
}

func TestGraphicRunes(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping slow test")
	}

	t.Parallel()

	assert.Equal(t, filterRange(0, unicode.MaxRune), graphicRunes())
}

func TestStringRE(t *testing.T) {
	t.Parallel()

	r, err := StringRE(15, "[\\p{Yi}[:alnum:]]")
	require.NoError(t, err)
	assert.Equal(t, 15, utf8.RuneCountInString(r))

	_, err = StringRE(1, "[bogus")
	require.Error(t, err)

	// a second call with the same pattern uses the cached character set
	r, err = StringRE(15, "[a-c]")
	require.NoError(t, err)
	assert.Regexp(t, "^[a-c]{15}$", r)

	r, err = StringRE(15, "[a-c]")
	require.NoError(t, err)
	assert.Regexp(t, "^[a-c]{15}$", r)

	// errors are not cached
	_, err = StringRE(1, "[bogus")
	require.Error(t, err)

	_, err = StringRE(-1, "")
	require.Error(t, err)

	// control characters aren't printable, so nothing matches
	_, err = StringRE(1, `[\x00-\x1f]`)
	require.ErrorContains(t, err, "no printable characters match")
}

func TestStringBounds(t *testing.T) {
	t.Parallel()

	_, err := StringBounds(15, 0, 19)
	require.Error(t, err)

	_, err = StringBounds(-1, 'a', 'z')
	require.Error(t, err)

	r, err := StringBounds(1, 0, math.MaxInt32)
	require.NoError(t, err)
	assert.Equal(t, 1, utf8.RuneCountInString(r))

	r, err = StringBounds(1, math.MinInt32, 'a')
	require.NoError(t, err)
	assert.Equal(t, 1, utf8.RuneCountInString(r))

	// surrogate range isn't valid, should error
	_, err = StringBounds(15, 0xd800, 0xdfff)
	require.Error(t, err)

	r, err = StringBounds(1, 'a', 'a')
	require.NoError(t, err)
	assert.Equal(t, "a", r)

	r, err = StringBounds(99, 'a', 'b')
	require.NoError(t, err)
	assert.Regexp(t, "^[a-b]+$", r)

	r, err = StringBounds(100, 0x0020, 0x007f)
	require.NoError(t, err)
	assert.Regexp(t, "^[\u0020-\u007f]*$", r)

	// only 🂱 (\U0001F0B1) in this range is "graphic"
	r, err = StringBounds(8, 0x0001f0af, 0x0001f0b1)
	require.NoError(t, err)
	assert.Regexp(t, "^🂱🂱🂱🂱🂱🂱🂱🂱$", r)
}

func TestItem(t *testing.T) {
	t.Parallel()

	_, err := Item(nil)
	require.Error(t, err)

	i, err := Item([]any{"foo"})
	require.NoError(t, err)
	assert.Equal(t, "foo", i)

	in := []any{"foo", "bar"}
	seen := map[any]bool{}
	for range 30 {
		i, err = Item(in)
		require.NoError(t, err)
		seen[i] = true
	}
	assert.True(t, seen["foo"], "expected \"foo\" to appear in 30 random picks")
	assert.True(t, seen["bar"], "expected \"bar\" to appear in 30 random picks")
}

func TestNumber(t *testing.T) {
	t.Parallel()

	_, err := Number(0, -1)
	require.Error(t, err)
	_, err = Number(0, math.MaxInt64)
	require.Error(t, err)
	_, err = Number(math.MinInt64, 0)
	require.Error(t, err)

	testdata := []struct {
		min, max, expected int64
		delta              float64
	}{
		{0, 100, 50, 50},
		{0, 0, 0, 0},
		{9, 9, 9, 0},
		{-10, -10, -10, 0},
		{-10, -0, -5, 5},
	}
	for _, d := range testdata {
		n, err := Number(d.min, d.max)
		require.NoError(t, err)
		assert.InDelta(t, d.expected, n, d.delta)
	}
}

func TestFloat(t *testing.T) {
	t.Parallel()

	_, err := Float(1, 0)
	require.Error(t, err)
	_, err = Float(math.NaN(), 1)
	require.Error(t, err)
	_, err = Float(0, math.NaN())
	require.Error(t, err)

	for range 100 {
		n, err := Float(-math.MaxFloat64, math.MaxFloat64)
		require.NoError(t, err)
		require.False(t, math.IsNaN(n) || math.IsInf(n, 0), "Float returned %v", n)
		require.GreaterOrEqual(t, n, -math.MaxFloat64)
		require.LessOrEqual(t, n, math.MaxFloat64)
	}

	testdata := []struct {
		min, max, expected float64
		delta              float64
	}{
		{0, 1.0, 0.5, 0.5},
		{0, 0.5, 0.25, 0.25},
		{490, 500, 495, 5},
		{-500, 500, 0, 500},
		{0, math.MaxFloat64, math.MaxFloat64 / 2, math.MaxFloat64 / 2},
	}

	for _, d := range testdata {
		n, err := Float(d.min, d.max)
		require.NoError(t, err)
		assert.InDelta(t, d.expected, n, d.delta)
	}
}

func BenchmarkStringRE(b *testing.B) {
	for _, re := range []string{"", "[[:alpha:]]", "[[:alnum:]]", "[a-f0-9]"} {
		b.Run(re, func(b *testing.B) {
			for b.Loop() {
				_, _ = StringRE(16, re)
			}
		})
	}
}

func BenchmarkMatchChars(b *testing.B) {
	for b.Loop() {
		_, _ = matchChars("[[:alpha:]]")
	}
}
