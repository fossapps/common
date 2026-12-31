package workload

import (
	"fmt"
)

// WithCustom runs execute alongside the servers. When execute returns, everything else is shut down. A panic in it is
// returned from Run as an error.
//
// interrupt is called on shutdown with the error that caused it, and must make execute return. It must be safe to call
// even if execute has already returned.
func (w *Workload) WithCustom(execute func() error, interrupt func(err error)) *Workload {
	w.add(execute, interrupt)

	return w
}

// WithCleanups runs cleanups in order when shutdown starts, passing the error that caused it, or nil for a clean one.
//
// Parts are shut down in the order they were added, and the HTTP server always comes last. Requests can therefore still
// be in progress during a cleanup, so close what they depend on, such as a database, after Run returns instead.
func (w *Workload) WithCleanups(cleanups ...func(interruptReason error)) *Workload {
	cancelChannel := make(chan struct{})

	w.add(func() error {
		<-cancelChannel

		return nil
	}, func(interruptReason error) {
		defer close(cancelChannel)
		for _, cleanup := range cleanups {
			cleanup(interruptReason)
		}
	})

	return w
}

func (w *Workload) add(execute func() error, interrupt func(interruptReason error)) {
	w.group.Add(func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic: %v", r)
			}
		}()

		return execute()
	}, interrupt)
}
