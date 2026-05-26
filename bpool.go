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

package bpool

type Pool struct {
	N int // Max Number of Buffer present at a time
	S int // Size of buffer

	ch chan []byte // pool
}

// Creates a new buffer pool, with N buffers and Size s
func New(n int, s int) *Pool {
	return &Pool{
		N: n,
		S: s,

		ch: make(chan []byte, n),
	}
}

// returns a buffer from the pool other wise creates a new buffer
func (p *Pool) Get() []byte {
	select {
	case buf := <-p.ch:
		return buf
	default:
		return make([]byte, p.S)
	}
}

// tries to put buffer in pool, if pool is full it will discard it
func (p *Pool) Put(b []byte) {
	select {
	case p.ch <- b:
	default: // discard the buffer
	}
}
