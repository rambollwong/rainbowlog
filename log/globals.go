package log

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rambollwong/rainbowlog/level"
)

type (
	LevelFieldMarshalFunc func(level.Level) string
	CallerMarshalFunc     func(file string, line int) string
	ErrorMarshalFunc      func(err error) string
	ErrorStackMarshalFunc func(err error) any
	EncoderParseFunc      func(encoder string) Encoder
)

///////////////////
/// Time Format ///
///////////////////

const (
	// TimeFormatUnix defines a time format that makes time fields to be
	// serialized as Unix timestamp integers.
	TimeFormatUnix = "UNIX"

	// TimeFormatUnixMs defines a time format that makes time fields to be
	// serialized as Unix timestamp integers in milliseconds.
	TimeFormatUnixMs = "UNIXMS"

	// TimeFormatUnixMicro defines a time format that makes time fields to be
	// serialized as Unix timestamp integers in microseconds.
	TimeFormatUnixMicro = "UNIXMICRO"

	// TimeFormatUnixNano defines a time format that makes time fields to be
	// serialized as Unix timestamp integers in nanoseconds.
	TimeFormatUnixNano = "UNIXNANO"
)

/////////////////////
/// Global params ///
/////////////////////

var (
	// MsgFieldName is the field name for core message.
	MsgFieldName = "message"
	// ErrFieldName is the field name for err.
	ErrFieldName = "error"
	// ErrStackFieldName is the field name for err stack.
	ErrStackFieldName = "stack"

	MetaTimeFieldName   = "_TIME_"
	MetaCallerFieldName = "_CALLER_"
	MetaLevelFieldName  = "_LEVEL_"
	MetaLabelFieldName  = "_LABEL_"

	// extra meta keys field name for console printing color.

	metaEndFieldName                     = "_END_"
	metaKeysColorLevelDebugFieldName     = MetaLevelFieldName + "_DEBUG"
	metaKeysColorLevelInfoFieldName      = MetaLevelFieldName + "_INFO"
	metaKeysColorLevelWarnFieldName      = MetaLevelFieldName + "_WARN"
	metaKeysColorLevelErrorFieldName     = MetaLevelFieldName + "_ERROR"
	metaKeysColorLevelFatalFieldName     = MetaLevelFieldName + "_FATAL"
	metaKeysColorLevelPanicFieldName     = MetaLevelFieldName + "_PANIC"
	metaKeysColorLevelTraceFieldName     = MetaLevelFieldName + "_TRACE"
	metaKeysColorLevelDebugLineFieldName = MetaLevelFieldName + "_DEBUG_LINE"
	metaKeysColorLevelInfoLineFieldName  = MetaLevelFieldName + "_INFO_LINE"
	metaKeysColorLevelWarnLineFieldName  = MetaLevelFieldName + "_WARN_LINE"
	metaKeysColorLevelErrorLineFieldName = MetaLevelFieldName + "_ERROR_LINE"
	metaKeysColorLevelFatalLineFieldName = MetaLevelFieldName + "_FATAL_LINE"
	metaKeysColorLevelPanicLineFieldName = MetaLevelFieldName + "_PANIC_LINE"
	metaKeysColorLevelTraceLineFieldName = MetaLevelFieldName + "_TRACE_LINE"

	keysColorName = "___"

	GlobalDurationValueUseInt = false

	DefaultStack = false

	// ErrorHandler will be called whenever some error threw when logger working.
	// If not set, the error will be printed on the stderr.
	// This handler must be thread safe and non-blocking.
	ErrorHandler = func(err error) {
		fmt.Fprintf(os.Stderr, "rainbowlog: error found: %v\n", err)
	}

	GlobalTimeFormat = "2006-01-02 15:04:05.000"

	GlobalLevelFieldMarshalFunc LevelFieldMarshalFunc = func(l level.Level) string {
		if s := levelUpperCache[uint8(l)]; s != "" {
			return s
		}
		return strings.ToUpper(l.String())
	}

	innerCallerSkipFrameCount = 3

	// CallerSkipFrameCount is the number of stack frames to skip to find the caller.
	CallerSkipFrameCount = 0

	// GlobalCallerMarshalFunc allows customization of global caller marshaling.
	GlobalCallerMarshalFunc CallerMarshalFunc = LongCallerMarshalFunc

	// GlobalErrorMarshalFunc allows customization of global error marshaling.
	GlobalErrorMarshalFunc ErrorMarshalFunc = func(err error) string {
		if err == nil {
			return ""
		}
		return err.Error()
	}

	// GlobalErrorStackMarshalFunc extract the stack from err if any.
	GlobalErrorStackMarshalFunc ErrorStackMarshalFunc = func(err error) any {
		return nil
	}

	TimestampFunc = func() time.Time {
		return time.Now()
	}

	GlobalEncoderParseFunc EncoderParseFunc = func(encoder string) Encoder {
		switch strings.ToLower(encoder) {
		case "json":
			return JsonEnc
		case "txt", "text":
			return TextEnc
		default:
			panic("unsupported encoder: " + encoder)
		}
	}

	shortCallerMap   = make(map[string]string) // fullCaller => shortCaller
	shortCallerMapMu sync.RWMutex

	longCallerMap   = make(map[callerKey]string) // {file, line} => "file:line"
	longCallerMapMu sync.RWMutex
)

// levelUpperCache stores the upper-cased name of every Level, precomputed so that
// GlobalLevelFieldMarshalFunc does not allocate on the hot path.
// levelUpperCache 存储每个 Level 的大写名称，预计算以使 GlobalLevelFieldMarshalFunc 在热路径不产生分配。
var levelUpperCache [256]string

