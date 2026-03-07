// Package quiz defines shared types and the question generator orchestrator.
package quiz

// QuestionType identifies the kind of question being asked.
type QuestionType string

const (
	MCQ         QuestionType = "mcq"
	FITB        QuestionType = "fitb"
	ShortAnswer QuestionType = "short_answer"
	TrueFalse   QuestionType = "true_false"
)

// Question is implemented by every concrete question type.
type Question interface {
	ID() string
	Type() QuestionType
	Prompt() string
}

// Evaluation is the result of grading a single answer.
type Evaluation struct {
	Correct     bool
	Score       float64 // 0.0–1.0
	Explanation string
}

// SessionConfig is the user's configuration for a single quiz session.
type SessionConfig struct {
	Mode         QuestionType
	NumQuestions int
	TimeLimitSec int // 0 = unlimited
	SourcePath   string
}
