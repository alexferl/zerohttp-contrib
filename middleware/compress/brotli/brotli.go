package compress

import (
	"io"

	"github.com/alexferl/zerohttp/middleware/compress"
	"github.com/andybalholm/brotli"
)

// Encoder implements the core compression middleware's Encoder interface for
// Brotli. Brotli typically provides 20-26% better compression than gzip.
type Encoder struct {
	level int
}

// Encode wraps the provided io.Writer with Brotli compression.
// Uses the encoder's configured level.
func (e Encoder) Encode(w io.Writer, _ int) io.Writer {
	return brotli.NewWriterLevel(w, e.level)
}

// Encoding returns the Content-Encoding header value for Brotli.
func (e Encoder) Encoding() string {
	return "br"
}

// Provider implements the core compression middleware's Provider interface
// for Brotli. Import this module as brotlicompress to distinguish it from the
// core package:
//
//	app.Use(zcompress.New(zcompress.Config{
//	    Algorithms: []zcompress.Algorithm{"br", zcompress.Gzip},
//	    Providers:  []zcompress.Provider{brotlicompress.Provider{}},
//	}))
//
// To specify a custom compression level:
//
//	app.Use(zcompress.New(zcompress.Config{
//	    Algorithms: []zcompress.Algorithm{"br"},
//	    Providers: []zcompress.Provider{
//	        brotlicompress.Provider{Level: 6},
//	    },
//	}))
type Provider struct {
	// Level is the Brotli compression level to use.
	// If zero, uses level 4.
	// Valid values: 1 (fastest) to 11 (brotli.BestCompression).
	// brotli.BestSpeed (0) cannot be selected because zero means the default.
	Level int
}

// GetEncoder returns an Encoder for "br" encoding.
func (p Provider) GetEncoder(encoding string) compress.Encoder {
	if encoding == "br" {
		level := p.Level
		if level == 0 {
			level = 4
		}
		return Encoder{level: level}
	}
	return nil
}
