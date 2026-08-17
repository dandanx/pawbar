package script

import (
	"context"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/nekorg/pawbar/pkg/module"
	"gopkg.in/yaml.v3"
)

func TestCmdUnmarshal(t *testing.T) {
	cases := []struct {
		in    string
		argv  []string
		shell bool
		err   bool
	}{
		{`["sh", "-c", "echo hi"]`, []string{"sh", "-c", "echo hi"}, false, false},
		{`"echo hi"`, []string{"echo hi"}, true, false},
		{`"echo 'hello world'"`, []string{"echo 'hello world'"}, true, false},
		{`""`, nil, false, true},
		{`[]`, nil, false, true},
		{`12`, nil, false, true},
	}
	for _, c := range cases {
		var o Options
		err := yaml.Unmarshal([]byte("cmd: "+c.in), &o)
		if c.err {
			if err == nil {
				t.Errorf("cmd: %s: expected error, got argv=%v shell=%v", c.in, o.Cmd.argv, o.Cmd.shell)
			}
			continue
		}
		if err != nil {
			t.Errorf("cmd: %s: unexpected error: %v", c.in, err)
			continue
		}
		if !slices.Equal(o.Cmd.argv, c.argv) || o.Cmd.shell != c.shell {
			t.Errorf("cmd: %s = argv=%v shell=%v, want argv=%v shell=%v",
				c.in, o.Cmd.argv, o.Cmd.shell, c.argv, c.shell)
		}
	}
}

func TestRunOutputs(t *testing.T) {
	cases := []struct {
		name string
		cmd  Cmd
		want string
		code int
	}{
		{"list", Cmd{argv: []string{"echo", "hi"}}, "hi", 0},
		{"scalar", Cmd{argv: []string{"echo hi"}, shell: true}, "hi", 0},
		{"scalar quoting", Cmd{argv: []string{`echo 'hello world'`}, shell: true}, "hello world", 0},
		{"scalar pipeline", Cmd{argv: []string{`echo hi | tr a-z A-Z`}, shell: true}, "HI", 0},
		{"failure", Cmd{argv: []string{"sh", "-c", "exit 3"}}, "", 3},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			cmd := c.cmd.build(cctx)
			var out, errb strings.Builder
			cmd.Stdout = &out
			cmd.Stderr = &errb
			runErr := cmd.Run()
			if got := strings.TrimSpace(out.String()); got != c.want {
				t.Errorf("output = %q, want %q", got, c.want)
			}
			if got := exitCode(runErr, cctx.Err() != nil); got != c.code {
				t.Errorf("exit = %d, want %d (stderr: %s)", got, c.code, errb.String())
			}
		})
	}
}

func TestExitCode(t *testing.T) {
	if got := exitCode(nil, false); got != 0 {
		t.Errorf("exitCode(nil) = %d, want 0", got)
	}
	if got := exitCode(exec.ErrNotFound, true); got != -2 {
		t.Errorf("exitCode(timeout) = %d, want -2", got)
	}
	if got := exitCode(exec.ErrNotFound, false); got != -1 {
		t.Errorf("exitCode(not found) = %d, want -1", got)
	}
}

func TestTruncate(t *testing.T) {
	long := strings.Repeat("x", 300)
	if got := truncate(long, 200); len([]rune(got)) != 201 {
		t.Errorf("truncate: got %d runes, want 201", len([]rune(got)))
	}
	if got := truncate("short", 200); got != "short" {
		t.Errorf("truncate(short) = %q, want short", got)
	}
}

func TestDefaultsCompile(t *testing.T) {
	// The shipped defaults must decode into options and define the
	// documented format placeholders.
	def, ok := module.Lookup("script")
	if !ok {
		t.Fatal("script module not registered")
	}
	var o Options
	if err := yaml.Unmarshal(def.Defaults, &o); err != nil {
		t.Fatalf("defaults: %v", err)
	}
	if len(o.Cmd.argv) != 0 {
		t.Errorf("defaults: cmd should be unset, got %v", o.Cmd.argv)
	}
	got := def.Defaults
	for _, p := range []string{"{out}", "states:", "fail:", "on:", "left: rerun"} {
		if !strings.Contains(string(got), p) {
			t.Errorf("defaults missing %q", p)
		}
	}
}
