// Package tutor builds prompts, talks to the local model and applies the safeguards.
//
// The types in this file are the contract with the API package. Changing them needs the lead's approval.
package tutor

import (
	"context"

	"github.com/evanschofield/interview-prep/backend/internal/execution"
	"github.com/evanschofield/interview-prep/internal/problem"
)

// Page is everything the tutor may know about the page that the user is on.
//
// The API package fills it from content and stored state. It must leave Solutions, Answer, Rubric and SampleAnswer
// empty unless Unlocked is true. The tutor checks this again and refuses a page that breaks the rule.
type Page struct {
	Type string // problem, design, rapid_fire, lesson or app
	ID   string
	// Unlocked is true when the problem is solved, solutions were revealed, or the question or design was completed.
	Unlocked bool
	Title    string
	// Body is the statement, lesson section, design prompt, question or app guide.
	Body string
	// Constraints are the input limits of a problem. They aren't part of Body, whose offsets the highlights use.
	Constraints  []string
	Notes        *problem.TutorNotes
	Language     string
	Code         string
	LastResult   *execution.Result
	UserNotes    string
	Selection    string
	Related      []string
	Solutions    []problem.Solution
	Answer       string
	Rubric       string
	SampleAnswer string
}

// Message is one turn of a conversation.
type Message struct {
	Role    string // user or assistant
	Content string
}

// EventKind names a server-sent event from the API contract.
type EventKind string

// Kinds of chat event. EventDone and errors end the stream.
const (
	EventQueued  EventKind = "queued"
	EventDelta   EventKind = "delta"
	EventReplace EventKind = "replace"
)

// Event is one step of a streamed reply.
type Event struct {
	Kind     EventKind
	Text     string
	Position int
}

// HelpRequest asks for one hint.
type HelpRequest struct {
	Page  Page
	Level int // 1 to 5, decided by the API package from stored state
	// References are the stored solutions, used only to detect leaks in the output. They must never reach a prompt.
	References []problem.Solution
}

// Highlight is a validated span, in UTF-16 code units.
type Highlight struct {
	Target     string
	Start, End int
	Quote      string
	Category   string
	Note       string
}

// Help is one hint. Source is "model" or "authored". Question is empty for authored hints.
type Help struct {
	Source     string
	Message    string
	Question   string
	Level      int
	Highlights []Highlight
}

// Status describes the model server.
type Status struct {
	State       string // ready, loading, unloaded, unavailable or off
	ModelName   string
	QueueLength int
}

// Service is the tutor. Canceling the context stops generation.
type Service interface {
	// Help always returns a hint. It falls back to the authored one when the model is unavailable or its output is rejected.
	Help(ctx context.Context, req HelpRequest) (Help, error)
	// Chat streams a reply through emit and returns the final text to store. references work as in HelpRequest.
	Chat(ctx context.Context, page Page, history []Message, message string, references []problem.Solution, emit func(Event) error) (string, error)
	// DesignFeedback streams feedback on the written notes of a reviewed design.
	DesignFeedback(ctx context.Context, page Page, emit func(Event) error) (string, error)
	// Warm loads the prompt prefix of a page.
	Warm(ctx context.Context, page Page) error
	Status(ctx context.Context) Status
}
