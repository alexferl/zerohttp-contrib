package compress

import (
	"io"

	"github.com/alexferl/zerohttp/middleware/compress"
	"github.com/andybalholm/brotli"
)

// BrotliEncoder implements compress.Encoder for Brotli compression.
// Brotli typically provides 20-26% better compression than gzip.
type BrotliEncoder struct {
	level int
}

// Encode wraps the provided io.Writer with Brotli compression.
// Uses the encoder's configured level.
func (e BrotliEncoder) Encode(w io.Writer, _ int) io.Writer {
	return brotli.NewWriterLevel(w, e.level)
}

// Encoding returns the Content-Encoding header value for Brotli.
func (e BrotliEncoder) Encoding() string {
	return "br"
}

// BrotliProvider implements compress.Provider for Brotli.
// Use this with zcompress.New to enable Brotli compression:
//
//	app.Use(zcompress.New(zcompress.Config{
//	    Algorithms: []zcompress.Algorithm{"br", zcompress.Gzip},
//	    Providers:  []zcompress.Provider{compress.BrotliProvider{}},
//	}))
//
// To specify a custom compression level:
//
//	app.Use(zcompress.New(zcompress.Config{
//	    Algorithms: []zcompress.Algorithm{"br"},
//	    Providers: []zcompress.Provider{
//	        compress.BrotliProvider{Level: 6},
//	    },
//	}))
type BrotliProvider struct {
	// Level is the Brotli compression level to use.
	// If zero, uses level 4.
	// Valid values: 1 (fastest) to 11 (brotli.BestCompression).
	// brotli.BestSpeed (0) cannot be selected because zero means the default.
	Level int
}

// GetEncoder returns a BrotliEncoder for "br" encoding.
func (p BrotliProvider) GetEncoder(encoding string) compress.Encoder {
	if encoding == "br" {
		level := p.Level
		if level == 0 {
			level = 4
		}
		return BrotliEncoder{level: level}
	}
	return nil
}
