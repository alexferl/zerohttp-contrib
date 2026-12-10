---
title: Compression
weight: 2
---

The compression backends add Brotli and Zstd codecs to the zerohttp
compression middleware. Gzip and Deflate remain in the core. Each backend is a
separate module under `middleware/compress/<codec>`, so an application only
pulls the codec dependency it uses.

{{< cards >}}
  {{< card link="brotli" title="Brotli" icon="cube" >}}
  {{< card link="zstd" title="Zstd" icon="cube" >}}
{{< /cards >}}

The older `middleware/compress` module provides both providers from a single
module and keeps its `BrotliProvider` and `ZstdProvider` API for compatibility.
