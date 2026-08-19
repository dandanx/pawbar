// Copyright (c) 2025 Nekorg All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// SPDX-License-Identifier: bsd

package submap

import (
	"fmt"
	"os"
	"sync"

	"github.com/nekorg/pawbar/internal/logging"
	"github.com/nekorg/pawbar/internal/services"
	"github.com/nekorg/pawbar/internal/services/hypr"
	"github.com/nekorg/pawbar/pkg/module"
)

type backend interface {
	Submap() string
	Events() <-chan struct{}
	Close()
}

type submapModule struct {
	b       backend
	release func()
	name    string
}

func (m *submapModule) Init(ctx *module.Ctx) error {
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return fmt.Errorf("submap module requires hyprland")
	}
	svc, release, err := services.Acquire("hypr", func() (*hypr.Service, error) {
		s := &hypr.Service{}
		if err := s.Start(); err != nil {
			return nil, err
		}
		return s, nil
	})
	if err != nil {
		return fmt.Errorf("hypr service: %w", err)
	}
	m.b = newHyprBackend(svc)
	m.release = release
	m.name = m.b.Submap()

	module.On(ctx, m.source(), func(name string) { m.name = name })
	return nil
}

// source adapts the backend's change signal into a submap-name source.
func (m *submapModule) source() module.Source[string] {
	return module.NewSource(func(emit func(string)) (module.Conn, error) {
		sig := m.b.Events()
		done := make(chan struct{})
		go func() {
			for {
				select {
				case <-sig:
					emit(m.b.Submap())
				case <-done:
					return
				}
			}
		}()
		var once sync.Once
		return module.ConnFuncs{
			StopFn: func() { once.Do(func() { close(done) }) },
			// Resync after suspend: the submap may have changed while
			// asleep.
			WakeFn: func() { emit(m.b.Submap()) },
		}, nil
	})
}

func (m *submapModule) Stop(ctx *module.Ctx) {
	if m.b != nil {
		m.b.Close()
	}
	if m.release != nil {
		m.release()
	}
}

func (m *submapModule) Render(w *module.Writer) {
	// The default submap renders nothing by default; give it a state so a
	// config can show a label for it (states.default.format: "global").
	state := "default"
	if m.name != "" {
		state = "active"
	}
	w.Text(module.P{"name": m.name}, module.States(state))
}

// hyprBackend follows the keybind submap of the running Hyprland.
type hyprBackend struct {
	svc  *hypr.Service
	ev   chan hypr.HyprEvent
	done chan struct{}
	sig  chan struct{}

	mu   sync.RWMutex
	name string
}

func newHyprBackend(s *hypr.Service) backend {
	b := &hyprBackend{
		svc:  s,
		ev:   make(chan hypr.HyprEvent, 32),
		done: make(chan struct{}),
		sig:  make(chan struct{}, 1),
	}

	b.refresh()

	b.svc.RegisterChannel("submap", b.ev)
	b.svc.RegisterChannel(hypr.EventReconnect, b.ev)
	go b.loop()
	return b
}

func (b *hyprBackend) Close() {
	b.svc.UnregisterChannel(b.ev)
	close(b.done)
}

// loop keeps the submap name current. The submap event carries the full
// name (empty for the default submap), so most changes need no IPC; only
// a reconnect re-queries, because events were missed while disconnected.
func (b *hyprBackend) loop() {
	defer logging.Recover("submap.hypr.loop")
	for {
		select {
		case <-b.done:
			return
		case e := <-b.ev:
			if e.Event == hypr.EventReconnect {
				b.refresh()
				continue
			}
			b.set(e.Data)
			b.signal()
		}
	}
}

func (b *hyprBackend) refresh() {
	name, err := hypr.GetSubmap()
	if err != nil {
		logging.Log.Warn().Msgf("submap: hypr: submap query: %v", err)
		return
	}
	b.set(name)
	b.signal()
}

func (b *hyprBackend) set(name string) {
	b.mu.Lock()
	b.name = name
	b.mu.Unlock()
}

func (b *hyprBackend) signal() {
	select {
	case b.sig <- struct{}{}:
	default:
	}
}

func (b *hyprBackend) Submap() string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.name
}

func (b *hyprBackend) Events() <-chan struct{} { return b.sig }
