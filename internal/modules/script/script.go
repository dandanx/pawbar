// Copyright (c) 2025 Nekorg All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// SPDX-License-Identifier: bsd

package script

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/nekorg/pawbar/pkg/module"
)

// result is one finished script run, shipped back to the module goroutine
// through a channel source.
type result struct {
	out  string
	err  string
	code int
}

type scriptModule struct {
	opts *Options
	ch   chan result

	running bool
	output  string
	stderr  string
	code    int
}

func (m *scriptModule) Init(ctx *module.Ctx) error {
	m.opts = ctx.Options().(*Options)
	if len(m.opts.Cmd.argv) == 0 {
		return fmt.Errorf("cmd: no command configured")
	}
	m.ch = make(chan result, 1)
	module.On(ctx, module.Chan(m.ch), func(r result) {
		m.running = false
		m.output = r.out
		m.stderr = r.err
		m.code = r.code
		ctx.SetState("fail", r.code != 0)
	})
	tick := module.NewTicker(m.opts.Tick.Go())
	module.On(ctx, tick.Source(), func(time.Time) { m.run(ctx) })
	ctx.HandleVerb("rerun", func(module.VerbArgs) error {
		m.run(ctx)
		return nil
	})
	m.run(ctx)
	return nil
}

// run executes the command on a helper goroutine via ctx.Go, so blocking
// work never stalls the module loop, and ships the result back through
// m.ch. It is only called on the module goroutine; a run already in flight
// is skipped rather than stacked.
func (m *scriptModule) run(ctx *module.Ctx) {
	if m.running {
		return
	}
	m.running = true
	cmd, timeout := m.opts.Cmd, m.opts.Timeout.Go()
	ctx.Go(func() {
		m.ch <- m.execute(cmd, timeout)
	})
}

// execute runs the command once and returns its result. It runs off the
// module goroutine and must not touch module state.
func (m *scriptModule) execute(cmd Cmd, timeout time.Duration) result {
	cctx := context.Background()
	var cancel context.CancelFunc
	if timeout > 0 {
		cctx, cancel = context.WithTimeout(cctx, timeout)
		defer cancel()
	}
	c := cmd.build(cctx)
	var out, errb strings.Builder
	c.Stdout = &out
	c.Stderr = &errb
	runErr := c.Run()
	return result{
		out:  strings.TrimSpace(out.String()),
		err:  truncate(strings.TrimSpace(errb.String()), 200),
		code: exitCode(runErr, cctx.Err() != nil),
	}
}

// build turns the command into an *exec.Cmd for the given context: a shell
// string runs through `sh -c`, a list runs directly.
func (c Cmd) build(cctx context.Context) *exec.Cmd {
	if c.shell {
		return exec.CommandContext(cctx, "sh", "-c", c.argv[0])
	}
	return exec.CommandContext(cctx, c.argv[0], c.argv[1:]...)
}

func (m *scriptModule) Render(w *module.Writer) {
	w.Text(module.P{"out": m.output, "err": m.stderr, "exit": m.code})
}

// exitCode maps a command error to the code the bar shows: 0 success,
// the process exit code on ExitError, -2 when the timeout killed it, -1
// for any other spawn failure.
func exitCode(err error, timedOut bool) int {
	switch {
	case err == nil:
		return 0
	case timedOut:
		return -2
	default:
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode()
		}
		return -1
	}
}

// truncate caps err so a chatty script can't flood the bar.
func truncate(s string, limit int) string {
	rs := []rune(s)
	if len(rs) <= limit {
		return s
	}
	return string(rs[:limit]) + "…"
}
