ALTER TABLE gists ADD COLUMN tree_id INTEGER REFERENCES trees(id);
ALTER TABLE gists ADD COLUMN parent_id INTEGER DEFAULT 0;
ALTER TABLE gists ADD COLUMN title TEXT;

CREATE INDEX IF NOT EXISTS idx_gists_tree_id ON gists(tree_id);
CREATE INDEX IF NOT EXISTS idx_gists_parent_id ON gists(parent_id);