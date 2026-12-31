package logger_test

import (
	"log/slog"
	"testing"

	"github.com/fossapps/common/pkg/logger"
	"github.com/stretchr/testify/assert"
)

func TestDefault(t *testing.T) {
	t.Parallel()
	t.Run("adds a log without panicking", func(t *testing.T) {
		t.Parallel()
		assert.NotPanics(t, func() {
			logger.Default(slog.LevelInfo).Info("logging at info level")
		})
	})
}
