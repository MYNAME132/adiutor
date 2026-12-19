package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// isTrustedPath returns true when path is within one of the trusted folders.
// If no trusted folders are configured, all paths are allowed.
func isTrustedPath(path string, folders []string) bool {
	if len(folders) == 0 {
		return true
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	for _, f := range folders {
		clean := filepath.Clean(f)
		if abs == clean || strings.HasPrefix(abs, clean+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// readFileTool

type readFileTool struct {
	trustedFolders []string
	maxChars       int
}

func NewReadFileTool(trustedFolders []string, maxChars int) Tool {
	return &readFileTool{trustedFolders: trustedFolders, maxChars: maxChars}
}

func (t *readFileTool) Name() string        { return "read_file" }
func (t *readFileTool) Description() string {
	return "Read the contents of a file at the given path. Large files are returned in chunks — only request additional chunks if the answer requires information not visible in the current chunk."
}
func (t *readFileTool) Parameters() JSONSchema {
	return JSONSchema{
		Type: "object",
		Properties: map[string]JSONSchemaProperty{
			"path":   {Type: "string", Description: "Absolute or relative file path"},
			"offset": {Type: "integer", Description: "Character offset to start reading from (default 0). Use when a previous read was truncated."},
		},
		Required: []string{"path"},
	}
}

func (t *readFileTool) Execute(_ context.Context, args map[string]any) (string, error) {
	path, _ := args["path"].(string)
	if !isTrustedPath(path, t.trustedFolders) {
		return fmt.Sprintf("error: path %q is outside trusted folders", path), nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Sprintf("error reading file: %v", err), nil
	}

	content := string(data)
	total := len(content)

	offset := 0
	if v, ok := args["offset"].(float64); ok {
		offset = int(v)
	}
	if offset < 0 {
		offset = 0
	}
	if offset > total {
		offset = total
	}
	content = content[offset:]

	if t.maxChars > 0 && len(content) > t.maxChars {
		numChunks := (total + t.maxChars - 1) / t.maxChars
		currentChunk := (offset / t.maxChars) + 1
		end := t.maxChars
		return content[:end] + fmt.Sprintf(
			"\n[Chunk %d of %d — chars %d–%d of %d. Next offset=%d.]",
			currentChunk, numChunks, offset, offset+end, total, offset+end,
		), nil
	}
	return content, nil
}

// writeFileTool

type writeFileTool struct {
	trustedFolders []string
}

func NewWriteFileTool(trustedFolders []string) Tool {
	return &writeFileTool{trustedFolders: trustedFolders}
}

func (t *writeFileTool) Name() string { return "write_file" }
func (t *writeFileTool) Description() string {
	return "Write content to a file, creating it if it does not exist."
}
func (t *writeFileTool) Parameters() JSONSchema {
	return JSONSchema{
		Type: "object",
		Properties: map[string]JSONSchemaProperty{
			"path":    {Type: "string", Description: "File path to write to"},
			"content": {Type: "string", Description: "Content to write"},
		},
		Required: []string{"path", "content"},
	}
}

func (t *writeFileTool) Execute(_ context.Context, args map[string]any) (string, error) {
	path, _ := args["path"].(string)
	content, _ := args["content"].(string)
	if !isTrustedPath(path, t.trustedFolders) {
		return fmt.Sprintf("error: path %q is outside trusted folders", path), nil
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Sprintf("error writing file: %v", err), nil
	}
	return fmt.Sprintf("Written to %s", path), nil
}

// listDirTool

type listDirTool struct {
	trustedFolders []string
}

func NewListDirTool(trustedFolders []string) Tool { return &listDirTool{trustedFolders: trustedFolders} }

func (t *listDirTool) Name() string        { return "list_dir" }
func (t *listDirTool) Description() string { return "List files and directories at the given path." }
func (t *listDirTool) Parameters() JSONSchema {
	return JSONSchema{
		Type: "object",
		Properties: map[string]JSONSchemaProperty{
			"path": {Type: "string", Description: "Directory path to list"},
		},
		Required: []string{"path"},
	}
}

func (t *listDirTool) Execute(_ context.Context, args map[string]any) (string, error) {
	path, _ := args["path"].(string)
	if !isTrustedPath(path, t.trustedFolders) {
		return fmt.Sprintf("error: path %q is outside trusted folders", path), nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return fmt.Sprintf("error listing directory: %v", err), nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		names = append(names, name)
	}
	return strings.Join(names, "\n"), nil
}
