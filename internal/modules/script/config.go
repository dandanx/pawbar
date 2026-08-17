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

// Cmd is a command to run: a yaml list (["sh", "-c", "…"]) runs directly,
// a single string runs as a shell command line through `sh -c`, so quotes,
// pipes, globs and variables in it behave like a real shell.
type Cmd struct {
	argv  []string
	shell bool
}

func (c *Cmd) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		if n.Tag != "!!str" {
			return fmt.Errorf("cmd: want a command string or list of arguments, got %s", n.Tag)
		}
		var s string
		if err := n.Decode(&s); err != nil {
			return err
		}
		if strings.TrimSpace(s) == "" {
			return fmt.Errorf("cmd: empty command")
		}
		c.argv = []string{s}
		c.shell = true
		return nil
	case yaml.SequenceNode:
		var argv []string
		if err := n.Decode(&argv); err != nil {
			return err
		}
		if len(argv) == 0 {
			return fmt.Errorf("cmd: empty command")
		}
		c.argv = argv
		c.shell = false
		return nil
	default:
		return fmt.Errorf("cmd: want a command string or list of arguments")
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
