package log

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"testing"
	"time"

	"github.com/rambollwong/rainbowlog/level"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newJSONLogger constructs a logger that writes JSON output to buf with default meta keys.
// newJSONLogger 构造一个将 JSON 输出写入 buf 的 logger，并启用默认 meta keys。
func newJSONLogger(buf *bytes.Buffer) *Logger {
	return New(
		WithDefault(),
		WithConsolePrint(false),
		AppendsEncoderWriters(JsonEnc, buf),
	)
}

// decodeJSON decodes the single-line JSON in buf into a map and asserts it is valid JSON.
// decodeJSON 将 buf 中的单行 JSON 解码为 map，并校验其为合法 JSON。
func decodeJSON(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	var m map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &m), "output should be valid JSON, got: %s", buf.String())
	return m
}

func TestLogger_JSONBasicFields(t *testing.T) {
	buf := &bytes.Buffer{}
	l := newJSONLogger(buf)

	l.Info().Str("name", "alice").Int("age", 30).Msg("hello").Done()

	m := decodeJSON(t, buf)
	assert.Equal(t, "hello", m[MsgFieldName])
	assert.Equal(t, "alice", m["name"])
	assert.Equal(t, float64(30), m["age"])
	// meta fields
	// meta 字段
	assert.Equal(t, "INFO", m[MetaLevelFieldName])
	assert.NotEmpty(t, m[MetaTimeFieldName])
	assert.Contains(t, m[MetaCallerFieldName], ".go")
}

func TestLogger_JSONFieldTypes(t *testing.T) {
	buf := &bytes.Buffer{}
	l := newJSONLogger(buf)

	tm := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	l.Info().
		Int64("i64", int64(1<<40)).
		Float64("f64", 3.14).
		Str("s", "text").
		Strs("tags", "a", "b").
		Ints("nums", 1, 2, 3).
		Bytes("raw", []byte{0x01, 0x02}).
		Hex("hex", []byte{0xab}).
		Time("t", "2006-01-02", tm).
		Dur("dur", time.Second, 1500*time.Millisecond).
		IPAddr("ip", net.ParseIP("192.0.2.1")).
		MACAddr("mac", net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}).
		Any("any", map[string]any{"k": "v"}).
		Msg("fields").
		Done()

	m := decodeJSON(t, buf)
	assert.Equal(t, float64(1<<40), m["i64"])
	assert.Equal(t, 3.14, m["f64"])
	assert.Equal(t, "text", m["s"])
	assert.Equal(t, []any{"a", "b"}, m["tags"])
	assert.Equal(t, []any{float64(1), float64(2), float64(3)}, m["nums"])
	assert.Equal(t, "\x01\x02", m["raw"])
	assert.Equal(t, "ab", m["hex"])
	assert.Equal(t, "2024-01-02", m["t"])
	assert.Equal(t, 1.5, m["dur"])
	assert.Equal(t, "192.0.2.1", m["ip"])
	assert.Equal(t, "aa:bb:cc:dd:ee:ff", m["mac"])
	assert.Equal(t, map[string]any{"k": "v"}, m["any"])
}

func TestLogger_JSONStringEscaping(t *testing.T) {
	buf := &bytes.Buffer{}
	l := newJSONLogger(buf)

	input := "a\"b\\c\nd\te\x01中文"
	l.Info().Str("q", input).Msg("esc").Done()

	m := decodeJSON(t, buf)
	assert.Equal(t, input, m["q"])
}

func TestLogger_LevelFiltering(t *testing.T) {
	buf := &bytes.Buffer{}
	l := New(
		WithLevel(level.Warn),
		WithConsolePrint(false),
		AppendsEncoderWriters(JsonEnc, buf),
	)

	l.Debug().Msg("debug-marker").Done()
	l.Info().Msg("info-marker").Done()
	l.Warn().Msg("warn-marker").Done()
	l.Error().Msg("error-marker").Done()

	out := buf.String()
	assert.Contains(t, out, "warn-marker")
	assert.Contains(t, out, "error-marker")
	assert.NotContains(t, out, "debug-marker")
	assert.NotContains(t, out, "info-marker")
}

