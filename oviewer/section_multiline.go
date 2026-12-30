package oviewer

import (
	"bytes"
	"context"
	"regexp"
	"regexp/syntax"
	"strings"
)

// multilineSection keeps the matching window bounded by the explicit line
// breaks in the pattern. Ordinary delimiters keep the single-line search path.
type multilineSection struct {
	re        *regexp.Regexp
	lookahead int
}

func newMultilineSection(pattern string) *multilineSection {
	if !strings.Contains(pattern, `\n`) && !strings.Contains(pattern, "\n") {
		return nil
	}
	expr, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return nil
	}
	n := sectionLineBreaks(expr)
	if n == 0 {
		return nil
	}
	re, err := regexp.Compile("(?m)" + pattern)
	if err != nil {
		return nil
	}
	return &multilineSection{re: re, lookahead: n}
}

// sectionLineBreaks counts explicit newlines, excluding cases such as
// [^\n] and escaped backslashes. Unbounded repeats use their minimum,
// or one occurrence, so a search never needs the entire remaining file.
func sectionLineBreaks(expr *syntax.Regexp) int {
	if expr.Op == syntax.OpLiteral {
		return strings.Count(string(expr.Rune), "\n")
	}
	n := 0
	for _, sub := range expr.Sub {
		if expr.Op == syntax.OpAlternate {
			n = max(n, sectionLineBreaks(sub))
		} else {
			n += sectionLineBreaks(sub)
		}
	}
	if expr.Op == syntax.OpRepeat {
		n *= max(expr.Max, expr.Min, 1)
	}
	return n
}

// span returns the number of lines matched starting on the candidate line.
// A match starting later in the window belongs to another section.
func (s *multilineSection) span(m *Document, start int) int {
	if start < m.BufStartNum() || start >= m.BufEndNum() {
		return 0
	}
	var window bytes.Buffer
	firstLen := 0
	end := min(start+s.lookahead+1, m.BufEndNum())
	for n := start; n < end; n++ {
		cn, ln := chunkLineNum(n)
		if m.seekable && !m.store.isLoadedChunk(cn, true) && !m.closed.Load() {
			m.requestLoadSync(cn)
		}
		line, err := m.store.GetChunkLine(cn, ln)
		if err != nil {
			if n == start {
				return 0
			}
			break
		}
		line = stripEscapeSequenceBytes(bytes.TrimSuffix(line, []byte("\r")))
		if n == start {
			firstLen = len(line)
		} else {
			window.WriteByte('\n')
		}
		window.Write(line)
	}
	loc := s.re.FindIndex(window.Bytes())
	if loc == nil || loc[0] > firstLen {
		return 0
	}
	return 1 + bytes.Count(window.Bytes()[loc[0]:loc[1]], []byte("\n"))
}

// sectionFinder captures the current delimiter for navigation and the sidebar.
func (m *Document) sectionFinder(forward bool) func(context.Context, int) (int, error) {
	s := m.multilineSection
	if s == nil {
		searcher := NewSearcher(m.SectionDelimiter, m.SectionDelimiterReg, true, true)
		return func(ctx context.Context, start int) (int, error) {
			return m.searchLine(ctx, searcher, forward, start)
		}
	}
	return func(ctx context.Context, start int) (int, error) {
		step := 1
		if forward {
			start = max(start, m.BufStartNum())
		} else {
			step = -1
			start = min(start, m.BufEndNum()-1)
		}
		for n := start; n >= m.BufStartNum() && n < m.BufEndNum(); n += step {
			if ctx.Err() != nil {
				return 0, ErrCancel
			}
			if s.span(m, n) > 0 {
				return n, nil
			}
		}
		return 0, ErrNotFound
	}
}
