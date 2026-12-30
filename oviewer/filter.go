package oviewer

import (
	"context"
	"io"
	"log"
	"strings"

	"github.com/gdamore/tcell/v3"
)

// filterDocument is a document for filtering.
type filterDocument struct {
	*Document
	w io.WriteCloser
}

// Filter fires the filter event.
func (root *Root) Filter(str string, nonMatch bool) {
	if nonMatch {
		root.FilterPatterns(nil, []string{str})
	} else {
		root.FilterPatterns([]string{str}, nil)
	}
}

// filterChain uses the first term for highlighting and checks every term
// when searching lines, including those in chunks still on disk.
type filterChain struct {
	Searcher
	include, exclude []Searcher
	caption          string
}

func (f filterChain) Match(line []byte) bool {
	for _, s := range f.include {
		if !s.Match(line) {
			return false
		}
	}
	for _, s := range f.exclude {
		if s.Match(line) {
			return false
		}
	}
	return true
}

func (f filterChain) MatchString(line string) bool {
	return f.Match([]byte(line))
}

func (f filterChain) String() string {
	return f.caption
}

// eventFilterPatterns applies the entire chain to one document.
type eventFilterPatterns struct {
	tcell.EventTime
	chain filterChain
}

// FilterPatterns selects lines that match all include patterns and no exclude patterns.
// It returns false if no non-empty pattern was supplied.
func (root *Root) FilterPatterns(include, exclude []string) bool {
	if len(include)+len(exclude) == 0 {
		return false
	}
	ev := &eventFilterPatterns{}
	var labels []string
	add := func(patterns []string, prefix string) []Searcher {
		var searchers []Searcher
		for _, pattern := range patterns {
			s := root.createSearcher(pattern, root.Config.CaseSensitive)
			if s == nil {
				continue
			}
			if ev.chain.Searcher == nil {
				ev.chain.Searcher = s
			}
			searchers = append(searchers, s)
			labels = append(labels, prefix+pattern)
		}
		return searchers
	}
	ev.chain.include = add(include, "")
	ev.chain.exclude = add(exclude, "!")
	if ev.chain.Searcher == nil {
		return false
	}
	ev.chain.caption = strings.Join(labels, " & ")
	m := root.Doc
	go func() {
		m.WaitEOFWithTimeout(root.Config.ReadWaitTime)
		ev.SetEventNow()
		root.postEvent(ev)
	}()
	return true
}

// filter filters the document by the input value.
func (root *Root) filter(ctx context.Context, str string) {
	searcher := root.setSearcher(str, root.Config.CaseSensitive)
	if searcher == nil {
		return
	}
	root.filterDocument(ctx, searcher)
}

// filterDocument filters the document by the searcher.
// It creates a new document and writes the filtered lines to it.
func (root *Root) filterDocument(ctx context.Context, searcher Searcher) {
	m := root.Doc
	r, w := io.Pipe()
	render, err := renderDoc(m, r)
	if err != nil {
		closeFile(r)
		closeFile(w)
		log.Printf("failed to filter document: %v\n", err)
		return
	}
	render.documentType = DocFilter
	match := searcher.String()
	if m.nonMatch {
		match = "!" + match
	}
	render.Caption = "filter:" + match
	if m.documentType == DocFilter {
		render.Caption = m.Caption + " & " + match
	}
	msg := "search:" + match
	root.insertDocument(ctx, root.CurrentDoc, render)
	render.RunTimeSettings = m.RunTimeSettings
	render.regexpCompile()
	filterDoc := &filterDocument{
		Document: render,
		w:        w,
	}

	// Copy the header
	for ln := range render.firstLine() {
		line, err := m.Line(ln)
		if err != nil {
			log.Printf("failed to get line %d: %v\n", ln, err)
			break
		}
		render.lineNumMap.Store(ln, ln)
		writeLine(w, line)
	}
	go m.filterWriter(ctx, searcher, m.firstLine(), filterDoc)
	root.setMessage(msg)
}

// filterWriter searches and writes to filterDoc.
func (m *Document) filterWriter(ctx context.Context, searcher Searcher, startLN int, filterDoc *filterDocument) {
	defer closeFile(filterDoc.w)
	for originLN, renderLN := startLN, startLN; ; {
		select {
		case <-ctx.Done():
			return
		default:
		}
		lineNum, err := m.SearchLine(ctx, searcher, originLN)
		if err != nil {
			// Not found
			break
		}
		// Found
		line, err := m.Line(lineNum)
		if err != nil {
			// deleted?
			log.Printf("failed to get line %d: %v", lineNum, err)
			break
		}
		filterDoc.lineNumMap.Store(renderLN, lineNum)
		writeLine(filterDoc.w, line)
		renderLN++

		originLN = lineNum + 1
	}
}

// closeAllFilter closes all filter documents.
func (root *Root) closeAllFilter(ctx context.Context) {
	if root.DocumentLen() == 1 {
		root.setMessage("only this document")
		return
	}

	// closeAllDocumentsOfType closes all documents of the specified type.
	// It returns the document number to switch to and a list of closed document names.
	docNum, closed := root.closeAllDocumentsOfType(DocFilter)
	root.setDocumentNum(ctx, docNum)

	if len(closed) == 0 {
		root.setMessage("no document to close")
		return
	}
	root.setMessageLogf("close %s", strings.Join(closed, ", "))
}
