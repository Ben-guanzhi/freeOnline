package repository

import (
	"testing"
	"time"

	"report-config/models"
)

// F2: characterization tests for report CRUD in memory mode. They pin the
// behaviour that existed before any refactor, so a future slice can change
// the storage backend without silently changing what the API returns.

func sampleReport(code, name string) *models.Report {
	return &models.Report{Code: code, Name: name, DataSource: "mysql", SQL: "SELECT 1"}
}

func TestMemoryReportRepositorySeededWithTwoReports(t *testing.T) {
	repo := NewInMemoryReportRepository()
	all := repo.GetAll()
	if len(all) != 2 {
		t.Fatalf("seeded reports = %d, want 2", len(all))
	}
	if all[0].Code != "REPORT001" || all[1].Code != "REPORT002" {
		t.Fatalf("seed reports = %+v", all)
	}
}

func TestMemoryReportCreateAssignIDAndPersists(t *testing.T) {
	repo := NewInMemoryReportRepository()
	report := sampleReport("R003", "第三张报表")
	before := time.Now()

	repo.Create(report)

	if report.ID == "" || report.CreatedAt.IsZero() || report.UpdatedAt.IsZero() {
		t.Fatalf("create did not stamp the report: %+v", report)
	}
	if report.CreatedAt.Before(before.Add(-time.Second)) {
		t.Fatalf("CreatedAt %v is older than the test start", report.CreatedAt)
	}
	got, ok := repo.GetByID(report.ID)
	if !ok || got.Code != "R003" {
		t.Fatalf("created report not found by id: %+v ok=%v", got, ok)
	}
	if all := repo.GetAll(); len(all) != 3 {
		t.Fatalf("reports after create = %d, want 3", len(all))
	}
}

func TestMemoryReportCreateIDCollisionStillExists(t *testing.T) {
	// Known defect (same root cause as data sources before F1.1): report IDs
	// still come from time.Now().UnixNano(), so two rapid creates can share an
	// id. In memory mode both entries are appended (GetByID then returns the
	// first), but on the MySQL path the second insert fails on the primary key
	// and is only logged. F1.1 fixed data-source IDs; report IDs remain a
	// documented defect for a future slice. This test records the current
	// memory-mode shape: both creates are stored even with colliding ids.
	repo := NewInMemoryReportRepository()
	a := sampleReport("A", "A")
	b := sampleReport("B", "B")
	repo.Create(a)
	repo.Create(b)
	if a.ID == b.ID {
		t.Logf("two rapid report creates share id %q (known UnixNano collision)", a.ID)
	}
	if all := repo.GetAll(); len(all) != 4 {
		t.Fatalf("reports after two creates = %d, want 4 (2 seed + 2 new)", len(all))
	}
}

func TestMemoryReportGetByIDAndCode(t *testing.T) {
	repo := NewInMemoryReportRepository()
	byID, ok := repo.GetByID("1")
	if !ok || byID.Code != "REPORT001" || byID.Name != "销售报表" {
		t.Fatalf("GetByID(1) = %+v ok=%v", byID, ok)
	}
	byCode, ok := repo.GetByCode("REPORT002")
	if !ok || byCode.ID != "2" || byCode.DataSource != "postgresql" {
		t.Fatalf("GetByCode(REPORT002) = %+v ok=%v", byCode, ok)
	}
	if _, ok := repo.GetByID("999"); ok {
		t.Fatal("GetByID of a missing id returned ok=true")
	}
	if _, ok := repo.GetByCode("MISSING"); ok {
		t.Fatal("GetByCode of a missing code returned ok=true")
	}
}

func TestMemoryReportUpdate(t *testing.T) {
	repo := NewInMemoryReportRepository()
	updated := sampleReport("R001-NEW", "改名后的销售报表")
	updated.SQL = "SELECT 2"

	if !repo.Update("1", updated) {
		t.Fatal("Update of an existing id returned false")
	}
	got, ok := repo.GetByID("1")
	if !ok {
		t.Fatal("updated report disappeared")
	}
	if got.Code != "R001-NEW" || got.SQL != "SELECT 2" {
		t.Fatalf("updated report = %+v", got)
	}
	// Update preserves CreatedAt (the memory path copies it from the old row).
	if got.CreatedAt.IsZero() {
		t.Fatal("update lost CreatedAt")
	}
	if repo.Update("does-not-exist", sampleReport("X", "X")) {
		t.Fatal("Update of a missing id returned true")
	}
}

func TestMemoryReportDelete(t *testing.T) {
	repo := NewInMemoryReportRepository()
	if !repo.Delete("1") {
		t.Fatal("Delete of an existing id returned false")
	}
	if _, ok := repo.GetByID("1"); ok {
		t.Fatal("deleted report still found by id")
	}
	if all := repo.GetAll(); len(all) != 1 {
		t.Fatalf("reports after delete = %d, want 1", len(all))
	}
	if repo.Delete("1") {
		t.Fatal("Delete of an already deleted id returned true")
	}
}

func TestMemoryReportUpdateByIDKeepsOriginalID(t *testing.T) {
	// The update path forces updatedReport.ID to the path id, even when the
	// caller supplied a different one. Pin that contract.
	repo := NewInMemoryReportRepository()
	updated := sampleReport("C", "C")
	updated.ID = "caller-supplied-id"
	repo.Update("2", updated)
	got, _ := repo.GetByID("2")
	if got.ID != "2" {
		t.Fatalf("update changed the id to %q, want the path id", got.ID)
	}
}
