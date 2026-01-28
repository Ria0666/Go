//go:build !solution

package otp

import "io"

type reader struct {
	r    io.Reader
	prng io.Reader
}

type writer struct {
	w    io.Writer
	prng io.Reader
}

func (r *reader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	if n > 0 {
		key := make([]byte, n)
		_, _ = r.prng.Read(key)

		for i := 0; i < n; i++ {
			p[i] ^= key[i]
		}
	}
	return n, err
}

func (w *writer) Write(p []byte) (int, error) {
	data := make([]byte, len(p))
	copy(data, p)
	key := make([]byte, len(data))
	_, _ = w.prng.Read(key)

	for i := 0; i < len(data); i++ {
		data[i] ^= key[i]
	}

	return w.w.Write(data)
}

func NewReader(r io.Reader, prng io.Reader) io.Reader {
	return &reader{r: r, prng: prng}
}

func NewWriter(w io.Writer, prng io.Reader) io.Writer {
	return &writer{w: w, prng: prng}
}