func TestLogger_LevelHookDispatch(t *testing.T) {
	var got []level.Level
	hook := LevelHook{
		DebugHook: HookFunc(func(_ Record, lv level.Level, _ string) { got = append(got, lv) }),
		InfoHook:  HookFunc(func(_ Record, lv level.Level, _ string) { got = append(got, lv) }),
		WarnHook:  HookFunc(func(_ Record, lv level.Level, _ string) { got = append(got, lv) }),
		ErrorHook: HookFunc(func(_ Record, lv level.Level, _ string) { got = append(got, lv) }),
	}

	buf := &bytes.Buffer{}
	l := New(
		WithDefault(),
		WithConsolePrint(false),
		AppendsEncoderWriters(JsonEnc, buf),
		AppendsHooks(hook),
	)

	l.Debug().Msg("d").Done()
	l.Info().Msg("i").Done()
	l.Warn().Msg("w").Done()
	l.Error().Msg("e").Done()

	assert.ElementsMatch(t, []level.Level{level.Debug, level.Info, level.Warn, level.Error}, got)
}

func TestLogger_MultiWriterOutput(t *testing.T) {
	buf1, buf2 := &bytes.Buffer{}, &bytes.Buffer{}
	l := New(
		WithDefault(),
		WithConsolePrint(false),
		AppendsEncoderWriters(JsonEnc, buf1, buf2),
	)

	l.Info().Str("k", "v").Msg("multi").Done()

	for _, buf := range []*bytes.Buffer{buf1, buf2} {
		m := decodeJSON(t, buf)
		assert.Equal(t, "multi", m[MsgFieldName])
		assert.Equal(t, "v", m["k"])
	}
}

func TestLogger_TextOutput(t *testing.T) {
	buf := &bytes.Buffer{}
	l := New(
		WithDefault(),
		WithConsolePrint(false),
		AppendsEncoderWriters(TextEnc, buf),
	)

	l.Info().Str("key", "val").Msg("hello").Done()

	out := buf.String()
	assert.Contains(t, out, "hello")
	assert.Contains(t, out, "key=val")
	assert.Contains(t, out, "INFO")
}

func TestLogger_ErrFieldAndStack(t *testing.T) {
	buf := &bytes.Buffer{}
	l := New(
		WithDefault(),
		WithStack(true),
		WithErrorStackMarshalFunc(func(err error) any { return "stack:boom" }),
		WithConsolePrint(false),
		AppendsEncoderWriters(JsonEnc, buf),
	)

	l.Error().Err(errors.New("boom")).Msg("fail").Done()

	m := decodeJSON(t, buf)
	assert.Equal(t, "boom", m[ErrFieldName])
	assert.Equal(t, "stack:boom", m[ErrStackFieldName])
}

func TestLogger_LabelField(t *testing.T) {
	buf := &bytes.Buffer{}
	l := New(
		WithDefault(),
		WithLabels("svc", "api"),
		WithConsolePrint(false),
		AppendsEncoderWriters(JsonEnc, buf),
	)

	l.Info().Msg("m").Done()

	m := decodeJSON(t, buf)
	assert.Equal(t, "svc|api", m[MetaLabelFieldName])
}

func TestLogger_UseIntDur(t *testing.T) {
	buf := &bytes.Buffer{}
	l := newJSONLogger(buf)

	l.Info().UseIntDur().Dur("latency", time.Millisecond, 1500*time.Millisecond).Msg("m").Done()

	m := decodeJSON(t, buf)
	assert.Equal(t, float64(1500), m["latency"])
}

func TestLogger_RecordReuseClearsPreviousFields(t *testing.T) {
	buf := &bytes.Buffer{}
	l := newJSONLogger(buf)

	l.Info().Str("first", "one").Msg("m1").Done()
	buf.Reset()
	l.Info().Msg("m2").Done()

	m := decodeJSON(t, buf)
	assert.NotContains(t, m, "first")
	assert.Equal(t, "m2", m[MsgFieldName])
}

func TestLogger_DiscardSuppressesOutput(t *testing.T) {
	buf := &bytes.Buffer{}
	l := newJSONLogger(buf)

	l.Info().Str("k", "v").Discard().Msg("should-not-appear").Done()

	assert.Empty(t, buf.String(), "Discard() should suppress output")
}

func TestLogger_ConsoleOutput(t *testing.T) {
	r, w, err := os.Pipe()
	require.NoError(t, err)
	old := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = old }()

	l := New(WithDefault(), WithConsolePrint(true), WithRainbowConsole(false))
	l.Info().Str("key", "val").Msg("console").Done()

	require.NoError(t, w.Close())
	var out bytes.Buffer
	_, err = io.Copy(&out, r)
	require.NoError(t, err)
	require.NoError(t, r.Close())

	assert.Contains(t, out.String(), "console")
	assert.Contains(t, out.String(), "key=val")
}
