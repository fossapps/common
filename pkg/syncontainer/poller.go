package syncontainer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fossapps/common/pkg/logger"
)

const (
	// DefaultPollDuration is how often the value is refreshed if Config.PollDuration isn't set.
	DefaultPollDuration = 30 * time.Second
	// DefaultFactoryTimeout is how long a refresh can take if Config.FactoryTimeout isn't set.
	DefaultFactoryTimeout = 5 * time.Second
)

var (
	// ErrNameRequired is returned by Start if Config.Name is empty.
	ErrNameRequired = errors.New("polling container needs a name")
)

// Factory fetches a new value. It must return when ctx is done, because refreshes never overlap: one that
// doesn't return also blocks all later ones.
type Factory[T any] = func(ctx context.Context) (T, error)

// Config configures a PollingContainer.
type Config struct {
	// Name identifies the container in logs and metrics. It's required, and should be unique within the service.
	Name string
	// PollDuration is the time between refreshes. It defaults to DefaultPollDuration if it isn't positive.
	PollDuration time.Duration
	// FactoryTimeout limits each call to the factory. It defaults to DefaultFactoryTimeout if it isn't positive.
	FactoryTimeout time.Duration
}

// PollingContainer is a Container that refreshes its value periodically. Create it with NewPollingContainer.
type PollingContainer[T any] struct {
	Container[T]

	factory Factory[T]
	config  Config
}

// NewPollingContainer creates a container that gets its values from factory. It's empty until Start is called.
func NewPollingContainer[T any](factory Factory[T], config Config) *PollingContainer[T] {
	if config.PollDuration <= 0 {
		config.PollDuration = DefaultPollDuration
	}
	if config.FactoryTimeout <= 0 {
		config.FactoryTimeout = DefaultFactoryTimeout
	}

	return &PollingContainer[T]{
		factory: factory,
		config:  config,
	}
}

// Start fetches the first value, then keeps refreshing it in the background until ctx is done. ctx must therefore live
// as long as the service, and shouldn't have a startup timeout.
//
// If the first fetch fails, its error is returned and nothing runs in the background, so Start can be called again.
// Later failures are logged with logger.FromContext and measured, while the container keeps its last value.
func (p *PollingContainer[T]) Start(ctx context.Context) error {
	err := p.fetch(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch the first value of %q: %w", p.config.Name, err)
	}
	go p.poll(ctx)

	return nil
}

func (p *PollingContainer[T]) poll(ctx context.Context) {
	ticker := time.NewTicker(p.config.PollDuration)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			err := p.fetch(ctx)
			// a refresh that was interrupted by the shutdown isn't a failure
			if err != nil && ctx.Err() == nil {
				logger.FromContext(ctx).Error("failed to refresh polling container", "name", p.config.Name, "error", err)
			}
		}
	}
}

func (p *PollingContainer[T]) fetch(ctx context.Context) (err error) {
	// a panic in the background would otherwise crash the whole service
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	factoryCtx, cancel := context.WithTimeout(ctx, p.config.FactoryTimeout)
	defer cancel()

	startTime := time.Now()
	value, err := p.factory(factoryCtx)
	recordRefresh(p.config.Name, startTime, err)
	if err != nil {
		return err
	}
	p.ReplaceValue(value)

	return nil
}
