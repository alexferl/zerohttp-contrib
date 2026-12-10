---
title: Idempotency
weight: 3
---

The idempotency backends implement the zerohttp idempotency middleware's store
and distributed locker, so concurrent requests with the same idempotency key
wait for the in-flight request instead of processing twice. Each backend is a
separate module under `middleware/idempotency/<backend>`.

{{< cards >}}
  {{< card link="redis" title="Redis" icon="server" >}}
{{< /cards >}}

The older `middleware/idempotency` module remains available with its
`NewRedisStore` API for compatibility.
