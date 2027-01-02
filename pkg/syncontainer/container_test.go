package syncontainer_test

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/fossapps/common/pkg/syncontainer"
)

func TestContainer_isEmptyByDefault(t *testing.T) {
	t.Parallel()
	var container syncontainer.Container[string]

	assert.Empty(t, container.GetLatest())
	assert.True(t, container.LastUpdated().IsZero())
}

func TestContainer_replacesValue(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		var container syncontainer.Container[string]

		container.ReplaceValue("first")
		firstUpdate := time.Now()
		assert.Equal(t, "first", container.GetLatest())
		assert.Equal(t, firstUpdate, container.LastUpdated())

		time.Sleep(time.Minute)
		assert.Equal(t, firstUpdate, container.LastUpdated())

		container.ReplaceValue("second")
		assert.Equal(t, "second", container.GetLatest())
		assert.Equal(t, firstUpdate.Add(time.Minute), container.LastUpdated())
	})
}

// It relies on the race detector to find unsynchronized access.
func TestContainer_isSafeForConcurrentUse(t *testing.T) {
	t.Parallel()
	var container syncontainer.Container[int]
	var group sync.WaitGroup
	for i := range 50 {
		group.Go(func() { container.ReplaceValue(i + 1) })
		group.Go(func() {
			container.GetLatest()
			container.LastUpdated()
		})
	}
	group.Wait()

	assert.NotZero(t, container.GetLatest())
	assert.False(t, container.LastUpdated().IsZero())
}
