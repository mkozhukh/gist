package database

import "time"

type Tree struct {
	ID        int       `db:"id" json:"id"`
	UID       string    `db:"uid" json:"uid"`
	Name      *string   `db:"name" json:"name"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type Gist struct {
	ID        int       `db:"id" json:"id"`
	UID       string    `db:"uid" json:"uid"`
	Content   string    `db:"content" json:"content"`
	TreeID    *int      `db:"tree_id" json:"tree_id"`
	ParentID  int       `db:"parent_id" json:"parent_id"`
	Title     *string   `db:"title" json:"title"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type GistNode struct {
	Gist
	Children []*GistNode `json:"children"`
}
