package service

import (
	"fmt"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/store"
)

type Clock interface{ Now() time.Time }

type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }

type Config struct {
	ApprovalThreshold  int64
	AllowNegativeStock bool
}

func (c Config) Validate() error {
	if c.ApprovalThreshold < 0 {
		return fmt.Errorf("approval threshold cannot be negative")
	}
	return nil
}

type App struct {
	repo   store.Repository
	clock  Clock
	config Config
}

func New(repo store.Repository, clock Clock, config Config) (*App, error) {
	if repo == nil {
		return nil, fmt.Errorf("repository is required")
	}
	if clock == nil {
		clock = realClock{}
	}
	if err := config.Validate(); err != nil {
		return nil, err
	}
	return &App{repo: repo, clock: clock, config: config}, nil
}

func (a *App) Repository() store.Repository { return a.repo }
