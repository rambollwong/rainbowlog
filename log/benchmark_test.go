//go:build !race

package log

import (
	"bytes"
	"os"
	"testing"

	"github.com/rambollwong/rainbowlog/level"
)

// benchLogLine writes a representative request log line.
// benchLogLine 写入一条有代表性的请求日志。
func benchLogLine(l *Logger) {
	l.Info().
		Str("method", "GET").
		Str("path", "/api/users").
		Int("status", 200).
		Msg("request").
		Done()
}

func BenchmarkLogger_JSON(b *testing.B) {
	l := New(WithLevel(level.Info), WithConsolePrint(false), AppendsEncoderWriters(JsonEnc, &nullWriter{}))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchLogLine(l)
	}
}

func BenchmarkLogger_Text(b *testing.B) {
	l := New(WithLevel(level.Info), WithConsolePrint(false), AppendsEncoderWriters(TextEnc, &nullWriter{}))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchLogLine(l)
	}
}

func BenchmarkLogger_JSONWithCaller(b *testing.B) {
	l := New(WithDefault(), WithConsolePrint(false), AppendsEncoderWriters(JsonEnc, &nullWriter{}))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchLogLine(l)
	}
}

func BenchmarkLogger_JSONManyFields(b *testing.B) {
	l := New(WithLevel(level.Info), WithConsolePrint(false), AppendsEncoderWriters(JsonEnc, &nullWriter{}))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.Info().
			Str("a", "1").Str("b", "2").Str("c", "3").Str("d", "4").Str("e", "5").
			Int("f", 6).Int("g", 7).Int("h", 8).Int("i", 9).Int("j", 10).
			Msg("many").
			Done()
	}
}

func BenchmarkLogger_JSONParallel(b *testing.B) {
	l := New(WithLevel(level.Info), WithConsolePrint(false), AppendsEncoderWriters(JsonEnc, &nullWriter{}))
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			benchLogLine(l)
		}
	})
}

func BenchmarkLogger_FileWrite(b *testing.B) {
	// Measure the byte size of one log line to report throughput.
	// 测量单条日志的字节数，用于报告吞吐量。
	var probe bytes.Buffer
	pl := New(WithLevel(level.Info), WithConsolePrint(false), AppendsEncoderWriters(JsonEnc, &probe))
	benchLogLine(pl)
	b.SetBytes(int64(probe.Len()))

	f, err := os.CreateTemp(b.TempDir(), "rainbowlog-bench-*.log")
	if err != nil {
		b.Fatal(err)
	}
	defer f.Close()

	l := New(WithLevel(level.Info), WithConsolePrint(false), AppendsEncoderWriters(JsonEnc, f))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchLogLine(l)
	}
	b.StopTimer()
	_ = l.Flush()
}

func BenchmarkLogger_FileWriteBuffered(b *testing.B) {
	var probe bytes.Buffer
	pl := New(WithLevel(level.Info), WithConsolePrint(false), AppendsEncoderWriters(JsonEnc, &probe))
	benchLogLine(pl)
	b.SetBytes(int64(probe.Len()))

	f, err := os.CreateTemp(b.TempDir(), "rainbowlog-bench-*.log")
	if err != nil {
		b.Fatal(err)
	}
	defer f.Close()

	bw := NewBufferedWriter(f, 4096)
	l := New(WithLevel(level.Info), WithConsolePrint(false), AppendsEncoderWriters(JsonEnc, bw))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchLogLine(l)
	}
	b.StopTimer()
	_ = l.Flush()
	_ = bw.Close()
}
