// Package storage persists sessions, questions, answers, and evaluations to
// a local SQLite database via modernc.org/sqlite (pure Go, no CGO).
// TODO(P6): implement schema, migrations, and Store interface.
package storage

import "github.com/arihant-dev/teach-me/internal/quiz"

// Store is the persistence interface used by the quiz and socratic engines.
type Store interface {
	CreateSession(cfg quiz.SessionConfig) (sessionID string, err error)
	SaveQuestion(sessionID string, q quiz.Question) error
	SaveAnswer(sessionID string, questionID string, raw string, eval quiz.Evaluation) error
	CloseSession(sessionID string, summary string) error
	ListSessions(limit int) ([]SessionSummary, error)
	GetSession(sessionID string) (SessionDetail, error)
}

// SessionSummary is what ListSessions returns for each session.
type SessionSummary struct {
	ID         string
	Mode       quiz.QuestionType
	SourcePath string
	Score      float64
	CreatedAt  string
}

// SessionDetail is the full session returned by GetSession.
type SessionDetail struct {
	SessionSummary
	Summary string
}
