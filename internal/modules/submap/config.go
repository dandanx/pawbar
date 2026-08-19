// Copyright (c) 2025 Nekorg All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// SPDX-License-Identifier: bsd

package submap

import (
	_ "embed"

	"github.com/nekorg/pawbar/pkg/module"
)

//go:embed submap.yaml
var defaults []byte

func init() {
	module.Register(module.Def{
		Name: "submap",
		Doc:  "current hyprland keybind submap",
		New:  func() module.Module { return &submapModule{} },
		States: []module.StateDef{
			{Name: "active", Doc: "a non-default submap is active (per segment)"},
			{Name: "default", Doc: "the default submap is active (per segment)"},
		},
		Placeholders: []module.Placeholder{
			{Name: "name", Doc: "current submap name; empty when the default submap is active", Kind: module.KindString},
		},
		Defaults: defaults,
	})
}
