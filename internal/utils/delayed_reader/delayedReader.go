package delayedreader

import (
	"io"
	"sync"
	"time"
)

type DelayedReader struct {
	Reader io.Reader
	Delay  time.Duration
	once   sync.Once
}

// Reader с задержкой.
func (d *DelayedReader) Read(p []byte) (n int, err error) {
	d.once.Do(func() {
		time.Sleep(d.Delay)
	})
	return d.Reader.Read(p)
}
