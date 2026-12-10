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

The older `middleware/compress` module is deprecated and forwards its
`BrotliProvider` and `ZstdProvider` API to these modules for compatibility.
