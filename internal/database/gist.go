package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

type GistRepository struct {
	db *sqlx.DB
}

func NewGistRepository(db *sqlx.DB) *GistRepository {
	return &GistRepository{db: db}
}

func (r *GistRepository) Create(uid, content string, treeID *int, parentID int, title *string) (*Gist, error) {
	query := `INSERT INTO gists (uid, content, tree_id, parent_id, title) VALUES (?, ?, ?, ?, ?) RETURNING id, uid, content, tree_id, parent_id, title, created_at`

	var gist Gist
	err := r.db.Get(&gist, query, uid, content, treeID, parentID, title)
	if err != nil {
		return nil, fmt.Errorf("failed to create gist: %w", err)
	}

	return &gist, nil
}

func (r *GistRepository) GetByUID(uid string) (*Gist, error) {
	query := `SELECT id, uid, content, tree_id, parent_id, title, created_at FROM gists WHERE uid = ?`

	var gist Gist
	err := r.db.Get(&gist, query, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to get gist by uid: %w", err)
	}

	return &gist, nil
}

func (r *GistRepository) GetTreeGists(treeID int) ([]*Gist, error) {
	query := `SELECT id, uid, content, tree_id, parent_id, title, created_at FROM gists WHERE tree_id = ? ORDER BY parent_id, created_at`

	var gists []*Gist
	err := r.db.Select(&gists, query, treeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tree gists: %w", err)
	}

	return gists, nil
}
