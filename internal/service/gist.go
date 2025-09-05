package service

import (
	"bytes"
	"database/sql"
	"fmt"

	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
	gonanoid "github.com/matoous/go-nanoid/v2"
	"github.com/mkozhukh/gist/internal/database"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
)

type GistService struct {
	repo     *database.GistRepository
	treeRepo *database.TreeRepository
	baseURL  string
	md       goldmark.Markdown
}

func NewGistService(repo *database.GistRepository, treeRepo *database.TreeRepository, baseURL string) *GistService {
	md := goldmark.New(
		goldmark.WithExtensions(
			highlighting.NewHighlighting(
				highlighting.WithStyle("github"),
				highlighting.WithFormatOptions(
					html.WithClasses(true),
				),
			),
		),
	)

	return &GistService{
		repo:     repo,
		treeRepo: treeRepo,
		baseURL:  baseURL,
		md:       md,
	}
}

func (s *GistService) CreateGist(content string) (string, error) {
	return s.CreateGistWithTree(content, nil, 0, nil)
}

func (s *GistService) CreateGistWithTree(content string, treeID *int, parentID int, title *string) (string, error) {
	uid, err := gonanoid.New(8)
	if err != nil {
		return "", fmt.Errorf("failed to generate UID: %w", err)
	}

	_, err = s.repo.Create(uid, content, treeID, parentID, title)
	if err != nil {
		return "", fmt.Errorf("failed to create gist: %w", err)
	}

	return fmt.Sprintf("%s/%s", s.baseURL, uid), nil
}

func (s *GistService) GetGist(uid string) (*database.Gist, error) {
	gist, err := s.repo.GetByUID(uid)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("gist not found")
		}
		return nil, fmt.Errorf("failed to get gist: %w", err)
	}

	return gist, nil
}

func (s *GistService) RenderMarkdown(content string) (string, error) {
	var buf bytes.Buffer
	if err := s.md.Convert([]byte(content), &buf); err != nil {
		return "", fmt.Errorf("failed to render markdown: %w", err)
	}
	return buf.String(), nil
}

func (s *GistService) GetStylesCSS() string {
	style := styles.Get("github")
	if style == nil {
		style = styles.Get("default")
	}

	formatter := html.New(html.WithClasses(true))
	var buf bytes.Buffer
	formatter.WriteCSS(&buf, style)
	return buf.String()
}

func (s *GistService) CreateTree(name *string) (string, error) {
	uid, err := gonanoid.New(8)
	if err != nil {
		return "", fmt.Errorf("failed to generate UID: %w", err)
	}

	if name == nil {
		stageName := "Stage 1"
		name = &stageName
	}

	tree, err := s.treeRepo.Create(uid, name)
	if err != nil {
		return "", fmt.Errorf("failed to create tree: %w", err)
	}

	return fmt.Sprintf("%s/tree/%s", s.baseURL, tree.UID), nil
}

func (s *GistService) GetTree(uid string) (*database.Tree, error) {
	tree, err := s.treeRepo.GetByUID(uid)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("tree not found")
		}
		return nil, fmt.Errorf("failed to get tree: %w", err)
	}
	return tree, nil
}

func (s *GistService) BuildTreeStructure(treeID int) ([]*database.GistNode, error) {
	gists, err := s.repo.GetTreeGists(treeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tree gists: %w", err)
	}

	nodeMap := make(map[int]*database.GistNode)
	var roots []*database.GistNode

	for _, gist := range gists {
		node := &database.GistNode{
			Gist:     *gist,
			Children: make([]*database.GistNode, 0),
		}
		nodeMap[gist.ID] = node

		if gist.ParentID == 0 {
			roots = append(roots, node)
		}
	}

	for _, gist := range gists {
		if gist.ParentID != 0 {
			if parent, exists := nodeMap[gist.ParentID]; exists {
				parent.Children = append(parent.Children, nodeMap[gist.ID])
			}
		}
	}

	return roots, nil
}
