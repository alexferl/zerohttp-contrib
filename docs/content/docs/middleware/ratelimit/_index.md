---
title: Rate limiting
weight: 5
---

The rate-limit backends implement the zerohttp rate-limit middleware's `Store`,
sharing limits across server instances. Each backend is a separate module under
`middleware/ratelimit/<backend>`.

{{< cards >}}
  {{< card link="redis" title="Redis" icon="server" >}}
{{< /cards >}}

The older `middleware/ratelimit` module remains available with its
`NewRedisStore` API for compatibility.
