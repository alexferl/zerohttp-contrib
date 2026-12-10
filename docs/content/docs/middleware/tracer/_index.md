---
title: Tracer
weight: 6
---

The tracer backends implement zerohttp's tracer interface. Each backend is a
separate module under `middleware/tracer/<library>`.

{{< cards >}}
  {{< card link="otel" title="OpenTelemetry" icon="chart-bar" >}}
{{< /cards >}}

The older `middleware/tracer` module is deprecated and forwards to this module
for compatibility.
