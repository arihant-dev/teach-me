// Package chunker splits Markdown files into context-sized passages with
// heading metadata attached.
// TODO(P3.1): implement file walker, front-matter stripper, and chunk splitter.
package chunker

// Chunk represents a single passage of Markdown text with provenance.
type Chunk struct {
	Text    string // the raw text of the chunk
	Source  string // absolute file path
	Heading string // nearest parent heading, empty if none
}

// ChunkConfig controls how Markdown is split.
type ChunkConfig struct {
	ChunkSize    int // approximate word count per chunk
	ChunkOverlap int // words of overlap between adjacent chunks
}
