package workload

import (
	"fmt"
)

func (w *Workload) WithCustom(execute func() error, interrupt func(err error)) *Workload {
	w.add(execute, interrupt)

	return w
}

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
