// Package syncontainer holds values in memory, so that they can be read without I/O that could fail.
//
// A Container holds a value that is replaced by hand. A PollingContainer keeps its value up to date in the background,
// which suits data that rarely changes, such as signing keys, static database rows or content from a CMS.
package syncontainer

import (
	"sync"
	"time"
)

// Container holds a value that can be read and replaced concurrently. The zero value is an empty container, ready to
// use. It must not be copied after first use.
//
// Only the container itself is synchronized. If T is or contains a pointer, map or slice, all readers share the same
// underlying data, so replace the value instead of modifying it.
type Container[T any] struct {
	mutex       sync.RWMutex
	value       T
	lastUpdated time.Time
}

// GetLatest returns the current value, or the zero value of T if it has never been set.
func (c *Container[T]) GetLatest() T {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return c.value
}

// ReplaceValue sets the current value, and the time LastUpdated returns.
func (c *Container[T]) ReplaceValue(value T) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.value = value
	c.lastUpdated = time.Now()
}

// LastUpdated returns when the value was last replaced, even if the new value was the same as the old one.
// It returns the zero time if the value has never been set.
func (c *Container[T]) LastUpdated() time.Time {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return c.lastUpdated
}
