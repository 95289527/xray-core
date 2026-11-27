package anytls

import (
	"fmt"
	"io"

	"github.com/xtls/xray-core/common/buf"
)

func readMultiBufferExact(br *buf.BufferedReader, length int) (buf.MultiBuffer, error) {
	var mb buf.MultiBuffer
	remaining := length

	for remaining > 0 {
		b := buf.New()

		size := buf.Size
		if remaining < size {
			size = remaining
		}

		p := b.Extend(int32(size))

		if _, err := io.ReadFull(br, p); err != nil {
			b.Release()
			buf.ReleaseMulti(mb)
			return nil, err
		}

		mb = append(mb, b)
		remaining -= size
	}

	return mb, nil
}

func discardBytes(br *buf.BufferedReader, length int) error {
	remaining := length
	b := buf.New()
	defer b.Release()
	for remaining > 0 {
		size := buf.Size
		if remaining < size {
			size = remaining
		}
		b.Clear()
		p := b.Extend(int32(size))
		if _, err := io.ReadFull(br, p); err != nil {
			b.Release()
			return err
		}
		remaining -= size
	}
	return nil
}

// readText reads a text frame payload. Unlike a single buf.Extend, it must
// accept lengths above buf.Size (8192): settings / padding-scheme frames can
// exceed one buffer (fra1 crash: Extend(0x2430) -> panic "extending out of bound").
func readText(br *buf.BufferedReader, length int) (string, error) {
	if length <= 0 {
		return "", nil
	}
	// Frame length is uint16; reject anything larger as protocol abuse.
	if length > 65535 {
		return "", fmt.Errorf("anytls: text frame too large: %d", length)
	}
	raw := make([]byte, length)
	if _, err := io.ReadFull(br, raw); err != nil {
		return "", err
	}
	return string(raw), nil
}
