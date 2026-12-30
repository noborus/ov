package oviewer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const gitSectionPattern = `^commit .*\nAuthor: .*\nDate: .*|^Δ `

func TestMultilineSection(t *testing.T) {
	const text = "intro\n\x1b[33mcommit abc\x1b[0m\r\nAuthor: A\r\nDate: today\r\nmessage\nΔ file\ncontent\ncommit incomplete\nAuthor: B"
	root, err := NewRoot(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	m := root.Doc
	m.WaitEOF()
	root.prepareScreen()
	m.SectionHeader = true
	m.SectionHeaderNum = 1
	m.setSectionDelimiter(gitSectionPattern)
	ctx := t.Context()
	if n, err := m.nextSection(ctx, 0); err != nil || n != 1 {
		t.Fatalf("next section = %d, %v; want the commit on line 1", n, err)
	}
	if n, err := m.prevSection(ctx, 5); err != nil || n != 1 {
		t.Fatalf("previous section = %d, %v; want 1", n, err)
	}
	if n, err := m.nextSection(ctx, 1); err != nil || n != 5 {
		t.Fatalf("next section = %d, %v; want the file on line 5", n, err)
	}
	if n, err := m.nextSection(ctx, 5); !errors.Is(err, ErrNotFound) {
		t.Fatalf("incomplete commit matched at %d, %v", n, err)
	}
	for _, tc := range []struct{ top, start, end int }{
		{0, 0, 0}, {1, 1, 4}, {3, 1, 4}, {4, 1, 4}, {6, 5, 6},
	} {
		m.topLN = tc.top
		root.prepareDraw(ctx)
		if root.scr.sectionHeaderLN != tc.start || root.scr.sectionHeaderEnd != tc.end {
			t.Errorf("top %d: header [%d, %d), want [%d, %d)", tc.top, root.scr.sectionHeaderLN, root.scr.sectionHeaderEnd, tc.start, tc.end)
		}
	}
	sections := m.collectMatchedLines(ctx, 0, m.sectionFinder(true))
	if len(sections) != 2 || sections[0].lineNum != 1 || sections[1].lineNum != 5 {
		t.Errorf("sections sidebar: got %v, want lines 1 and 5", sections)
	}

	m.topLN = 0
	root.prepareDraw(ctx)
	for ln, want := range map[int]int{1: 3, 2: 3, 3: 3, 5: 1} {
		if got := root.scr.lines[ln].sectionSpan; got != want {
			t.Errorf("section span at %d = %d, want %d", ln, got, want)
		}
	}

	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := m.nextSection(cancelCtx, 0); !errors.Is(err, ErrCancel) {
		t.Errorf("cancelled search: %v", err)
	}
}

func TestMultilineSectionChunkBoundary(t *testing.T) {
	name := filepath.Join(t.TempDir(), "git.log")
	input := strings.Repeat("text\n", ChunkSize-1) + "commit abc\nAuthor: A\nDate: today\nfile"
	if err := os.WriteFile(name, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	m := docFileReadHelper(t, name)
	m.setSectionDelimiter(gitSectionPattern)
	if n, err := m.nextSection(t.Context(), ChunkSize-2); err != nil || n != ChunkSize-1 {
		t.Fatalf("section across chunk boundary = %d, %v", n, err)
	}
}

func TestMultilineSectionExport(t *testing.T) {
	root, err := NewRoot(strings.NewReader("commit abc\nAuthor: A\nDate: today\none\ntwo\nthree\n"))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	root.Doc.WaitEOF()
	root.prepareScreen()
	m := root.Doc
	m.SectionHeader = true
	m.SectionHeaderNum = 1
	m.setSectionDelimiter(gitSectionPattern)
	m.topLN = 1
	var output strings.Builder
	root.writeOriginal(&output)
	if got, want := output.String(), "commit abc\nAuthor: A\nDate: today\ntwo\nthree\n"; got != want {
		t.Errorf("export = %q, want %q", got, want)
	}
	m.setSectionDelimiter("^commit")
	root.prepareDraw(t.Context())
	if root.scr.sectionHeaderEnd != 1 {
		t.Errorf("after switching to a single-line delimiter, header ends at %d", root.scr.sectionHeaderEnd)
	}
}

func TestSectionLineBreaks(t *testing.T) {
	for pattern, want := range map[string]int{
		`^diff`:                             0,
		`^literal\\n`:                       0,
		`^[^\n]+`:                           0,
		`^start(\n.+){2}`:                   2,
		`^start(\n.+){1,3}`:                 3,
		`^start(\n.+){2,}`:                  2,
		`^start(\n.+)*`:                     1,
		`^start(\n.+)+`:                     1,
		`^commit\nAuthor\nDate|^diff\nfile`: 2,
		"first\nlast":                       1,
	} {
		got := 0
		if s := newMultilineSection(pattern); s != nil {
			got = s.lookahead
		}
		if got != want {
			t.Errorf("lookahead for %q = %d, want %d", pattern, got, want)
		}
	}
}
