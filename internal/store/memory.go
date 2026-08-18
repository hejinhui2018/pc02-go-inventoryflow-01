package store

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Memory struct {
	mu        sync.RWMutex
	state     State
	persister Persister
	now       func() time.Time
}

func NewMemory() *Memory { return &Memory{state: NewState(), now: time.Now} }

func NewMemoryFrom(state State, persister Persister) (*Memory, error) {
	state.Normalize()
	if err := state.Validate(); err != nil {
		return nil, fmt.Errorf("validate initial state: %w", err)
	}
	return &Memory{state: state, persister: persister, now: time.Now}, nil
}

func (m *Memory) SetClock(now func() time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if now == nil {
		m.now = time.Now
	} else {
		m.now = now
	}
}

func (m *Memory) read(ctx context.Context, fn func(State) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return fn(m.state)
}

func (m *Memory) write(ctx context.Context, fn func(*State) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	working, err := m.state.Clone()
	if err != nil {
		return err
	}
	if err := fn(&working); err != nil {
		return err
	}
	working.Revision++
	working.UpdatedAt = m.now().UTC()
	if err := working.Validate(); err != nil {
		return fmt.Errorf("validate transaction: %w", err)
	}
	if m.persister != nil {
		if err := m.persister.Persist(working); err != nil {
			return fmt.Errorf("persist transaction: %w", err)
		}
	}
	m.state = working
	return nil
}

func (m *Memory) Snapshot(ctx context.Context) (State, error) {
	var result State
	err := m.read(ctx, func(state State) error { var err error; result, err = state.Clone(); return err })
	return result, err
}
