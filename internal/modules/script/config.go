// Copyright (c) 2025 Nekorg All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// SPDX-License-Identifier: bsd

package script

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/nekorg/pawbar/pkg/module"
	"gopkg.in/yaml.v3"
)

//go:embed script.yaml
var defaults []byte

// Cmd is a command to run: a yaml list (["sh", "-c", "…"]) or a single
// string split on spaces.
type Cmd []string

func (c *Cmd) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		if n.Tag != "!!str" {
			return fmt.Errorf("cmd: want a string or list of arguments, got %s", n.Tag)
		}
		var s string
		if err := n.Decode(&s); err != nil {
			return err
		}
		*c = strings.Fields(s)
		if len(*c) == 0 {
			return fmt.Errorf("cmd: empty command")
		}
		return nil
	case yaml.SequenceNode:
		return n.Decode((*[]string)(c))
	default:
		return fmt.Errorf("cmd: want a command list or string")
	}
}

type Options struct {
	Cmd     Cmd             `yaml:"cmd"`
	Tick    module.Duration `yaml:"tick"`
	Timeout module.Duration `yaml:"timeout"`
}

func init() {
	module.Register(module.Def{
		Name:    "script",
		Doc:     "run a command periodically and show its output in the bar",
		New:     func() module.Module { return &scriptModule{} },
		Options: func() any { return &Options{} },
		States: []module.StateDef{
			{Name: "fail", Doc: "the last run exited non-zero (or was killed)"},
		},
		Placeholders: []module.Placeholder{
			{Name: "out", Doc: "the command's stdout, trimmed", Kind: module.KindString},
			{Name: "err", Doc: "the command's stderr, trimmed and truncated", Kind: module.KindString},
			{Name: "exit", Doc: "last exit code; -1 spawn error, -2 timeout", Kind: module.KindNumber},
		},
		Verbs: []module.VerbDef{
			{Name: "rerun", Doc: "run the command now"},
		},
		Defaults: defaults,
	})
}
