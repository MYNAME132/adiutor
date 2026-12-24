package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
)

type seedEntry struct {
	Type       string   `json:"type"`
	Content    string   `json:"content"`
	Tags       []string `json:"tags"`
	SkillGroup string   `json:"skillGroup"`
}

type saveRequest struct {
	Op    string    `json:"op"`
	Entry seedEntry `json:"entry"`
}

type saveResponse struct {
	Ok    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

type searchRequest struct {
	Op        string  `json:"op"`
	Query     string  `json:"query"`
	TopK      int     `json:"topK"`
	Threshold float64 `json:"threshold"`
}

type searchResponse struct {
	Ok   bool            `json:"ok"`
	Data json.RawMessage `json:"data"`
}

var seeds = []seedEntry{
	// read
	{
		Type:       "pattern",
		SkillGroup: "read",
		Tags:       []string{"tool-selection", "read"},
		Content:    "Use the Read tool not cat, head, or tail to read files. Reserve Bash for shell-only operations.",
	},
	{
		Type:       "pattern",
		SkillGroup: "read",
		Tags:       []string{"read", "chunking"},
		Content:    "When reading a large file supply limit and offset to Read. Aim for chunks of 150-200 lines.",
	},
	{
		Type:       "pattern",
		SkillGroup: "read",
		Tags:       []string{"read", "entity-first"},
		Content:    "Read entity.go or types.go for a module before reading service.go. Data shapes make the logic legible.",
	},
	{
		Type:       "pattern",
		SkillGroup: "read",
		Tags:       []string{"read", "prohibited"},
		Content:    "Never use cat, head, tail, sed, awk, or echo to read file contents.",
	},

	// search
	{
		Type:       "pattern",
		SkillGroup: "search",
		Tags:       []string{"search", "find"},
		Content:    "Find files by name: find <dir> -name '<pattern>' -type f. Never search from / — always from a specific directory.",
	},
	{
		Type:       "pattern",
		SkillGroup: "search",
		Tags:       []string{"search", "naming"},
		Content:    "When a file is not found try naming variants: snake_case, camelCase, kebab-case, singular, plural.",
	},
	{
		Type:       "pattern",
		SkillGroup: "search",
		Tags:       []string{"search", "grep", "definitions"},
		Content:    "Find a Go function definition: grep -rn '^func.*Name' . The ^func anchor avoids matching call sites.",
	},
	{
		Type:       "pattern",
		SkillGroup: "search",
		Tags:       []string{"search", "grep", "callers"},
		Content:    "Find all callers: grep -rn 'FunctionName(' . --include='*.go'",
	},
	{
		Type:       "pattern",
		SkillGroup: "search",
		Tags:       []string{"search", "grep", "types"},
		Content:    "Find a struct or interface: grep -rn '^type Name' . For interface checks also search '_ Name ='.",
	},
	{
		Type:       "pattern",
		SkillGroup: "search",
		Tags:       []string{"search", "case-insensitive"},
		Content:    "When a symbol is not found try: grep -rni 'name' . PascalCase exported names differ from file names.",
	},
	{
		Type:       "pattern",
		SkillGroup: "search",
		Tags:       []string{"search", "partial"},
		Content:    "When a file is not found where expected: find . -name '*keyword*' -type f for a partial match.",
	},
	{
		Type:       "pattern",
		SkillGroup: "search",
		Tags:       []string{"search", "shared"},
		Content:    "When a symbol is missing from the main module check internal/, pkg/, common/, shared/ before concluding it doesn't exist.",
	},

	// navigate
	{
		Type:       "pattern",
		SkillGroup: "navigate",
		Tags:       []string{"navigate", "go", "entry-point"},
		Content:    "Start at main.go. Trace: entity → repository → service → dispatcher. Each layer has one responsibility.",
	},
	{
		Type:       "pattern",
		SkillGroup: "navigate",
		Tags:       []string{"navigate", "go", "modules"},
		Content:    "In internal/<module>/ each module owns entity.go, repository.go, service.go. The dispatcher is the only file that imports across modules.",
	},
	{
		Type:       "pattern",
		SkillGroup: "navigate",
		Tags:       []string{"navigate", "go", "mod"},
		Content:    "Read go.mod first to get the module name and understand import paths.",
	},
	{
		Type:       "pattern",
		SkillGroup: "navigate",
		Tags:       []string{"navigate", "go", "exports"},
		Content:    "List a module's public API: grep -rn '^func [A-Z]\\|^type [A-Z]' internal/<module>/",
	},
	{
		Type:       "pattern",
		SkillGroup: "navigate",
		Tags:       []string{"navigate", "api", "structure"},
		Content:    "Standard API layer order: controller receives request → validates with DTO → calls service method → service calls repository → repository runs SQL.",
	},
	{
		Type:       "pattern",
		SkillGroup: "navigate",
		Tags:       []string{"navigate", "api", "trace"},
		Content:    "To trace CreateUser: controller calls service.CreateUser(dto CreateUserDto) → service calls repo.Insert() → repo runs INSERT SQL returning the entity.",
	},
	{
		Type:       "pattern",
		SkillGroup: "navigate",
		Tags:       []string{"navigate", "dependency"},
		Content:    "If a type is not in the main module check go.mod for the import path then look in vendor/ or the Go module cache.",
	},

	// track
	{
		Type:       "pattern",
		SkillGroup: "track",
		Tags:       []string{"track", "git", "history"},
		Content:    "File history: git log --oneline --follow -- <file>. --follow tracks across renames.",
	},
	{
		Type:       "pattern",
		SkillGroup: "track",
		Tags:       []string{"track", "git", "blame"},
		Content:    "Last change to a line: git blame -L <start>,<end> <file>. Pass the hash to git show <hash> for context.",
	},
	{
		Type:       "pattern",
		SkillGroup: "track",
		Tags:       []string{"track", "git", "diff"},
		Content:    "Changes between refs: git diff <ref1>..<ref2> -- <path>. Add --name-only for file list only.",
	},
	{
		Type:       "pattern",
		SkillGroup: "track",
		Tags:       []string{"track", "git", "find-rename"},
		Content:    "If a symbol is gone try: git log -S 'SymbolName' to find the commit that removed or renamed it.",
	},

	// write
	{
		Type:       "pattern",
		SkillGroup: "write",
		Tags:       []string{"write", "tool-selection"},
		Content:    "Edit existing files with the Edit tool. Use Write only for new files or complete rewrites. Never use echo or sed to modify file contents.",
	},
}

func main() {
	dryRun := flag.Bool("dry-run", false, "print seed entries without connecting")
	force := flag.Bool("force", false, "skip duplicate guard")
	flag.Parse()

	if *dryRun {
		for i, s := range seeds {
			b, _ := json.MarshalIndent(saveRequest{Op: "save", Entry: s}, "", "  ")
			fmt.Printf("[%02d/%d] %s\n%s\n\n", i+1, len(seeds), s.SkillGroup, b)
		}
		return
	}

	host := "localhost"
	port := "3100"
	if v := os.Getenv("KENOBI_HOST"); v != "" {
		host = v
	}
	if v := os.Getenv("KENOBI_PORT"); v != "" {
		port = v
	}
	addr := net.JoinHostPort(host, port)

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to connect to %s: %v\n", addr, err)
		os.Exit(1)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)

	if !*force {
		check, _ := json.Marshal(searchRequest{
			Op:        "search",
			Query:     "use Read tool not cat head tail",
			TopK:      1,
			Threshold: 0.95,
		})
		conn.Write(append(check, '\n'))
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintf(os.Stderr, "read error during duplicate check: %v\n", err)
			os.Exit(1)
		}
		var sr searchResponse
		if err := json.Unmarshal([]byte(line), &sr); err == nil && sr.Ok {
			var results []json.RawMessage
			if json.Unmarshal(sr.Data, &results) == nil && len(results) > 0 {
				fmt.Fprintln(os.Stderr, "seed data already exists. use --force to insert anyway.")
				os.Exit(0)
			}
		}
	}

	inserted := 0
	failed := 0

	for i, s := range seeds {
		req, _ := json.Marshal(saveRequest{Op: "save", Entry: s})
		conn.Write(append(req, '\n'))

		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintf(os.Stderr, "[%02d/%d] FAIL (read error: %v) — %s\n", i+1, len(seeds), err, truncate(s.Content, 60))
			failed++
			continue
		}

		var resp saveResponse
		if err := json.Unmarshal([]byte(line), &resp); err != nil {
			fmt.Fprintf(os.Stderr, "[%02d/%d] FAIL (bad response) — %s\n", i+1, len(seeds), truncate(s.Content, 60))
			failed++
			continue
		}

		if !resp.Ok {
			fmt.Fprintf(os.Stderr, "[%02d/%d] FAIL (%s) — %s\n", i+1, len(seeds), resp.Error, truncate(s.Content, 60))
			failed++
			continue
		}

		fmt.Printf("[%02d/%d] ok   %-10s — %s\n", i+1, len(seeds), s.SkillGroup, truncate(s.Content, 60))
		inserted++
	}

	fmt.Printf("\nSeed complete: %d inserted, %d failed.\n", inserted, failed)
	if failed > 0 {
		os.Exit(1)
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
