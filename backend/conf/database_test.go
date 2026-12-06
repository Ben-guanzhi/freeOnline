package conf

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

// Characterization tests for the connection layer: the DSN builders are pure
// string formatters whose exact shapes are load-bearing (a regression here
// breaks connections silently), and GetDatabaseConnection opens connections
// lazily - a wrong host surfaces only at first use, never at Open.

func testConfig() *Config {
	return &Config{
		Database: DatabaseConf{
			SQLite:   SQLiteConfig{Path: "/tmp/app.db"},
			MySQL:    MySQLConfig{Host: "db.local", Port: "3307", Username: "user1", Password: "pw1", Database: "appdb"},
			Oracle:   OracleConfig{Host: "ora.local", Port: "1521", Username: "scott", Password: "tiger", ServiceName: "ORCLPDB"},
			Postgres: PostgresConfig{Host: "pg.local", Port: "5433", Username: "pgu", Password: "pgp", Database: "pgdb", SSLMode: "disable"},
		},
	}
}

func TestDSNFormatters(t *testing.T) {
	cfg := testConfig()

	if got := GetMySQLDSN(cfg); got != "user1:pw1@tcp(db.local:3307)/appdb?charset=utf8mb4&parseTime=True&loc=Local" {
		t.Errorf("GetMySQLDSN = %q", got)
	}
	if got := GetPostgresDSN(cfg); got != "host=pg.local port=5433 user=pgu password=pgp dbname=pgdb sslmode=disable" {
		t.Errorf("GetPostgresDSN = %q", got)
	}
	if got := GetOracleDSN(cfg); got != "scott/tiger@ora.local:1521/ORCLPDB" {
		t.Errorf("GetOracleDSN = %q", got)
	}
	if got := GetSQLiteDSN(cfg); got != "/tmp/app.db" {
		t.Errorf("GetSQLiteDSN = %q", got)
	}
}

// The SQLite path is the only connection that can be fully verified without an
// external server: open it, ping it, confirm the file is usable.
func TestGetDatabaseConnectionSQLiteWorks(t *testing.T) {
	cfg := testConfig()
	cfg.Database.SQLite.Path = filepath.Join(t.TempDir(), "app.db")

	db, err := GetDatabaseConnection(cfg, "sqlite")
	if err != nil {
		t.Fatalf("sqlite open: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("sqlite ping: %v", err)
	}
	if _, err := db.Exec("CREATE TABLE IF NOT EXISTS probe (id INTEGER)"); err != nil {
		t.Fatalf("sqlite exec: %v", err)
	}
}

// Connections are opened lazily: MySQL/Postgres targets that do not exist
// still produce a handle without an error at Open time. The failure surfaces
// at first use, which is a property the callers rely on when they report data
// sources before any query runs.
func TestGetDatabaseConnectionLazyForRemoteTypes(t *testing.T) {
	cfg := testConfig()
	for _, dbType := range []string{"mysql", "postgres", "postgresql"} {
		db, err := GetDatabaseConnection(cfg, dbType)
		if err != nil {
			t.Errorf("%s: lazy open returned an error: %v", dbType, err)
			continue
		}
		if db == nil {
			t.Errorf("%s: lazy open returned a nil handle", dbType)
			continue
		}
		db.Close()
	}
}

// KNOWN ISSUE (discovered by these tests, intentionally not fixed in F1):
// conf/database.go calls sql.Open("ora", ...) but go-ora v2 registers its
// driver as "oracle", so the oracle branch fails at Open with
// `unknown driver "ora"` - the Oracle path has never been usable. Pinned as
// fact; a future slice must align the driver name.
func TestGetDatabaseConnectionOracleOpenFailsOnDriverName(t *testing.T) {
	cfg := testConfig()
	db, err := GetDatabaseConnection(cfg, "oracle")
	if err == nil {
		db.Close()
		t.Fatal("the oracle branch unexpectedly opened; the known issue may be fixed - update this test")
	}
	if !strings.Contains(err.Error(), `unknown driver "ora"`) {
		t.Fatalf("error = %v, want the unknown-driver message", err)
	}
}

// The type matching is case-insensitive.
func TestGetDatabaseConnectionAcceptsMixedCaseSQLite(t *testing.T) {
	cfg := testConfig()
	cfg.Database.SQLite.Path = filepath.Join(t.TempDir(), "app.db")
	db, err := GetDatabaseConnection(cfg, "SQLite")
	if err != nil {
		t.Fatalf("mixed-case type rejected: %v", err)
	}
	db.Close()
}

func TestGetDatabaseConnectionRejectsUnknownType(t *testing.T) {
	cfg := testConfig()
	db, err := GetDatabaseConnection(cfg, "mongodb")
	if err == nil {
		db.Close()
		t.Fatal("an unknown database type must be an error")
	}
	if !strings.Contains(err.Error(), "unsupported database type: mongodb") {
		t.Fatalf("error = %v, want the unsupported-type message", err)
	}
}

// Ping on an unreachable MySQL confirms failures surface at use, not at open.
func TestUnreachableMySQLSurfacesAtPing(t *testing.T) {
	cfg := testConfig()
	db, err := GetDatabaseConnection(cfg, "mysql")
	if err != nil {
		t.Fatalf("lazy open: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err == nil {
		t.Skip("a MySQL server is actually reachable on db.local:3307 - environment-dependent, not a product assertion")
	}
}

// The opened handle is a plain *sql.DB: repositories receive it and run their
// own SQL, so the type must not be wrapped.
func TestGetDatabaseConnectionReturnsDatabaseSQLHandle(t *testing.T) {
	cfg := testConfig()
	cfg.Database.SQLite.Path = filepath.Join(t.TempDir(), "app.db")
	db, err := GetDatabaseConnection(cfg, "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var probe *sql.DB = db
	_ = probe
}
