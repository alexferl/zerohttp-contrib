---
title: Cache
weight: 1
---

The cache backends implement the zerohttp cache middleware's `Store`, keeping
cached responses shared across server instances. Each backend is a separate
module under `middleware/cache/<backend>`.

{{< cards >}}
  {{< card link="redis" title="Redis" icon="server" >}}
{{< /cards >}}

The older `middleware/cache` module is deprecated and forwards to this module
for compatibility.
