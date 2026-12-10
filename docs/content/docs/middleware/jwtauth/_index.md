---
title: JWT Auth
weight: 4
---

The JWT auth backends implement the zerohttp JWT middleware's `Store`,
including validation, signing, and revocation. Each backend is a separate
module under `middleware/jwtauth/<library>`.

{{< cards >}}
  {{< card link="jwx" title="JWX" icon="key" >}}
{{< /cards >}}

The older `middleware/jwtauth` module is deprecated and forwards to this module
for compatibility.
