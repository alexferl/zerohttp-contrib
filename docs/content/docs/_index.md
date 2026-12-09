---
title: Documentation
next: config
---

zerohttp-contrib collects optional integrations that do not belong in the
zerohttp core. Each directory is an independent Go module, so an application
only imports the pieces it uses.

## Start here

{{< cards >}}
  {{< card link="config" title="Configuration" icon="code" >}}
  {{< card link="adapters" title="Adapters" icon="cube" >}}
  {{< card link="extensions" title="Extensions" icon="server" >}}
  {{< card link="middleware" title="Middleware backends" icon="lightning-bolt" >}}
  {{< card link="storage" title="Storage" icon="shield-check" >}}
  {{< card link="examples" title="Examples" icon="terminal" >}}
{{< /cards >}}

## Install

Root modules use their directory name directly:

```shell
go get github.com/alexferl/zerohttp-contrib/config
go get github.com/alexferl/zerohttp-contrib/storage
```

Adapters, extensions, and middleware modules live under their category:

```shell
go get github.com/alexferl/zerohttp-contrib/adapters/huma
go get github.com/alexferl/zerohttp-contrib/extensions/http3
go get github.com/alexferl/zerohttp-contrib/middleware/cache
```

API reference for every module is on
[pkg.go.dev](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib). The
zerohttp framework documentation is at
[alexferl.github.io/zerohttp](https://alexferl.github.io/zerohttp/).
