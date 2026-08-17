package script

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/nekorg/pawbar/pkg/module"
	"gopkg.in/yaml.v3"
)

func TestCmdUnmarshal(t *testing.T) {
	cases := []struct {
		in   string
		want []string
		err  bool
	}{
		{`["sh", "-c", "echo hi"]`, []string{"sh", "-c", "echo hi"}, false},
		{`"echo hi"`, []string{"echo", "hi"}, false},
		{`""`, nil, true},
		{`12`, nil, true},
	}
	for _, c := range cases {
		var o Options
		err := yaml.Unmarshal([]byte("cmd: "+c.in), &o)
		if c.err {
			if err == nil {
				t.Errorf("cmd: %s: expected error, got %v", c.in, o.Cmd)
			}
			continue
		}
		if err != nil {
			t.Errorf("cmd: %s: unexpected error: %v", c.in, err)
			continue
		}
		if !slices.Equal(o.Cmd, c.want) {
			t.Errorf("cmd: %s = %v, want %v", c.in, []string(o.Cmd), c.want)
		}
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

	err := exec.Command("sh", "-c", "exit 3").Run()
	if err == nil {
		t.Skip("sh unavailable")
	}
	if got := exitCode(err, false); got != 3 {
		t.Errorf("exitCode(exit 3) = %d, want 3", got)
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
	if len(o.Cmd) != 0 {
		t.Errorf("defaults: cmd should be unset, got %v", o.Cmd)
	}
	got := def.Defaults
	for _, p := range []string{"{out}", "states:", "fail:", "on:", "left: rerun"} {
		if !strings.Contains(string(got), p) {
			t.Errorf("defaults missing %q", p)
		}
	}
}
