package gormotel_test

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/fossapps/common/pkg/gormotel"
	"github.com/fossapps/common/pkg/logger"
	"github.com/fossapps/common/pkg/testcontainers"
)

const (
	primary = "primary"
	replica = "replica"
)

func TestNew_failsWhenDatabaseIsUnreachable(t *testing.T) {
	t.Parallel()
	valid := testcontainers.InitializeDatabase(t)
	invalid := strings.Replace(valid, "password=my_pass", "password=wrong", 1)
	tests := map[string]struct {
		config  gormotel.DBConfig
		wantErr string
	}{
		primary: {gormotel.DBConfig{Primary: invalid}, "failed to connect to db"},
		replica: {gormotel.DBConfig{Primary: valid, ReadReplicas: []string{invalid}}, "failed setting up read replicas"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			provider, err := gormotel.New(test.config, logger.FromContext)

			require.ErrorContains(t, err, test.wantErr)
			require.ErrorContains(t, err, "password authentication failed")
			assert.Nil(t, provider)
		})
	}
}

// Separate databases stand in for the primary and its replica. Nothing is replicated between them, so the
// source stored in each one tells which of them a query reached.
func TestNew_sendsReadsToReplicaAndWritesToPrimary(t *testing.T) {
	t.Parallel()
	repository := newRepository(t, gormotel.DBConfig{
		Primary:      databaseWithSource(t, primary),
		ReadReplicas: []string{databaseWithSource(t, replica)},
	})

	assert.Equal(t, replica, readSource(t, repository.WithContext(t.Context(), "Read")))
	assert.Equal(t, primary, readSource(t, repository.WithPrimary(t.Context(), "Read")))

	update := repository.WithContext(t.Context(), "Update").Table("sources").Where("TRUE").Update("source", "updated")
	require.NoError(t, update.Error)

	assert.Equal(t, replica, readSource(t, repository.WithContext(t.Context(), "Read")))
	assert.Equal(t, "updated", readSource(t, repository.WithPrimary(t.Context(), "Read")))
}

func TestNew_usesPrimaryForEverythingWithoutReplicas(t *testing.T) {
	t.Parallel()
	repository := newRepository(t, gormotel.DBConfig{Primary: databaseWithSource(t, primary)})

	assert.Equal(t, primary, readSource(t, repository.WithContext(t.Context(), "Read")))
	assert.Equal(t, primary, readSource(t, repository.WithPrimary(t.Context(), "Read")))
}

// dbresolver sends each statement back to the pool, even when it has no replicas to choose from. That would break
// anything tied to a single connection, such as advisory locks and temporary tables.
func TestNew_keepsPinnedConnectionWithoutReplicas(t *testing.T) {
	t.Parallel()
	database := newRepository(t, gormotel.DBConfig{Primary: testcontainers.InitializeDatabase(t)}).
		WithContext(t.Context(), "Pinned")

	err := database.Connection(func(connection *gorm.DB) error {
		pinned, ok := connection.Statement.ConnPool.(*sql.Conn)
		require.True(t, ok, "connection isn't pinned")

		var pinnedPID, statementPID int
		require.NoError(t, pinned.QueryRowContext(t.Context(), "SELECT pg_backend_pid()").Scan(&pinnedPID))
		require.NoError(t, connection.Raw("SELECT pg_backend_pid()").Scan(&statementPID).Error)
		assert.Equal(t, pinnedPID, statementPID, "statement left the pinned connection")

		return nil
	})
	require.NoError(t, err)
}

func TestWithPrimary_canBeReusedForSeveralQueries(t *testing.T) {
	t.Parallel()
	database := newRepository(t, gormotel.DBConfig{
		Primary:      databaseWithSource(t, primary),
		ReadReplicas: []string{databaseWithSource(t, replica)},
	}).WithPrimary(t.Context(), "Read")

	// the condition matches nothing, so the next query would find nothing if it was kept
	var none []string
	require.NoError(t, database.Table("sources").Where("source = ?", "other").Pluck("source", &none).Error)
	assert.Empty(t, none)

	assert.Equal(t, primary, readSource(t, database))
}

func TestFromRaw_usesGivenDatabase(t *testing.T) {
	t.Parallel()
	database := newRepository(t, gormotel.DBConfig{Primary: databaseWithSource(t, primary)}).
		WithContext(t.Context(), "Raw")

	repository := gormotel.FromRaw(database).WithRepository("sources")

	assert.Equal(t, primary, readSource(t, repository.WithContext(t.Context(), "Read")))
}

func newRepository(t *testing.T, config gormotel.DBConfig) gormotel.DBTracer {
	t.Helper()
	provider, err := gormotel.New(config, logger.FromContext)
	require.NoError(t, err)

	return provider.WithRepository("sources")
}

// databaseWithSource creates a database which has source as the only row of its sources table.
func databaseWithSource(t *testing.T, source string) string {
	t.Helper()
	dsn := testcontainers.InitializeDatabase(t)
	database := newRepository(t, gormotel.DBConfig{Primary: dsn}).WithContext(t.Context(), "Setup")
	require.NoError(t, database.Exec("CREATE TABLE sources (source TEXT NOT NULL)").Error)
	require.NoError(t, database.Exec("INSERT INTO sources VALUES (?)", source).Error)

	return dsn
}

func readSource(t *testing.T, database *gorm.DB) string {
	t.Helper()
	var source string
	require.NoError(t, database.Table("sources").Select("source").Take(&source).Error)

	return source
}
