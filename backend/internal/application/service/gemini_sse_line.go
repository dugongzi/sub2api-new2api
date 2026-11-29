package service

import (
	"bufio"
	"bytes"
	"io"
	"unsafe"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
)

type boundedSSELineReader struct {
	reader      *bufio.Reader
	maxLineSize int
	limits      *sseEventLimits
}

func newBoundedSSELineReader(reader io.Reader, cfg *config.Config) *boundedSSELineReader {
	maxLineSize := defaultMaxLineSize
	if cfg != nil && cfg.Gateway.MaxLineSize > 0 {
		maxLineSize = cfg.Gateway.MaxLineSize
	}
	return &boundedSSELineReader{reader: bufio.NewReader(reader), maxLineSize: maxLineSize, limits: newSSEEventLimits(cfg, maxLineSize)}
}

func (r *boundedSSELineReader) ReadLine() ([]byte, error) {
	var line []byte
	for {
		part, err := r.reader.ReadSlice('\n')
		if len(part) > r.maxLineSize-len(line) || (len(bytes.TrimRight(part, "\r\n")) != 0 || len(line) != 0) && int64(len(line)+len(part)) > r.limits.maxBytes-r.limits.bytes {
			return nil, r.limits.exceeded()
		}
		line = append(line, part...)
		if err == bufio.ErrBufferFull {
			continue
		}
		if len(line) > 0 {
			if limitErr := r.limits.observe(line, len(line)); limitErr != nil {
				return nil, limitErr
			}
		}
		return line, err
	}
}

// ReadLineString is ReadLine for callers that keep the line as a string.
// ReadLine returns a fresh allocation that nothing else retains, so the line is
// handed over without a second copy.
func (r *boundedSSELineReader) ReadLineString() (string, error) {
	line, err := r.ReadLine()
	return unsafe.String(unsafe.SliceData(line), len(line)), err
}
