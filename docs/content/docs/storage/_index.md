---
title: Storage
weight: 6
---

The storage backends implement zerohttp's `storage.Storage` interface, plus the
optional `Locker` and `Inspector` interfaces that middleware use for distributed
coordination. Each backend is a separate module under `storage/<backend>`.

{{< cards >}}
  {{< card link="redis" title="Redis" icon="server" >}}
{{< /cards >}}

The older `storage` module is deprecated and forwards to this module for
compatibility.
