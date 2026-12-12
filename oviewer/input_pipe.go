package oviewer

import (
	"context"

	"github.com/gdamore/tcell/v3"
)

// inputPipe is a wrapper to move to pipe mode.
func (root *Root) inputPipe(_ context.Context) {
	input := root.input
	input.reset()
	input.Event = newPipeEvent(input.Candidate[Pipe])
}

// eventPipe represents the input event for pipe mode.
type eventPipe struct {
	tcell.EventTime
	clist *candidate
	value string
}

// newPipeEvent returns an eventPipe for pipe mode.
func newPipeEvent(clist *candidate) *eventPipe {
	return &eventPipe{clist: clist}
}

// Mode returns InputMode.
func (*eventPipe) Mode() InputMode {
	return Pipe
}

// Prompt returns the prompt string in the input field.
func (*eventPipe) Prompt() string {
	return "|"
}

// Confirm returns the event when the input is confirmed.
func (e *eventPipe) Confirm(str string) tcell.Event {
	e.value = str
	e.clist.toLast(str)
	e.SetEventNow()
	return e
}

// Up returns strings when the up key is pressed during input.
func (e *eventPipe) Up(_ string) string {
	return e.clist.up()
}

// Down returns strings when the down key is pressed during input.
func (e *eventPipe) Down(_ string) string {
	return e.clist.down()
}
