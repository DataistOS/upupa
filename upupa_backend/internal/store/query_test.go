// upupa_backend/internal/store/query_test.go
package store

import (
	"testing"
	"time"

	"upupa_backend/pkg/models"
)

func setupFilterTestStore(t *testing.T) (*SQLiteStore, string) {
	t.Helper()

	st, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("failed to create sqlite store: %v", err)
	}
	t.Cleanup(func() {
		_ = st.DB().Close()
	})

	if err := st.InitSchema(); err != nil {
		t.Fatalf("failed to init schema: %v", err)
	}

	now := time.Now().UTC()
	colID := "col_items"
	_, err = st.CreateCollection(models.Collection{
		ID:      colID,
		Name:    "items",
		Type:    models.CollectionTypeBase,
		Created: now,
		Updated: now,
	})
	if err != nil {
		t.Fatalf("failed to create collection: %v", err)
	}

	samples := []struct {
		id   string
		data map[string]interface{}
	}{
		{
			id: "rec_1",
			data: map[string]interface{}{
				"title":  "Alpha Book",
				"status": "published",
				"views":  10,
				"tag":    "go",
			},
		},
		{
			id: "rec_2",
			data: map[string]interface{}{
				"title":  "Beta Guide",
				"status": "draft",
				"views":  50,
				"tag":    "dart",
			},
		},
		{
			id: "rec_3",
			data: map[string]interface{}{
				"title":  "Gamma Notes",
				"status": "published",
				"views":  100,
				"tag":    nil,
			},
		},
	}

	for i, s := range samples {
		_, err := st.CreateRecord(models.Record{
			ID:           s.id,
			CollectionID: colID,
			Data:         s.data,
			Created:      now.Add(time.Duration(i) * time.Minute),
			Updated:      now.Add(time.Duration(i) * time.Minute),
		})
		if err != nil {
			t.Fatalf("failed to create sample record %s: %v", s.id, err)
		}
	}

	return st, colID
}

func TestListRecordsFilterOperators(t *testing.T) {
	st, colID := setupFilterTestStore(t)

	cases := []struct {
		name    string
		filter  string
		wantIDs []string
	}{
		{
			name:    "numeric greater than or equal",
			filter:  "views>=50",
			wantIDs: []string{"rec_2", "rec_3"},
		},
		{
			name:    "numeric less than",
			filter:  "views<50",
			wantIDs: []string{"rec_1"},
		},
		{
			name:    "like operator tilde",
			filter:  "title~Guide",
			wantIDs: []string{"rec_2"},
		},
		{
			name:    "not like operator bang tilde",
			filter:  "title!~Book",
			wantIDs: []string{"rec_2", "rec_3"},
		},
		{
			name:    "in operator",
			filter:  "status in ('published')",
			wantIDs: []string{"rec_1", "rec_3"},
		},
		{
			name:    "not in operator",
			filter:  "status not in ('draft')",
			wantIDs: []string{"rec_1", "rec_3"},
		},
		{
			name:    "is null operator",
			filter:  "tag is null",
			wantIDs: []string{"rec_3"},
		},
		{
			name:    "is not null operator",
			filter:  "tag is not null",
			wantIDs: []string{"rec_1", "rec_2"},
		},
		{
			name:    "combined and or filter",
			filter:  "status='published'&&views>=100||id='rec_2'",
			wantIDs: []string{"rec_2", "rec_3"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := ListOptions{
				Page:    1,
				PerPage: 20,
				Sort:    "id",
				Filter:  tc.filter,
			}

			recs, err := st.ListRecords(colID, opts)
			if err != nil {
				t.Fatalf("ListRecords failed for filter %q: %v", tc.filter, err)
			}

			if len(recs) != len(tc.wantIDs) {
				t.Fatalf("filter %q: got %d records, want %d", tc.filter, len(recs), len(tc.wantIDs))
			}

			for i, wantID := range tc.wantIDs {
				if recs[i].ID != wantID {
					t.Fatalf("filter %q: record[%d].ID = %q, want %q", tc.filter, i, recs[i].ID, wantID)
				}
			}

			total, err := st.CountRecords(colID, opts)
			if err != nil {
				t.Fatalf("CountRecords failed for filter %q: %v", tc.filter, err)
			}
			if total != len(tc.wantIDs) {
				t.Fatalf("filter %q: CountRecords = %d, want %d", tc.filter, total, len(tc.wantIDs))
			}
		})
	}
}
