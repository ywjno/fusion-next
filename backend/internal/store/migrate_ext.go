package store

import (
	"database/sql"
	"fmt"
	"log/slog"
)

const (
	legacyForkFullContentVersion = 6
	forkFullContentVersion       = 14
)

func (s *Store) repairLegacyForkFullContentMigration() error {
	hasFeeds, err := tableExistsDB(s.db, "feeds")
	if err != nil {
		return fmt.Errorf("check feeds table: %w", err)
	}
	if !hasFeeds {
		return nil
	}

	hasFeedAutoFetch, err := columnExistsDB(s.db, "feeds", "auto_fetch_full_content")
	if err != nil {
		return fmt.Errorf("check feeds.auto_fetch_full_content: %w", err)
	}
	hasGroupAutoFetch, err := columnExistsDB(s.db, "groups", "auto_fetch_full_content")
	if err != nil {
		return fmt.Errorf("check groups.auto_fetch_full_content: %w", err)
	}
	hasItemFullContent, err := columnExistsDB(s.db, "items", "full_content")
	if err != nil {
		return fmt.Errorf("check items.full_content: %w", err)
	}
	if !hasFeedAutoFetch || !hasGroupAutoFetch || !hasItemFullContent {
		return nil
	}

	var hasVersion6, hasVersion14 bool
	if err := s.db.QueryRow(`
		SELECT
			EXISTS(SELECT 1 FROM schema_migrations WHERE version = :legacy),
			EXISTS(SELECT 1 FROM schema_migrations WHERE version = :current)
	`,
		sql.Named("legacy", legacyForkFullContentVersion),
		sql.Named("current", forkFullContentVersion),
	).Scan(&hasVersion6, &hasVersion14); err != nil {
		return fmt.Errorf("check migration versions: %w", err)
	}
	if hasVersion14 {
		return nil
	}

	if !hasVersion6 {
		if _, err := s.db.Exec(
			"INSERT OR IGNORE INTO schema_migrations (version) VALUES (:current)",
			sql.Named("current", forkFullContentVersion),
		); err != nil {
			return fmt.Errorf("record migration version: %w", err)
		}
		slog.Info("recorded existing fork full-content migration", "version", forkFullContentVersion)
		return nil
	}

	hasRefreshInterval, err := columnExistsDB(s.db, "feeds", "refresh_interval_seconds")
	if err != nil {
		return fmt.Errorf("check feeds.refresh_interval_seconds: %w", err)
	}
	if hasRefreshInterval {
		if _, err := s.db.Exec(
			"INSERT OR IGNORE INTO schema_migrations (version) VALUES (:current)",
			sql.Named("current", forkFullContentVersion),
		); err != nil {
			return fmt.Errorf("record migration version: %w", err)
		}
		slog.Info("recorded existing fork full-content migration", "version", forkFullContentVersion)
		return nil
	}

	if _, err := s.db.Exec(
		"UPDATE schema_migrations SET version = :current WHERE version = :legacy",
		sql.Named("current", forkFullContentVersion),
		sql.Named("legacy", legacyForkFullContentVersion),
	); err != nil {
		return fmt.Errorf("remap legacy fork migration: %w", err)
	}
	slog.Info(
		"remapped legacy fork migration",
		"from", legacyForkFullContentVersion,
		"to", forkFullContentVersion,
	)
	return nil
}
