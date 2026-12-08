package log

import (
	"sync"
)

const (
	// bytesPoolInitCap is the initial capacity of a pooled buffer.
	// bytesPoolInitCap 是池化缓冲区的初始容量。
	bytesPoolInitCap = 128
	// bytesPoolMaxCap is the maximum capacity kept in the pool; larger buffers are dropped.
	// bytesPoolMaxCap 是池中保留的最大容量；更大的缓冲区会被丢弃。
	bytesPoolMaxCap = 16 << 10
)

// bufferPool reuses []byte buffers on the hot path. It resets slices in place and
// returns the original *[]byte, so steady-state Get and Put do not allocate.
// bufferPool 在热路径复用 []byte 缓冲区。它原地重置 slice 并归还原始的 *[]byte，
// 因此稳态下 Get 和 Put 不产生分配。
type bufferPool struct {
	p sync.Pool
}

var bytesPool = &bufferPool{
	p: sync.Pool{
		New: func() any {
			b := make([]byte, 0, bytesPoolInitCap)
			return &b
		},
	},
}

func (bp *bufferPool) Get() *[]byte {
	return bp.p.Get().(*[]byte)
}

func (bp *bufferPool) Put(bz *[]byte) {
	if bz == nil || cap(*bz) > bytesPoolMaxCap {
		return
	}
	*bz = (*bz)[:0]
	bp.p.Put(bz)
}

type NewRecordFunc func() Record

type recordPool struct {
	pool *sync.Pool
}

func newRecordPool(newFunc NewRecordFunc) *recordPool {
	return &recordPool{
		pool: &sync.Pool{
			New: func() any {
				return newFunc()
			},
		},
	}
}

func (p *recordPool) Get() Record {
	return p.pool.Get().(Record)
}

func (p *recordPool) Put(r Record) {
	r.Reset()
	p.pool.Put(r)
}
