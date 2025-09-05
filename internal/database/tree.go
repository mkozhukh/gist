package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

type TreeRepository struct {
	db *sqlx.DB
}

func NewTreeRepository(db *sqlx.DB) *TreeRepository {
	return &TreeRepository{db: db}
}

func (r *TreeRepository) Create(uid string, name *string) (*Tree, error) {
	query := `INSERT INTO trees (uid, name) VALUES (?, ?) RETURNING id, uid, name, created_at`

	var tree Tree
	err := r.db.Get(&tree, query, uid, name)
	if err != nil {
		return nil, fmt.Errorf("failed to create tree: %w", err)
	}

	return &tree, nil
}

func (r *TreeRepository) GetByUID(uid string) (*Tree, error) {
	query := `SELECT id, uid, name, created_at FROM trees WHERE uid = ?`

	var tree Tree
	err := r.db.Get(&tree, query, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to get tree by uid: %w", err)
	}

	return &tree, nil
}

func (r *TreeRepository) GetByID(id int) (*Tree, error) {
	query := `SELECT id, uid, name, created_at FROM trees WHERE id = ?`

	var tree Tree
	err := r.db.Get(&tree, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get tree by id: %w", err)
	}

	return &tree, nil
}
