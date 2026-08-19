package submap

import (
	"strings"
	"testing"

	"github.com/nekorg/pawbar/pkg/module"
)

// statesFormatter renders the states a segment was emitted with, so a test
// can see which state the render picked.
type statesFormatter struct{ states []string }

func (s statesFormatter) Render(module.P) (string, error) { return strings.Join(s.states, "+"), nil }
func (s statesFormatter) Levels() int                     { return 1 }
func (s statesFormatter) RenderParts(int, module.P) ([]module.Part, error) {
	return []module.Part{{Text: strings.Join(s.states, "+")}}, nil
}

// nameFormatter renders the module's data, so a test can see the text.
type nameFormatter struct{}

func (nameFormatter) Render(d module.P) (string, error) { return d["name"].(string), nil }
func (nameFormatter) Levels() int                       { return 1 }
func (nameFormatter) RenderParts(_ int, d module.P) ([]module.Part, error) {
	return []module.Part{{Text: d["name"].(string)}}, nil
}

// renderStates captures the states the module emitted a segment with.
func renderStates(t *testing.T, m *submapModule) []string {
	t.Helper()
	var states []string
	w := module.NewWriter(func(extra []string) module.Resolved {
		states = extra
		return module.Resolved{Formatter: statesFormatter{states: extra}}
	})
	m.Render(w)
	return states
}

func TestRenderActiveSubmap(t *testing.T) {
	m := &submapModule{name: "resize"}
	if got := renderStates(t, m); len(got) != 1 || got[0] != "active" {
		t.Fatalf("active submap rendered states %v, want [active]", got)
	}
}

func TestRenderDefaultSubmapIsEmpty(t *testing.T) {
	m := &submapModule{name: ""}
	if got := renderStates(t, m); len(got) != 1 || got[0] != "default" {
		t.Fatalf("default submap rendered states %v, want [default]", got)
	}

	// With the default "{name}" format an empty name renders no segment.
	w := module.NewWriter(func(extra []string) module.Resolved {
		return module.Resolved{Formatter: nameFormatter{}}
	})
	m.Render(w)
	if segs := w.Segments(); len(segs) != 0 {
		t.Fatalf("default submap rendered %v, want no segment", segs)
	}
}

func TestRenderName(t *testing.T) {
	m := &submapModule{name: "resize"}
	w := module.NewWriter(func(extra []string) module.Resolved {
		return module.Resolved{Formatter: nameFormatter{}}
	})
	m.Render(w)
	segs := w.Segments()
	if len(segs) != 1 || segs[0].Text != "resize" {
		t.Fatalf("active submap rendered %v, want the submap name", segs)
	}
}
