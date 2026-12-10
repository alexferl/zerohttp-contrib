package compress

import (
	"io"

	"github.com/alexferl/zerohttp/middleware/compress"
	"github.com/klauspost/compress/zstd"
)

// Encoder implements the core compression middleware's Encoder interface for
// Zstd. Zstd provides excellent compression ratios with very fast
// decompression.
type Encoder struct {
	level zstd.EncoderLevel
}

// Encode wraps the provided io.Writer with Zstd compression.
// Uses the encoder's configured level.
func (e Encoder) Encode(w io.Writer, _ int) io.Writer {
	encoder, err := zstd.NewWriter(w, zstd.WithEncoderLevel(e.level))
	if err != nil {
		// Fall back to default on error
		encoder, _ = zstd.NewWriter(w)
	}
	return encoder
}

// Encoding returns the Content-Encoding header value for Zstd.
func (e Encoder) Encoding() string {
	return "zstd"
}

// Provider implements the core compression middleware's Provider interface
// for Zstd. Import this module as zstdcompress to distinguish it from the
// core package:
//
//	app.Use(zcompress.New(zcompress.Config{
//	    Algorithms: []zcompress.Algorithm{"zstd", zcompress.Gzip},
//	    Providers:  []zcompress.Provider{zstdcompress.Provider{}},
//	}))
//
// To specify a custom compression level:
//
//	app.Use(zcompress.New(zcompress.Config{
//	    Algorithms: []zcompress.Algorithm{"zstd"},
//	    Providers: []zcompress.Provider{
//	        zstdcompress.Provider{Level: zstd.SpeedBestCompression},
//	    },
//	}))
type Provider struct {
	// Level is the zstd compression level to use.
	// If zero, uses zstd.SpeedDefault.
	// Valid values: zstd.SpeedFastest, zstd.SpeedDefault,
	// zstd.SpeedBetterCompression, zstd.SpeedBestCompression. Other
	// zstd.EncoderLevel values are rejected by the encoder.
	Level zstd.EncoderLevel
}

// GetEncoder returns an Encoder for "zstd" encoding.
func (p Provider) GetEncoder(encoding string) compress.Encoder {
	if encoding == "zstd" {
		level := p.Level
		if level == 0 {
			level = zstd.SpeedDefault
		}
		return Encoder{level: level}
	}
	return nil
}
