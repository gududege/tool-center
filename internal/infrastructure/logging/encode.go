package logging

import (
	"encoding/base64"
	"fmt"

	"github.com/klauspost/compress/zstd"
)

// EncodingZstdBase64 marks a stream stored as base64(zstd).
const EncodingZstdBase64 = "zstd+base64"

// zstdLevel is the compression level used for oversized output streams.
const zstdLevel = 12

// EncodedStream is the result of encoding one stdout or stderr stream.
type EncodedStream struct {
	// Plain holds the text when the stream fits the threshold.
	Plain string
	// Data holds the base64(zstd) payload when the stream is above the threshold.
	Data string
	// Encoding is EncodingZstdBase64 when Data is set, empty otherwise.
	Encoding string
	// Truncated reports that the stream exceeded the inline cap and only its tail is stored.
	Truncated bool
	// RawBytes and EncodedBytes are diagnostic sizes.
	RawBytes     int
	EncodedBytes int
}

// EncodeStream stores a stream as plain text when it is at most thresholdBytes, otherwise as
// base64(zstd). A payload that would exceed maxInlineBytes is cut to its tail until it fits; the
// cut stream is marked truncated.
func EncodeStream(raw []byte, thresholdBytes, maxInlineBytes int) (EncodedStream, error) {
	if thresholdBytes < 0 {
		thresholdBytes = 0
	}
	if maxInlineBytes <= 0 {
		maxInlineBytes = 1
	}
	if len(raw) <= thresholdBytes {
		return EncodedStream{Plain: string(raw), RawBytes: len(raw)}, nil
	}

	writer, err := newZstdWriter()
	if err != nil {
		return EncodedStream{}, err
	}
	defer writer.Close()

	data := encodeBase64(writer, raw)
	if len(data) <= maxInlineBytes {
		return EncodedStream{
			Data:         data,
			Encoding:     EncodingZstdBase64,
			RawBytes:     len(raw),
			EncodedBytes: len(data),
		}, nil
	}

	// Too large even compressed: keep the tail (errors usually end the output) and shrink until
	// the encoded payload fits.
	cut := 0
	for attempt := 0; attempt < 64; attempt++ {
		tail := raw[cut:]
		if len(tail) == 0 {
			break
		}
		encoded := encodeBase64(writer, tail)
		if len(encoded) <= maxInlineBytes {
			return EncodedStream{
				Data:         encoded,
				Encoding:     EncodingZstdBase64,
				Truncated:    true,
				RawBytes:     len(raw),
				EncodedBytes: len(encoded),
			}, nil
		}

		if len(tail) <= 1 {
			break
		}
		ratio := float64(maxInlineBytes) / float64(len(encoded))
		newLen := int(float64(len(tail)) * ratio * 0.95)
		if newLen < 1 {
			newLen = 1
		}
		if newLen >= len(tail) {
			newLen = len(tail) / 2
		}
		cut = len(raw) - newLen
	}

	return EncodedStream{
		Encoding:     EncodingZstdBase64,
		Truncated:    true,
		RawBytes:     len(raw),
		EncodedBytes: 0,
	}, nil
}

// DecodeStream reverses EncodeStream's compressed form.
func DecodeStream(data string) ([]byte, error) {
	compressed, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil, fmt.Errorf("decode base64 output: %w", err)
	}
	reader, err := zstd.NewReader(nil)
	if err != nil {
		return nil, fmt.Errorf("create zstd reader: %w", err)
	}
	defer reader.Close()

	raw, err := reader.DecodeAll(compressed, nil)
	if err != nil {
		return nil, fmt.Errorf("decompress output: %w", err)
	}
	return raw, nil
}

func newZstdWriter() (*zstd.Encoder, error) {
	writer, err := zstd.NewWriter(nil,
		zstd.WithEncoderLevel(zstd.EncoderLevelFromZstd(zstdLevel)),
		zstd.WithEncoderConcurrency(1),
	)
	if err != nil {
		return nil, fmt.Errorf("create zstd writer: %w", err)
	}
	return writer, nil
}

func encodeBase64(writer *zstd.Encoder, raw []byte) string {
	compressed := writer.EncodeAll(raw, nil)
	return base64.StdEncoding.EncodeToString(compressed)
}
