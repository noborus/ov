//go:build !windows

package oviewer

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
)

func TestNormalizePipeCommand(t *testing.T) {
	tests := []struct {
		name    string
		command string
		want    string
	}{
		{name: "plain", command: "cat", want: "cat"},
		{name: "leading pipe", command: "|cat", want: "cat"},
		{name: "leading pipe with spaces", command: "  | wc -l  ", want: "wc -l"},
		{name: "empty", command: "", want: ""},
		{name: "only pipe", command: " | ", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizePipeCommand(tt.command); got != tt.want {
				t.Errorf("normalizePipeCommand(%q) = %q, want %q", tt.command, got, tt.want)
			}
		})
	}
}

func TestRunPipeCommand(t *testing.T) {
	t.Run("cat", func(t *testing.T) {
		input := "hello\nworld\n"
		stdout, stderr, err := runPipeCommand("cat", strings.NewReader(input))
		if err != nil {
			t.Fatalf("runPipeCommand() error = %v", err)
		}
		if string(stdout) != input {
			t.Errorf("stdout = %q, want %q", string(stdout), input)
		}
		if len(stderr) != 0 {
			t.Errorf("stderr = %q, want empty", string(stderr))
		}
	})

	t.Run("shell pipeline", func(t *testing.T) {
		stdout, _, err := runPipeCommand("| tr a-z A-Z", strings.NewReader("hello\n"))
		if err != nil {
			t.Fatalf("runPipeCommand() error = %v", err)
		}
		if string(stdout) != "HELLO\n" {
			t.Errorf("stdout = %q, want %q", string(stdout), "HELLO\n")
		}
	})

	t.Run("empty command", func(t *testing.T) {
		_, _, err := runPipeCommand(" | ", strings.NewReader(""))
		if !errors.Is(err, ErrEmptyPipeCommand) {
			t.Errorf("error = %v, want %v", err, ErrEmptyPipeCommand)
		}
	})

	t.Run("command failure", func(t *testing.T) {
		_, stderr, err := runPipeCommand("sh -c 'echo failed >&2; exit 3'", strings.NewReader(""))
		if err == nil {
			t.Fatal("expected an error for a failing command")
		}
		if !strings.Contains(string(stderr), "failed") {
			t.Errorf("stderr = %q, want to contain %q", string(stderr), "failed")
		}
	})
}

func pipeRootHelper(t *testing.T, content string) *Root {
	t.Helper()
	tcellNewScreen = fakeScreen
	defer func() { tcellNewScreen = tcell.NewScreen }()
	root, err := NewRoot(bytes.NewBufferString(content))
	if err != nil {
		t.Fatal(err)
	}
	setFixedTestScreen(t, root)
	root.mu.RLock()
	root.Doc.WaitEOF()
	root.mu.RUnlock()
	return root
}

func pipeDocLines(t *testing.T, root *Root) []string {
	t.Helper()
	root.mu.RLock()
	m := root.Doc
	root.mu.RUnlock()
	m.WaitEOF()
	lines := make([]string, 0, m.BufEndNum())
	for i := range m.BufEndNum() {
		line, err := m.LineStr(i)
		if err != nil {
			t.Fatalf("LineStr(%d) error = %v", i, err)
		}
		lines = append(lines, line)
	}
	return lines
}

func TestInputPipeEvent(t *testing.T) {
	root := pipeRootHelper(t, "x\n")
	root.inputPipe(context.Background())
	if got := root.input.Event.Mode(); got != Pipe {
		t.Errorf("Mode() = %v, want %v", got, Pipe)
	}
	if got := root.input.Event.Prompt(); got != "|" {
		t.Errorf("Prompt() = %q, want %q", got, "|")
	}
	ev, ok := root.input.Event.Confirm("| cat").(*eventPipe)
	if !ok {
		t.Fatalf("Confirm() returned %T, want *eventPipe", ev)
	}
	if ev.value != "| cat" {
		t.Errorf("value = %q, want %q", ev.value, "| cat")
	}
}

func TestRoot_pipeEvent(t *testing.T) {
	ctx := context.Background()
	root := pipeRootHelper(t, "first\nsecond\n")
	ev := newPipeEvent(root.input.Candidate[Pipe])
	ev.value = "wc -l"
	ev.SetEventNow()
	root.event(ctx, ev)
	if root.DocumentLen() != 2 {
		t.Fatalf("DocumentLen() = %d, want 2", root.DocumentLen())
	}
	got := strings.TrimSpace(strings.Join(pipeDocLines(t, root), "\n"))
	if got != "2" {
		t.Errorf("piped document = %q, want %q", got, "2")
	}
}

func TestRoot_pipe(t *testing.T) {
	ctx := context.Background()

	t.Run("output becomes a new document", func(t *testing.T) {
		root := pipeRootHelper(t, "first\nsecond\nthird\n")
		root.pipe(ctx, "cat")
		if root.DocumentLen() != 2 {
			t.Fatalf("DocumentLen() = %d, want 2", root.DocumentLen())
		}
		got := strings.Join(pipeDocLines(t, root), "\n")
		if got != "first\nsecond\nthird" {
			t.Errorf("piped document = %q, want %q", got, "first\nsecond\nthird")
		}
	})

	t.Run("command with options", func(t *testing.T) {
		root := pipeRootHelper(t, "first\nsecond\nthird\n")
		root.pipe(ctx, "| wc -l")
		if root.DocumentLen() != 2 {
			t.Fatalf("DocumentLen() = %d, want 2", root.DocumentLen())
		}
		got := strings.TrimSpace(strings.Join(pipeDocLines(t, root), "\n"))
		if got != "3" {
			t.Errorf("piped document = %q, want %q", got, "3")
		}
	})

	t.Run("empty command adds no document", func(t *testing.T) {
		root := pipeRootHelper(t, "first\n")
		root.pipe(ctx, " ")
		if root.DocumentLen() != 1 {
			t.Errorf("DocumentLen() = %d, want 1", root.DocumentLen())
		}
	})

	t.Run("failing command adds no document", func(t *testing.T) {
		root := pipeRootHelper(t, "first\n")
		root.pipe(ctx, "sh -c 'echo boom >&2; exit 1'")
		if root.DocumentLen() != 1 {
			t.Errorf("DocumentLen() = %d, want 1", root.DocumentLen())
		}
	})
}
