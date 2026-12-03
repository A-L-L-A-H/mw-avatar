package store

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

func querySites(db *sql.DB) ([]model.Site, error) {
	rows, err := db.Query(`SELECT id, name, description, location, created_at, updated_at FROM sites`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sites := make([]model.Site, 0)
	for rows.Next() {
		var site model.Site
		if err := rows.Scan(&site.ID, &site.Name, &site.Description, &site.Location, &site.CreatedAt, &site.UpdatedAt); err != nil {
			return nil, err
		}
		sites = append(sites, site)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(sites, func(i, j int) bool {
		if sites[i].Name == sites[j].Name {
			return sites[i].ID < sites[j].ID
		}
		return sites[i].Name < sites[j].Name
	})
	return sites, nil
}

func normalizeTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	result := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		key := strings.ToLower(tag)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, tag)
	}
	sort.Slice(result, func(i, j int) bool { return strings.ToLower(result[i]) < strings.ToLower(result[j]) })
	return result
}

// ListSites returns sites sorted by name and then ID.
func (s *SQLiteStore) ListSites() []model.Site {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rows, err := s.db.Query(`SELECT id, name, description, location, created_at, updated_at FROM sites`)
	if err != nil {
		return []model.Site{}
	}
	defer rows.Close()

	sites := make([]model.Site, 0)
	for rows.Next() {
		var site model.Site
		if rows.Scan(&site.ID, &site.Name, &site.Description, &site.Location, &site.CreatedAt, &site.UpdatedAt) != nil {
			return []model.Site{}
		}
		sites = append(sites, site)
	}
	sort.Slice(sites, func(i, j int) bool {
		if sites[i].Name == sites[j].Name {
			return sites[i].ID < sites[j].ID
		}
		return sites[i].Name < sites[j].Name
	})
	return sites
}

// GetSite returns nil when the site does not exist.
func (s *SQLiteStore) GetSite(id string) (*model.Site, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var site model.Site
	err := s.db.QueryRow(`SELECT id, name, description, location, created_at, updated_at FROM sites WHERE id = ?`, id).
		Scan(&site.ID, &site.Name, &site.Description, &site.Location, &site.CreatedAt, &site.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get site: %w", err)
	}
	return &site, nil
}

// UpsertSite creates or updates a site while preserving its original creation time.
func (s *SQLiteStore) UpsertSite(site model.Site) (model.Site, error) {
	site.ID = strings.TrimSpace(site.ID)
	site.Name = strings.TrimSpace(site.Name)
	site.Description = strings.TrimSpace(site.Description)
	site.Location = strings.TrimSpace(site.Location)
	if site.ID == "" {
		return model.Site{}, errors.New("site id is required")
	}
	if site.Name == "" {
		return model.Site{}, errors.New("site name is required")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	var createdAt time.Time
	err := s.db.QueryRow(`SELECT created_at FROM sites WHERE id = ?`, site.ID).Scan(&createdAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return model.Site{}, fmt.Errorf("read existing site: %w", err)
	}
	if createdAt.IsZero() {
		createdAt = site.CreatedAt
		if createdAt.IsZero() {
			createdAt = now
		}
	}
	site.CreatedAt = createdAt
	site.UpdatedAt = now
	_, err = s.db.Exec(`
		INSERT INTO sites (id, name, description, location, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			description = excluded.description,
			location = excluded.location,
			updated_at = excluded.updated_at
	`, site.ID, site.Name, site.Description, site.Location, site.CreatedAt, site.UpdatedAt)
	if err != nil {
		return model.Site{}, fmt.Errorf("upsert site: %w", err)
	}
	return site, nil
}

// DeleteSite refuses to delete a site while routers still reference it.
func (s *SQLiteStore) DeleteSite(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM routers WHERE site_id = ?`, id).Scan(&count); err != nil {
		return false, fmt.Errorf("check site router assignments: %w", err)
	}
	if count > 0 {
		return false, errors.New("site has assigned routers; move or unassign them before deletion")
	}
	result, err := s.db.Exec(`DELETE FROM sites WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("delete site: %w", err)
	}
	affected, err := result.RowsAffected()
	return affected > 0, err
}

func (s *SQLiteStore) siteExistsLocked(id string) (bool, error) {
	if strings.TrimSpace(id) == "" {
		return true, nil
	}
	var exists int
	err := s.db.QueryRow(`SELECT 1 FROM sites WHERE id = ?`, id).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
