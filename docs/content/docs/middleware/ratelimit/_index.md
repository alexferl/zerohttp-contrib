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

The older `middleware/ratelimit` module is deprecated and forwards to this
module for compatibility.
