// Package config loads application configuration from a TOML file,
// environment variables, and command-line flags.
//
// It packages the conventions used by the zerohttp starter and examples:
// an application name drives the environment prefix and the config file
// search paths, flags override environment variables, environment variables
// override the config file, and the config file overrides defaults.
//
// Register flags explicitly and read the effective values after Load:
//
//	loader := config.New("myservice")
//	loader.String("addr", "server.addr", ":8080", "HTTP listen address")
//	loader.Bool("metrics-enabled", "metrics.enabled", true, "enable Prometheus metrics")
//
//	// Application-specific flags share the same flag set and do not need a
//	// config key.
//	loader.FlagSet().Bool("debug", false, "enable debug endpoints")
//
//	if err := loader.Load(); err != nil {
//	    if errors.Is(err, config.ErrHelp) {
//	        return
//	    }
//	    log.Fatal(err)
//	}
//
//	fmt.Println(loader.GetString("server.addr"))
//	debug, _ := loader.FlagSet().GetBool("debug")
//	fmt.Println(debug, loader.Args())
//
// Or derive the flags and defaults from a config struct:
//
//	type Config struct {
//	    Server struct {
//	        Addr string `mapstructure:"addr" flag:"addr" usage:"HTTP listen address"`
//	    } `mapstructure:"server"`
//	}
//
//	cfg := Config{}
//	cfg.Server.Addr = ":8080" // defaults
//
//	loader := config.New("myservice")
//	if err := loader.Register(&cfg); err != nil {
//	    log.Fatal(err)
//	}
//	if err := loader.Load(); err != nil {
//	    log.Fatal(err)
//	}
//	if err := loader.Unmarshal(&cfg); err != nil {
//	    log.Fatal(err)
//	}
//
// Scalars, slices, and maps can also be registered and read generically:
//
//	loader.Value("port", "server.port", 8080, "HTTP port")
//	loader.Slice("tags", "tags", []string{"a"}, "tags")
//	loader.StringMap("labels", "labels", map[string]string{"env": "prod"}, "labels")
//	fmt.Println(loader.GetValue[int]("server.port"))
//	fmt.Println(loader.GetSlice[string]("tags"))
//	fmt.Println(loader.GetStringMap[string]("labels"))
//
// Register creates a flag and default for every supported scalar field and for
// string slices. Names default to the mapstructure key with dots and
// underscores replaced by hyphens, so server.metrics_enabled becomes
// --server-metrics-enabled. Use flag:"name" to override a name, flag:"-" to
// skip a flag, and usage:"..." for help text. A skipped supported field keeps
// its default, and flag:"-" on a nested struct skips flags for that whole
// subtree. Explicit registrations can be mixed with Register, and an
// explicitly registered key wins.
//
// Environment variables use the upper-cased application name as a prefix and
// the dotted TOML key with dots replaced by underscores, so server.addr reads
// APP_SERVER_ADDR. Slices use comma-separated values, for example
// APP_CORS_ORIGINS=http://a,http://b. Maps use comma-separated key=value
// pairs, for example APP_LABELS=env=prod,tier=web. JSON arrays and objects are
// also accepted for any slice or map, including composite values, and allow
// commas in values.
//
// IsExplicit reports whether a key came from a flag, an environment variable,
// or the config file rather than only from a default. Use it when a default
// depends on other settings:
//
//	loader.Bool("dev-mode", "server.dev_mode", false, "enable dev mode")
//	if err := loader.Load(); err != nil {
//	    log.Fatal(err)
//	}
//	if !loader.IsExplicit("server.dev_mode") {
//	    // apply a computed default
//	}
//
// The config file is selected by --config, then APP_CONFIG, then a config.toml
// searched in ., /etc/myservice/, and $HOME/.config/myservice.
//
// Alternatively, pass a flag set the application already built with
// WithFlagSet.
//
// Unmarshal also binds environment variables for scalar fields, slices of
// scalar elements, and string-keyed maps with scalar values, including fields
// that have no flag and no default.
package config
