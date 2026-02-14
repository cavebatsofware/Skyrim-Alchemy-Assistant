package savefile

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"

	"github.com/pierrec/lz4/v4"
)

// readCompressedData reads the uncompressedLen/compressedLen fields and the
// compressed payload, then decompresses based on the compression type.
func readCompressedData(r *Reader, compressionType uint16) ([]byte, error) {
	if compressionType == 0 {
		// No compression — rest of file is the data.
		remaining := r.r.Len()
		data := r.Bytes(remaining)
		if r.Err() != nil {
			return nil, fmt.Errorf("read uncompressed data: %w", r.Err())
		}
		return data, nil
	}

	uncompressedLen := r.Uint32()
	compressedLen := r.Uint32()
	if r.Err() != nil {
		return nil, fmt.Errorf("read compression lengths: %w", r.Err())
	}

	compressed := r.Bytes(int(compressedLen))
	if r.Err() != nil {
		return nil, fmt.Errorf("read compressed data: %w", r.Err())
	}

	return decompress(compressionType, compressed, uncompressedLen)
}

func decompress(compType uint16, compressed []byte, uncompressedLen uint32) ([]byte, error) {
	switch compType {
	case 1: // zlib
		zr, err := zlib.NewReader(bytes.NewReader(compressed))
		if err != nil {
			return nil, fmt.Errorf("zlib init: %w", err)
		}
		defer zr.Close()
		data, err := io.ReadAll(zr)
		if err != nil {
			return nil, fmt.Errorf("zlib decompress: %w", err)
		}
		return data, nil

	case 2: // LZ4 block format
		dst := make([]byte, uncompressedLen)
		n, err := lz4.UncompressBlock(compressed, dst)
		if err != nil {
			return nil, fmt.Errorf("lz4 decompress: %w", err)
		}
		return dst[:n], nil

	default:
		return nil, fmt.Errorf("unknown compression type: %d", compType)
	}
}
