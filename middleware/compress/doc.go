// Package compress provides the legacy combined Brotli and Zstd providers for
// the zerohttp compression middleware.
//
// Deprecated: use the middleware/compress/brotli and middleware/compress/zstd
// modules instead. This package forwards to them and is retained for
// compatibility.
package compress

// TODO(v2): remove this forwarding shim once the legacy import path is retired.
