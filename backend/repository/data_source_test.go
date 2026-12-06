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

func TestMemoryCreateDataSourceStampsEntry(t *testing.T) {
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

	if ds.ID == "" {
		t.Fatal("CreateDataSource did not assign an id")
	}
	if ds.CreatedAt.IsZero() || ds.UpdatedAt.IsZero() {
		t.Fatal("CreateDataSource did not set created_at/updated_at")
	}
	// The stamped entry is the one that gets stored.
	stored := repo.GetAllDataSources()
	if len(stored) != 1 || stored[0].ID != ds.ID {
		t.Fatalf("stored entry = %+v, want the stamped id %q", stored, ds.ID)
	}
}

// F1.1: ids must be collision-free even when two creates happen within one
// clock tick. The old time.Now().UnixNano() scheme failed this on Windows.
func TestMemoryCreateDataSourceAssignsDistinctIDs(t *testing.T) {
	repo := NewInMemoryReportRepository()
	first := &models.DataSource{Code: "a", Name: "A", DBType: "mysql"}
	second := &models.DataSource{Code: "b", Name: "B", DBType: "mysql"}
	repo.CreateDataSource(first)
	repo.CreateDataSource(second)
	if first.ID == "" || second.ID == "" {
		t.Fatal("ids were not assigned")
	}
	if first.ID == second.ID {
		t.Fatalf("two creates shared the same id %q", first.ID)
	}
}

// F1.1: memory mode must actually store data sources. Previously
// CreateDataSource silently dropped them and GetAllDataSources always
// returned an empty slice, so data sources were lost whenever MySQL was
// unreachable and the repository fell back to memory.
func TestMemoryCreateDataSourcePersists(t *testing.T) {
	repo := NewInMemoryReportRepository()
	ds := &models.DataSource{Code: "mysql-prod", Name: "生产 MySQL", DBType: "mysql"}
	repo.CreateDataSource(ds)

	got := repo.GetAllDataSources()
	if len(got) != 1 {
		t.Fatalf("data sources after create = %d, want 1", len(got))
	}
	if got[0].Code != "mysql-prod" || got[0].Name != "生产 MySQL" {
		t.Fatalf("stored entry = %+v", got[0])
	}
}

// F1.1: update/delete in memory mode now act on the stored entry (the old
// code always reported false because nothing had been stored).
func TestMemoryUpdateAndDeleteDataSource(t *testing.T) {
	repo := NewInMemoryReportRepository()
	ds := &models.DataSource{Code: "x", Name: "X", DBType: "mysql"}
	repo.CreateDataSource(ds)

	updated := &models.DataSource{Code: "y", Name: "Y", DBType: "postgres"}
	if !repo.UpdateDataSource(ds.ID, updated) {
		t.Fatal("UpdateDataSource returned false for a stored entry")
	}
	list := repo.GetAllDataSources()
	if len(list) != 1 || list[0].Code != "y" || list[0].DBType != "postgres" {
		t.Fatalf("entry after update = %+v", list)
	}

	if !repo.DeleteDataSource(ds.ID) {
		t.Fatal("DeleteDataSource returned false for a stored entry")
	}
	if got := repo.GetAllDataSources(); len(got) != 0 {
		t.Fatalf("data sources after delete = %d, want 0", len(got))
	}
}

func TestMemoryDataSourceOperationsOnMissingID(t *testing.T) {
	repo := NewInMemoryReportRepository()
	if repo.UpdateDataSource("not-there", &models.DataSource{Code: "y"}) {
		t.Fatal("update of a missing id must report false")
	}
	if repo.DeleteDataSource("not-there") {
		t.Fatal("delete of a missing id must report false")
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
