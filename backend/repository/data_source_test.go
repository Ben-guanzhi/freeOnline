package repository

import (
	"testing"
	"time"

	"report-config/models"
)

// Characterization tests for the data-source repository in memory mode.
//
// They pin the CURRENT behaviour, including a fact a future slice will have to
// confront: data sources are only persisted when the repository runs on MySQL.
// In memory mode (the fallback when MySQL is unreachable) CreateDataSource
// assigns an id and timestamps but never stores the entry, GetAllDataSources
// always returns an empty list, and Update/Delete always report false.
// These tests document that reality so a fix cannot slip by unnoticed.

func TestMemoryGetAllDataSourcesStartsEmpty(t *testing.T) {
	repo := NewInMemoryReportRepository()
	got := repo.GetAllDataSources()
	if len(got) != 0 {
		t.Fatalf("a fresh in-memory repository returned %d data sources, want 0", len(got))
	}
}

func TestMemoryCreateDataSourceAssignsIDButDoesNotStore(t *testing.T) {
	repo := NewInMemoryReportRepository()
	ds := &models.DataSource{
		Code:     "mysql-prod",
		Name:     "生产 MySQL",
		DBType:   "mysql",
		URL:      "127.0.0.1:3306",
		Username: "admin",
		Password: "secret",
	}

	repo.CreateDataSource(ds)

	// The entry is stamped...
	if ds.ID == "" {
		t.Fatal("CreateDataSource did not assign an id")
	}
	if ds.CreatedAt.IsZero() || ds.UpdatedAt.IsZero() {
		t.Fatal("CreateDataSource did not set created_at/updated_at")
	}

	// ...but in memory mode the entry is dropped: the list stays empty.
	if got := repo.GetAllDataSources(); len(got) != 0 {
		t.Fatalf("memory mode silently lost the data source yet GetAllDataSources returned %d entries", len(got))
	}
}

// KNOWN ISSUE (discovered by these tests, intentionally not fixed in F1): ids
// come from time.Now().UnixNano(). Windows clock resolution is coarser than
// the gap between two consecutive calls, so rapid creates can share one id;
// on the MySQL path the second insert then fails on the primary key and is
// only logged. A future slice must switch to a collision-free id scheme.
func TestMemoryCreateDataSourceAssignsUnixNanoIDs(t *testing.T) {
	repo := NewInMemoryReportRepository()
	first := &models.DataSource{Code: "a", Name: "A", DBType: "mysql"}
	second := &models.DataSource{Code: "b", Name: "B", DBType: "mysql"}
	repo.CreateDataSource(first)
	repo.CreateDataSource(second)
	if first.ID == "" || second.ID == "" {
		t.Fatal("ids were not assigned")
	}
	// Both ids are 19-digit unix-nano stamps; that is the whole scheme.
	for _, ds := range []*models.DataSource{first, second} {
		if len(ds.ID) != 19 {
			t.Errorf("id %q is not a 19-digit unix-nano stamp", ds.ID)
		}
	}
}

func TestMemoryUpdateAndDeleteDataSourceReportFalse(t *testing.T) {
	repo := NewInMemoryReportRepository()
	ds := &models.DataSource{Code: "x", Name: "X", DBType: "mysql"}
	repo.CreateDataSource(ds)

	if repo.UpdateDataSource(ds.ID, &models.DataSource{Code: "y", Name: "Y", DBType: "mysql"}) {
		t.Fatal("UpdateDataSource in memory mode returned true, want false (nothing is stored)")
	}
	if repo.DeleteDataSource(ds.ID) {
		t.Fatal("DeleteDataSource in memory mode returned true, want false (nothing is stored)")
	}
}

func TestMemoryCreateDataSourceTimestampsAreRecent(t *testing.T) {
	repo := NewInMemoryReportRepository()
	before := time.Now()
	ds := &models.DataSource{Code: "t", Name: "T", DBType: "sqlite"}
	repo.CreateDataSource(ds)
	if ds.CreatedAt.Before(before.Add(-time.Second)) || ds.CreatedAt.After(time.Now().Add(time.Second)) {
		t.Fatalf("CreatedAt %v is not close to now", ds.CreatedAt)
	}
}
