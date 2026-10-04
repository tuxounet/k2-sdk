// Package ctrlconfig exposes an embedded controller-level configuration
// fixture for tests exercising the controller config merge. The YAML files
// live in a `config` folder at the root of the embed FS, the layout the app
// service expects from controller.GetConfig().
package ctrlconfig

import "embed"

// CtrlConfig is a controller-level configuration fixture.
//
//go:embed config/*.yaml
var CtrlConfig embed.FS
