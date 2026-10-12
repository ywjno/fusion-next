package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func openRepairTestStore(t *testing.T, schemaSQL string) *Store {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.Exec(schemaSQL); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	return &Store{db: db}
}

func assertVersions(t *testing.T, s *Store, want map[int]bool) {
	t.Helper()
	applied, err := s.getAppliedVersions()
	if err != nil {
		t.Fatalf("getAppliedVersions: %v", err)
	}
	if len(applied) != len(want) {
		t.Fatalf("versions = %v, want %v", applied, want)
	}
	for version := range want {
		if !applied[version] {
			t.Fatalf("versions = %v, want %v", applied, want)
		}
	}
}

func TestRepairLegacyForkFullContentMigrationRemapsVersion6(t *testing.T) {
	s := openRepairTestStore(t, `
		CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY);
		CREATE TABLE feeds (id INTEGER PRIMARY KEY, auto_fetch_full_content INTEGER DEFAULT 0);
		CREATE TABLE groups (id INTEGER PRIMARY KEY, auto_fetch_full_content INTEGER DEFAULT 0);
		CREATE TABLE items (id INTEGER PRIMARY KEY, full_content TEXT);
		INSERT INTO schema_migrations (version) VALUES (1), (2), (3), (4), (5), (6);
	`)

	if err := s.repairLegacyForkFullContentMigration(); err != nil {
		t.Fatalf("repair: %v", err)
	}
	want := map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true, 14: true}
	assertVersions(t, s, want)

	if err := s.repairLegacyForkFullContentMigration(); err != nil {
		t.Fatalf("second repair: %v", err)
	}
	assertVersions(t, s, want)
}

func TestRepairLegacyForkFullContentMigrationKeepsVersion6WhenRefreshExists(t *testing.T) {
	s := openRepairTestStore(t, `
		CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY);
		CREATE TABLE feeds (
			id INTEGER PRIMARY KEY,
			auto_fetch_full_content INTEGER DEFAULT 0,
			refresh_interval_seconds INTEGER DEFAULT NULL
		);
		CREATE TABLE groups (id INTEGER PRIMARY KEY, auto_fetch_full_content INTEGER DEFAULT 0);
		CREATE TABLE items (id INTEGER PRIMARY KEY, full_content TEXT);
		INSERT INTO schema_migrations (version) VALUES (1), (2), (3), (4), (5), (6);
	`)

	if err := s.repairLegacyForkFullContentMigration(); err != nil {
		t.Fatalf("repair: %v", err)
	}
	assertVersions(t, s, map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true, 6: true, 14: true})
}

func TestRepairLegacyForkFullContentMigrationRecordsExistingColumns(t *testing.T) {
	s := openRepairTestStore(t, `
		CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY);
		CREATE TABLE feeds (id INTEGER PRIMARY KEY, auto_fetch_full_content INTEGER DEFAULT 0);
		CREATE TABLE groups (id INTEGER PRIMARY KEY, auto_fetch_full_content INTEGER DEFAULT 0);
		CREATE TABLE items (id INTEGER PRIMARY KEY, full_content TEXT);
		INSERT INTO schema_migrations (version) VALUES (1), (2), (3), (4), (5);
	`)

	if err := s.repairLegacyForkFullContentMigration(); err != nil {
		t.Fatalf("repair: %v", err)
	}
	assertVersions(t, s, map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true, 14: true})
}

func TestRepairLegacyForkFullContentMigrationFreshDBNoop(t *testing.T) {
	s := openRepairTestStore(t, `CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY)`)

	if err := s.repairLegacyForkFullContentMigration(); err != nil {
		t.Fatalf("repair fresh db: %v", err)
	}
	assertVersions(t, s, map[int]bool{})
}