func init() {
	for _, l := range []level.Level{
		level.Trace, level.Debug, level.Info, level.Warn,
		level.Error, level.Fatal, level.Panic, level.None, level.Disabled,
	} {
		levelUpperCache[uint8(l)] = strings.ToUpper(l.String())
	}
}

// callerKey identifies a caller cache entry by file and line.
// callerKey 通过文件和行号标识一个 caller 缓存项。
type callerKey struct {
	file string
	line int
}

// LongCallerMarshalFunc is the default caller marshal function which returns the full file path with line number.
// Results are cached per (file, line), so steady-state calls do not allocate.
// LongCallerMarshalFunc 是默认的 caller marshal 函数，返回带行号的完整文件路径。
// 结果按 (file, line) 缓存，因此稳态调用不产生分配。
func LongCallerMarshalFunc(file string, line int) string {
	key := callerKey{file: file, line: line}
	longCallerMapMu.RLock()
	s, ok := longCallerMap[key]
	longCallerMapMu.RUnlock()
	if ok {
		return s
	}
	s = file + ":" + strconv.Itoa(line)
	longCallerMapMu.Lock()
	longCallerMap[key] = s
	longCallerMapMu.Unlock()
	return s
}

// NewShortCallerMarshalFunc creates a caller marshal function that returns a shortened file path with line number.
// It truncates the file path based on the provided callerTruncationIdentifier to make it more readable.
// The shortened paths are cached in a map for better performance.
func NewShortCallerMarshalFunc(callerTruncationIdentifier string) CallerMarshalFunc {
	// Ensure the truncation identifier ends with "/"
	if !strings.HasSuffix(callerTruncationIdentifier, "/") {
		callerTruncationIdentifier += "/"
	}

	return func(file string, line int) string {
		// Try to get the shortened caller from cache first
		shortCallerMapMu.RLock()
		short, ok := shortCallerMap[file]
		shortCallerMapMu.RUnlock()
		if ok {
			return short + ":" + strconv.Itoa(line)
		}

		// Find the truncation index and create shortened file path
		_, after, ok0 := strings.Cut(file, callerTruncationIdentifier)
		if !ok0 {
			// If identifier not found, use only the file name
			short = file[strings.LastIndex(file, "/")+1:]
		} else {
			// If identifier found, truncate the path from that point
			short = after
		}

		// Store the shortened caller in cache
		shortCallerMapMu.Lock()
		_, ok = shortCallerMap[file]
		if !ok {
			shortCallerMap[file] = short
		}
		shortCallerMapMu.Unlock()

		return short + ":" + strconv.Itoa(line)
	}
}

//////////////
/// Colors ///
//////////////

const (
	ColorBold          = 1
	ColorUnderline     = 4
	ColorStrikeThrough = 9
	ColorUnderlineBold = 21
)

const (
	ColorBlack = iota + 30
	ColorRed
	ColorGreen
	ColorYellow
	ColorBlue
	ColorMagenta
	ColorCyan
	ColorPale
)

const (
	ColorBgBlack = iota + 40
	ColorBgRed
	ColorBgGreen
	ColorBgYellow
	ColorBgBlue
	ColorBgMagenta
	ColorBgCyan
	ColorBgPale
)

const (
	ColorHlBlack = iota + 90
	ColorHlRed
	ColorHlGreen
	ColorHlYellow
	ColorHlBlue
	ColorHlMagenta
	ColorHlCyan
	ColorHlPale
)

const (
	ColorHlBgBlack = iota + 100
	ColorHlBgRed
	ColorHlBgGreen
	ColorHlBgYellow
	ColorHlBgBlue
	ColorHlBgMagenta
	ColorHlBgCyan
	ColorHlBgPale
)

/////////////////////////////
/// Default logger params ///
/////////////////////////////

const (
	DefaultLevel        = level.Debug
	DefaultLabel        = ""
	DefaultConsolePrint = false
	DefaultConsoleColor = true
)

func defaultMetaKeys() *metaKeys {
	return &metaKeys{
		keys: []string{MetaTimeFieldName, MetaLevelFieldName, MetaLabelFieldName, MetaCallerFieldName, MsgFieldName},
		consoleColors: map[string][]int{
			MetaTimeFieldName:   {ColorPale},
			MetaLevelFieldName:  {},
			MetaLabelFieldName:  {ColorHlMagenta},
			MetaCallerFieldName: {ColorCyan},
			MsgFieldName:        {ColorHlBlue},
			ErrFieldName:        {ColorRed},

			metaKeysColorLevelDebugFieldName: {ColorMagenta},
			metaKeysColorLevelInfoFieldName:  {ColorGreen},
			metaKeysColorLevelWarnFieldName:  {ColorYellow},
			metaKeysColorLevelErrorFieldName: {ColorHlRed, ColorBold},
			metaKeysColorLevelFatalFieldName: {ColorHlRed, ColorBold},
			metaKeysColorLevelPanicFieldName: {ColorHlRed, ColorBold},
			metaKeysColorLevelTraceFieldName: {ColorHlMagenta},

			metaKeysColorLevelDebugLineFieldName: {ColorBgMagenta},
			metaKeysColorLevelInfoLineFieldName:  {ColorBgGreen},
			metaKeysColorLevelWarnLineFieldName:  {ColorBgYellow},
			metaKeysColorLevelErrorLineFieldName: {ColorHlBgRed},
			metaKeysColorLevelFatalLineFieldName: {ColorHlBgRed},
			metaKeysColorLevelPanicLineFieldName: {ColorHlBgRed},
			metaKeysColorLevelTraceLineFieldName: {ColorHlBgMagenta},

			metaEndFieldName: {ColorHlCyan},

			keysColorName: {ColorHlGreen},
		},
	}
}
