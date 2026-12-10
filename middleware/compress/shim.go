package compress

import (
	brotlicompress "github.com/alexferl/zerohttp-contrib/middleware/compress/brotli"
	zstdcompress "github.com/alexferl/zerohttp-contrib/middleware/compress/zstd"
)

// BrotliEncoder is the legacy name for the Brotli leaf's Encoder type.
type BrotliEncoder = brotlicompress.Encoder

// BrotliProvider is the legacy name for the Brotli leaf's Provider type.
type BrotliProvider = brotlicompress.Provider

// ZstdEncoder is the legacy name for the Zstd leaf's Encoder type.
type ZstdEncoder = zstdcompress.Encoder

// ZstdProvider is the legacy name for the Zstd leaf's Provider type.
type ZstdProvider = zstdcompress.Provider
