// upupa_backend/internal/store/repository_test.go
package store

import (
	"testing"

	"upupa_backend/pkg/models"
)

func TestSQLiteStoreImplementsRepositoryInterfaces(t *testing.T) {
	var s *SQLiteStore

	var _ Store = s
	var _ CollectionRepository = s
	var _ RecordRepository = s
	var _ UserRepository = s

	var _ models.Collection
	var _ models.Record
	var _ models.User
}
