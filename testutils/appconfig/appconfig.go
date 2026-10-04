// Package appconfig exposes an embedded app-level configuration fixture for
// tests exercising the app config loading path. The YAML files live in a
// `config` folder at the root of the embed FS, the layout the app service
// expects from app.GetConfig().
package appconfig

import "embed"

// AppConfig is an app-level configuration fixture. Keys are namespaced under
// `cognito` to avoid colliding with kernel defaults.
//
//go:embed config/*.yaml
var AppConfig embed.FS
