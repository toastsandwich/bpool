// MIT License

// Copyright (c) [2026] [toastsandwich]

// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:

// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.

// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package bpool_test

import (
	"strconv"
	"testing"

	"github.com/toastsandwich/bpool"
)

func TestPool_GetBuffer(t *testing.T) {
	tests := []struct {
		name string
		n    int
		s    int
		want []byte
	}{
		{
			name: "Small",
			n:    1,
			s:    100,
			want: make([]byte, 100),
		},
		{
			name: "Medium",
			n:    1,
			s:    10000,
			want: make([]byte, 10000),
		},
		{
			name: "Large",
			n:    1,
			s:    100000,
			want: make([]byte, 100000),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := bpool.New(tt.n, tt.s)
			got := p.Get()
			if len(got) != len(tt.want) {
				t.Errorf("buffer mismatch, len got = %v, want %v", (got), (tt.want))
			}
			p.Put(got)
		})
	}
}

func BenchmarkGet(b *testing.B) {
	p := bpool.New(100, 1024)
	for b.Loop() {
		buf := p.Get()
		_ = buf
	}
}

func BenchmarkPut(b *testing.B) {
	p := bpool.New(100, 1024)

	// Warm up the pool
	for i := 0; i < 100; i++ {
		p.Put(p.Get())
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		buf := p.Get()
		p.Put(buf)
	}
}

func BenchmarkGetPut(b *testing.B) {
	p := bpool.New(100, 1024)
	for b.Loop() {
		buf := p.Get()
		p.Put(buf)
	}
}

func BenchmarkGetPutDifferentSizes(b *testing.B) {
	sizes := []int{64, 256, 1024, 4096, 16384}
	for _, s := range sizes {
		b.Run("Size="+strconv.Itoa(s), func(b *testing.B) {
			p := bpool.New(100, s)
			for i := 0; i < b.N; i++ {
				buf := p.Get()
				p.Put(buf)
			}
		})
	}
}

func BenchmarkParallelGetPut(b *testing.B) {
	p := bpool.New(100, 1024)
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			buf := p.Get()
			p.Put(buf)
		}
	})
}
