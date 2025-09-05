package handlers

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/charmbracelet/log"
	"github.com/go-chi/chi/v5"
	"github.com/mkozhukh/gist/internal/database"
	"github.com/mkozhukh/gist/internal/service"
)

//go:embed templates/*.html
var templateFS embed.FS

type GistHandler struct {
	service   *service.GistService
	templates *template.Template
}

func NewGistHandler(service *service.GistService) *GistHandler {
	templates := template.Must(template.ParseFS(templateFS, "templates/*.html"))
	return &GistHandler{
		service:   service,
		templates: templates,
	}
}

func (h *GistHandler) CreateGist(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Error("Failed to read request body", "error", err)
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	if len(body) == 0 {
		http.Error(w, "Empty content", http.StatusBadRequest)
		return
	}

	content := string(body)

	var treeID *int
	var parentID int
	var title *string

	if treeIDStr := r.URL.Query().Get("tree_id"); treeIDStr != "" {
		if id, err := strconv.Atoi(treeIDStr); err == nil {
			treeID = &id
		}
	}

	if parentIDStr := r.URL.Query().Get("parent_id"); parentIDStr != "" {
		if id, err := strconv.Atoi(parentIDStr); err == nil {
			parentID = id
		}
	}

	if titleStr := r.URL.Query().Get("title"); titleStr != "" {
		decoded, err := url.QueryUnescape(titleStr)
		if err == nil {
			title = &decoded
		}
	}

	gistURL, err := h.service.CreateGistWithTree(content, treeID, parentID, title)
	if err != nil {
		log.Error("Failed to create gist", "error", err)
		http.Error(w, "Failed to create gist", http.StatusInternalServerError)
		return
	}

	response := map[string]string{"url": gistURL}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *GistHandler) Favicon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/x-icon")
	w.WriteHeader(http.StatusNoContent)
}

func (h *GistHandler) GetGist(w http.ResponseWriter, r *http.Request) {
	uid := chi.URLParam(r, "uid")
	if uid == "" {
		http.Error(w, "Missing gist ID", http.StatusBadRequest)
		return
	}

	isMarkdown := strings.HasSuffix(uid, ".md")
	if isMarkdown {
		uid = strings.TrimSuffix(uid, ".md")
	}

	gist, err := h.service.GetGist(uid)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, "Gist not found", http.StatusNotFound)
			return
		}
		log.Error("Failed to get gist", "error", err, "uid", uid)
		http.Error(w, "Failed to get gist", http.StatusInternalServerError)
		return
	}

	if isMarkdown {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(gist.Content))
		return
	}

	html, err := h.service.RenderMarkdown(gist.Content)
	if err != nil {
		log.Error("Failed to render markdown", "error", err, "uid", uid)
		http.Error(w, "Failed to render markdown", http.StatusInternalServerError)
		return
	}

	data := struct {
		Title     string
		StylesCSS template.CSS
		Content   template.HTML
	}{
		Title:     fmt.Sprintf("Gist %s", uid),
		StylesCSS: template.CSS(h.service.GetStylesCSS()),
		Content:   template.HTML(html),
	}

	var buf bytes.Buffer
	if err := h.templates.ExecuteTemplate(&buf, "page.html", data); err != nil {
		log.Error("Failed to execute template", "error", err, "uid", uid)
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

func (h *GistHandler) CreateTree(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	var treeName *string
	if name != "" {
		decoded, err := url.QueryUnescape(name)
		if err == nil {
			treeName = &decoded
		}
	}

	treeURL, err := h.service.CreateTree(treeName)
	if err != nil {
		log.Error("Failed to create tree", "error", err)
		http.Error(w, "Failed to create tree", http.StatusInternalServerError)
		return
	}

	response := map[string]string{"url": treeURL}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *GistHandler) GetTree(w http.ResponseWriter, r *http.Request) {
	uid := chi.URLParam(r, "uid")
	if uid == "" {
		http.Error(w, "Missing tree ID", http.StatusBadRequest)
		return
	}

	tree, err := h.service.GetTree(uid)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, "Tree not found", http.StatusNotFound)
			return
		}
		log.Error("Failed to get tree", "error", err, "uid", uid)
		http.Error(w, "Failed to get tree", http.StatusInternalServerError)
		return
	}

	nodes, err := h.service.BuildTreeStructure(tree.ID)
	if err != nil {
		log.Error("Failed to build tree structure", "error", err, "tree_id", tree.ID)
		http.Error(w, "Failed to build tree structure", http.StatusInternalServerError)
		return
	}

	treeName := "Unnamed Tree"
	if tree.Name != nil {
		treeName = *tree.Name
	}

	treeContent := h.renderTreeNodes(nodes)
	footerContent := ""
	if len(nodes) > 0 {
		footerContent = `<div style="margin-top: 30px; padding-top: 20px; border-top: 1px solid #e1e4e8; color: #666; font-size: 0.9em;">
			Click on any node to view its content. This tree represents your data processing pipeline structure.
		</div>`
	}

	data := struct {
		TreeName      string
		TreeUID       string
		NodeCount     int
		TreeContent   template.HTML
		FooterContent template.HTML
	}{
		TreeName:      treeName,
		TreeUID:       tree.UID,
		NodeCount:     h.countNodes(nodes),
		TreeContent:   template.HTML(treeContent),
		FooterContent: template.HTML(footerContent),
	}

	var buf bytes.Buffer
	if err := h.templates.ExecuteTemplate(&buf, "tree.html", data); err != nil {
		log.Error("Failed to execute template", "error", err, "uid", uid)
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

func (h *GistHandler) renderTreeNodes(nodes []*database.GistNode) string {
	if len(nodes) == 0 {
		return `<div class="empty-tree">This tree is empty. Add some gists to visualize your data processing pipeline.</div>`
	}

	var html strings.Builder
	html.WriteString("<ul class='tree-level'>")

	for _, node := range nodes {
		html.WriteString(h.renderSingleNode(node))
	}

	html.WriteString("</ul>")
	return html.String()
}

func (h *GistHandler) renderSingleNode(node *database.GistNode) string {
	title := "Untitled"
	if node.Title != nil {
		title = *node.Title
	}

	data := struct {
		UID      string
		Title    string
		Children template.HTML
	}{
		UID:   node.UID,
		Title: title,
	}

	if len(node.Children) > 0 {
		var childrenHTML strings.Builder
		childrenHTML.WriteString("<ul class='tree-level'>")
		for _, child := range node.Children {
			childrenHTML.WriteString(h.renderSingleNode(child))
		}
		childrenHTML.WriteString("</ul>")
		data.Children = template.HTML(childrenHTML.String())
	}

	var buf bytes.Buffer
	if err := h.templates.ExecuteTemplate(&buf, "tree-node.html", data); err != nil {
		log.Error("Failed to execute node template", "error", err, "uid", node.UID)
		return fmt.Sprintf(`<li class="tree-node">Error rendering node %s</li>`, node.UID)
	}

	return buf.String()
}

func (h *GistHandler) countNodes(nodes []*database.GistNode) int {
	count := len(nodes)
	for _, node := range nodes {
		count += h.countNodes(node.Children)
	}
	return count
}
