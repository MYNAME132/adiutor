package memory

// MemoryType is the kind of a memory entry. The Bun service does not validate
// this value, so neither do we.
type MemoryType string

const (
	TypeFact       MemoryType = "fact"
	TypePattern    MemoryType = "pattern"
	TypePreference MemoryType = "preference"
)

// MemoryEntry is a stored memory, serialized with camelCase keys to match the
// original wire contract. The raw embedding vector is never returned.
type MemoryEntry struct {
	ID         string     `json:"id"`
	Type       MemoryType `json:"type"`
	Content    string     `json:"content"`
	Tags       []string   `json:"tags"`
	SessionID  *string    `json:"sessionId,omitempty"`
	SkillGroup *string    `json:"skillGroup,omitempty"`
	CreatedAt  string     `json:"createdAt"`
}
