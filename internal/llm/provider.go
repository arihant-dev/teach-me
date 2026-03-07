// Package llm defines the provider interface and streaming types used by
// all LLM backends. Concrete implementations live in sub-packages
// (openai, anthropic). Call sites must only use this interface — never
// import a concrete provider package directly outside of internal/llm.
package llm

import "context"

// Provider is the single interface every LLM backend must satisfy.
type Provider interface {
	// Complete starts a streaming completion and returns a Stream the
	// caller must drain and close.
	Complete(ctx context.Context, req Request) (Stream, error)
	// Name returns a human-readable identifier for logging (e.g. "openai").
	Name() string
}

// Request is the input to a completion call.
type Request struct {
	Model       string
	Messages    []Message
	Temperature float32
	MaxTokens   int
}

// Message is a single entry in a conversation.
type Message struct {
	Role    string // "system" | "user" | "assistant"
	Content string
}

// Stream is an iterator over streamed response chunks.
type Stream interface {
	// Next returns the next chunk. Returns io.EOF when the stream is done.
	Next() (Chunk, error)
	Close() error
}

// Chunk is a single delta from the streaming response.
type Chunk struct {
	Delta        string
	FinishReason string // "stop" | "length" | "" (mid-stream)
}
