---
title: SSE
weight: 5
---

The SSE backends implement zerohttp's `sse.Broadcaster` and `sse.Replayer`,
delivering events to connections attached to other server instances and
replaying missed events after reconnects. Each backend is a separate module
under `sse/<backend>`.

{{< cards >}}
  {{< card link="redis" title="Redis" icon="server" >}}
{{< /cards >}}
