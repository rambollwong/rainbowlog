//go:build !race

package log

import (
	"testing"

	"github.com/rambollwong/rainbowlog/level"
	"github.com/stretchr/testify/assert"
)

// TestLogger_ZeroAllocation verifies that the logging hot path performs no heap
// allocations once the pools are warm. Caller metadata is excluded because
// constructing the caller string inherently allocates; zero allocation holds for
// loggers without caller meta keys.
// TestLogger_ZeroAllocation 验证在池预热后，日志热路径不产生堆分配。caller 元数据
// 除外，因为构造 caller 字符串本身会分配；使用不带 caller meta key 的 logger 时零分配成立。
func TestLogger_ZeroAllocation(t *testing.T) {
	for _, tc := range []struct {
		name string
		enc  Encoder
	}{
		{"json", JsonEnc},
		{"text", TextEnc},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := New(
				WithLevel(level.Info),
				WithConsolePrint(false),
				AppendsEncoderWriters(tc.enc, &nullWriter{}),
			)
			// Warm up the pools so the measurement runs in steady state.
			// 预热对象池，使测量处于稳态。
			for i := 0; i < 100; i++ {
				l.Info().Str("k", "v").Int("n", 1).Msg("m").Done()
			}

			allocs := testing.AllocsPerRun(1000, func() {
				l.Info().Str("k", "v").Int("n", 1).Msg("m").Done()
			})
			assert.Zero(t, allocs, "logging hot path should perform zero allocations")
		})
	}
}

// TestLongCallerMarshalFunc_ZeroAllocation verifies that LongCallerMarshalFunc
// performs no allocations once the (file, line) result is cached.
// TestLongCallerMarshalFunc_ZeroAllocation 验证 LongCallerMarshalFunc 在 (file, line) 结果被缓存后不再产生分配。
func TestLongCallerMarshalFunc_ZeroAllocation(t *testing.T) {
	// Warm up the cache.
	// 预热缓存。
	_ = LongCallerMarshalFunc("file.go", 42)

	allocs := testing.AllocsPerRun(1000, func() {
		_ = LongCallerMarshalFunc("file.go", 42)
	})
	assert.Zero(t, allocs, "cached LongCallerMarshalFunc should perform zero allocations")
}

// TestGlobalLevelFieldMarshalFunc_ZeroAllocation verifies that the default level
// marshal function performs no allocations thanks to the precomputed level cache.
// TestGlobalLevelFieldMarshalFunc_ZeroAllocation 验证默认级别 marshal 函数借助预计算的级别缓存不产生分配。
func TestGlobalLevelFieldMarshalFunc_ZeroAllocation(t *testing.T) {
	// Warm up.
	// 预热。
	_ = GlobalLevelFieldMarshalFunc(level.Info)

	allocs := testing.AllocsPerRun(1000, func() {
		_ = GlobalLevelFieldMarshalFunc(level.Info)
	})
	assert.Zero(t, allocs, "cached GlobalLevelFieldMarshalFunc should perform zero allocations")
}
