package oviewer

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"codeberg.org/tslocum/cbind"
	"github.com/gdamore/tcell/v3"
	"golang.org/x/sync/errgroup"
)

// Searcher interface provides a match method that determines
// if the search word matches the argument string.
type Searcher interface {
	// Match searches for bytes.
	Match(target []byte) bool
	// MatchString searches for strings.
	MatchString(target string) bool
	// FindAll searches for strings and returns the index of the match.
	FindAll(target string) [][]int
	// String returns the search word.
	String() string
}

// searchWord is a case-insensitive search.
type searchWord struct {
	word string
}

// searchWord Match is a case-insensitive search for bytes.
func (substr searchWord) Match(target []byte) bool {
	target = stripEscapeSequenceBytes(target)
	return bytes.Contains(bytes.ToLower(target), []byte(substr.word))
}

// searchWord MatchString is a case-insensitive search for string.
func (substr searchWord) MatchString(target string) bool {
	target = stripEscapeSequenceString(target)
	return strings.Contains(strings.ToLower(target), substr.word)
}

// searchWord FindAll searches for strings and returns the index of the match.
// The returned indexes are positions in target, not in its lowercased form,
// because lowercasing can change the byte length of a rune (İ, K, ẞ...).
func (substr searchWord) FindAll(target string) [][]int {
	lower, offsets := toLowerWithOffsets(target)
	indexes := allStringIndex(lower, substr.word)
	if offsets == nil {
		return indexes
	}
	for _, idx := range indexes {
		idx[0] = offsets[idx[0]]
		idx[1] = offsets[idx[1]]
	}
	return indexes
}

// toLowerWithOffsets lowercases s the same way [strings.ToLower] does and also
// returns a table that maps every byte offset of the result back to a byte
// offset of s. The table is nil when s is ASCII only, since the offsets are
// then identical and no mapping is needed.
func toLowerWithOffsets(s string) (string, []int) {
	if isASCII(s) {
		return strings.ToLower(s), nil
	}

	lower := make([]byte, 0, len(s))
	offsets := make([]int, 0, len(s)+1)
	for i, r := range s {
		n := len(lower)
		lower = utf8.AppendRune(lower, unicode.ToLower(r))
		for range len(lower) - n {
			offsets = append(offsets, i)
		}
	}
	offsets = append(offsets, len(s))
	return string(lower), offsets
}

// isASCII returns true if s consists of ASCII bytes only.
func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// searchWord String returns the search word.
func (substr searchWord) String() string {
	return substr.word
}

// sensitiveWord is a case-sensitive search.
type sensitiveWord struct {
	word string
}

// sensitiveWord Match is a case-sensitive search for bytes.
func (substr sensitiveWord) Match(target []byte) bool {
	target = stripEscapeSequenceBytes(target)
	return bytes.Contains(target, []byte(substr.word))
}

// sensitiveWord MatchString is a case-sensitive search for string.
func (substr sensitiveWord) MatchString(target string) bool {
	target = stripEscapeSequenceString(target)
	return strings.Contains(target, substr.word)
}

// sensitiveWord FindAll searches for strings and returns the index of the match.
func (substr sensitiveWord) FindAll(target string) [][]int {
	return allStringIndex(target, substr.word)
}

// String returns the search word.
func (substr sensitiveWord) String() string {
	return substr.word
}

// regexpWord is a regular expression search.
type regexpWord struct {
	word   string
	regexp *regexp.Regexp
}

// regexpWord Match is a regular expression search for bytes.
func (substr regexpWord) Match(target []byte) bool {
	target = stripEscapeSequenceBytes(target)
	return substr.regexp.Match(target)
}

// regexpWord MatchString is a regular expression search for string.
func (substr regexpWord) MatchString(target string) bool {
	target = stripEscapeSequenceString(target)
	return substr.regexp.MatchString(target)
}

// regexpWord FindAll searches for strings and returns the index of the match.
func (substr regexpWord) FindAll(target string) [][]int {
	return substr.regexp.FindAllStringIndex(target, -1)
}

// regexpWord String returns the search word.
func (substr regexpWord) String() string {
	return substr.word
}

// NewSearcher returns the Searcher interface suitable for the search term.
func NewSearcher(word string, searchReg *regexp.Regexp, caseSensitive bool, regexpSearch bool) Searcher {
	if regexpSearch && word != regexp.QuoteMeta(word) {
		return regexpWord{
			word:   word,
			regexp: searchReg,
		}
	}
	if caseSensitive {
		return sensitiveWord{
			word: word,
		}
	}
	// Use sensitiveWord when not needed.
	if strings.ToLower(word) == strings.ToUpper(word) {
		return sensitiveWord{
			word: word,
		}
	}
	return searchWord{
		word: strings.ToLower(word),
	}
}

// regexpCompile is regexp.Compile the search string.
func regexpCompile(r string, caseSensitive bool) *regexp.Regexp {
	opt := ""
	if !caseSensitive {
		opt = "(?i)"
	}
	re, err := regexp.Compile(opt + r)
	if err == nil {
		return re
	}

	r = regexp.QuoteMeta(r)
	re, err = regexp.Compile(opt + r)
	if err != nil {
		// This should never happen since QuoteMeta escapes all special characters
		// making the string a valid regular expression, but we handle it for safety.
		log.Printf("regexpCompile failed %s:%v\n", r, err)
		return nil
	}
	return re
}

// multiRegexpCompile compiles multi-word regular expressions.
func multiRegexpCompile(words []string) []*regexp.Regexp {
	regexps := make([]*regexp.Regexp, len(words))
	for n, w := range words {
		s, err := strconv.Unquote(w)
		if err != nil {
			s = w
		}
		regexps[n] = regexpCompile(s, true)
	}
	return regexps
}

// condRegexpCompile conditionally compiles a regular expression.
func condRegexpCompile(in string) *regexp.Regexp {
	if len(in) < 2 {
		return nil
	}

	if in[0] != '/' || in[len(in)-1] != '/' {
		return nil
	}

	re, err := regexp.Compile(in[1 : len(in)-1])
	if err != nil {
		return nil
	}
	return re
}

// searchPosition returns the position where the search in the argument line matched.
func (root *Root) searchPosition(str string) [][]int {
	return root.searcher.FindAll(str)
}

// searchXPos returns the x position of the first match.
func (root *Root) searchXPos(searcher Searcher, lineNum int) (int, int) {
	line := root.Doc.getLineC(lineNum)
	indexes := searcher.FindAll(line.str)
	if len(indexes) == 0 {
		return 0, 0
	}
	return line.pos.x(indexes[0][0]), line.pos.x(indexes[0][1])
}

// searchPositionReg returns an array of the beginning and end of the string
// that matched the regular expression search.
func searchPositionReg(s string, re *regexp.Regexp) [][]int {
	if re == nil || re.String() == "" {
		return nil
	}
	return re.FindAllStringIndex(s, -1)
}

// createSearcher creates a Searcher interface for the given word and case sensitivity, without side effects.
// Returns nil if there is no search term.
func (root *Root) createSearcher(word string, caseSensitive bool) Searcher {
	if word == "" {
		return nil
	}

	if root.Config.SmartCaseSensitive {
		for _, ch := range word {
			if unicode.IsUpper(ch) {
				caseSensitive = true
				break
			}
		}
	}
	reg := regexpCompile(word, caseSensitive)
	searcher := NewSearcher(word, reg, caseSensitive, root.Config.RegexpSearch)
	return searcher
}

// setSearcher sets root.searcher using createSearcher and updates input.value.
func (root *Root) setSearcher(word string, caseSensitive bool) Searcher {
	root.input.value = word
	if word == "" {
		root.searcher = nil
		return nil
	}
	searcher := root.createSearcher(word, caseSensitive)
	root.searcher = searcher
	return searcher
}

// searchMove searches forward/backward and moves to the nearest matching line.
func (root *Root) searchMove(ctx context.Context, forward bool, lineNum int, searcher Searcher) bool {
	if searcher == nil {
		return false
	}
	word := searcher.String()
	root.setMessagef("search:%v (%v)Cancel", word, strings.Join(root.cancelKeys, ","))
	eg, ctx := errgroup.WithContext(ctx)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	eg.Go(func() error {
		return root.cancelWait(cancel)
	})

	eg.Go(func() error {
		n, err := root.Doc.searchLine(ctx, searcher, forward, lineNum)
		root.sendSearchQuit()
		if err != nil {
			return fmt.Errorf("search:%w:%v", err, word)
		}
		root.sendSearchMove(searcher, n)
		return nil
	})

	if err := eg.Wait(); err != nil {
		root.setMessageLog(err.Error())
		return false
	}
	root.setMessagef("search:%v", word)
	return true
}

// searchLine is a forward/backward search wrap function.
func (m *Document) searchLine(ctx context.Context, searcher Searcher, forward bool, lineNum int) (int, error) {
	if forward {
		return m.SearchLine(ctx, searcher, lineNum)
	}
	return m.BackSearchLine(ctx, searcher, lineNum)
}

// Search searches for the search term and moves to the nearest matching line.
func (m *Document) Search(ctx context.Context, searcher Searcher, chunkNum int, lineNum int) (int, error) {
	if !m.seekable {
		if chunkNum != 0 && m.store.lastChunkNum() <= chunkNum {
			m.requestLoad(chunkNum)
		}
	} else {
		if m.store.lastChunkNum() < chunkNum {
			return 0, ErrOutOfChunk
		}
		if !m.store.isLoadedChunk(chunkNum, m.seekable) && !m.storageSearch(searcher, chunkNum) {
			return 0, ErrNotFound
		}
	}

	if m.nonMatch {
		return m.SearchChunkNonMatch(ctx, searcher, chunkNum, lineNum)
	}
	return m.SearchChunk(ctx, searcher, chunkNum, lineNum)
}

// SearchChunk searches forward from the specified line.
func (m *Document) SearchChunk(ctx context.Context, searcher Searcher, chunkNum int, lineNum int) (int, error) {
	for n := lineNum; n < ChunkSize; n++ {
		buf, err := m.store.GetChunkLine(chunkNum, n)
		if err != nil {
			return n, fmt.Errorf("%w: %d:%d", err, chunkNum, n)
		}
		if searcher.Match(buf) {
			return n, nil
		}
		select {
		case <-ctx.Done():
			return 0, ErrCancel
		default:
		}
	}
	return 0, ErrNotFound
}

// SearchChunkNonMatch returns unmatched line number.
func (m *Document) SearchChunkNonMatch(ctx context.Context, searcher Searcher, chunkNum int, lineNum int) (int, error) {
	for n := lineNum; n < ChunkSize; n++ {
		buf, err := m.store.GetChunkLine(chunkNum, n)
		if err != nil {
			return n, fmt.Errorf("%w: %d:%d", err, chunkNum, n)
		}
		if !searcher.Match(buf) {
			return n, nil
		}
		select {
		case <-ctx.Done():
			return 0, ErrCancel
		default:
		}
	}
	return 0, ErrNotFound
}

// BackSearch searches backward from the specified line.
func (m *Document) BackSearch(ctx context.Context, searcher Searcher, chunkNum int, line int) (int, error) {
	if !m.store.isLoadedChunk(chunkNum, m.seekable) && !m.storageSearch(searcher, chunkNum) {
		return 0, ErrNotFound
	}
	if m.nonMatch {
		return m.BackSearchChunkNonMatch(ctx, searcher, chunkNum, line)
	}
	return m.BackSearchChunk(ctx, searcher, chunkNum, line)
}

// BackSearchChunk searches backward from the specified line.
func (m *Document) BackSearchChunk(ctx context.Context, searcher Searcher, chunkNum int, line int) (int, error) {
	for n := line; n >= 0; n-- {
		buf, err := m.store.GetChunkLine(chunkNum, n)
		if err != nil {
			return n, fmt.Errorf("%w: %d:%d", err, chunkNum, n)
		}
		if searcher.Match(buf) {
			return n, nil
		}
		select {
		case <-ctx.Done():
			return 0, ErrCancel
		default:
		}
	}
	return 0, ErrNotFound
}

// BackSearchChunkNonMatch returns unmatched line number.
func (m *Document) BackSearchChunkNonMatch(ctx context.Context, searcher Searcher, chunkNum int, line int) (int, error) {
	for n := line; n >= 0; n-- {
		buf, err := m.store.GetChunkLine(chunkNum, n)
		if err != nil {
			return n, fmt.Errorf("%w: %d:%d", err, chunkNum, n)
		}
		if !searcher.Match(buf) {
			return n, nil
		}
		select {
		case <-ctx.Done():
			return 0, ErrCancel
		default:
		}
	}
	return 0, ErrNotFound
}

// storageSearch searches for line not in memory(storage).
func (m *Document) storageSearch(searcher Searcher, chunkNum int) bool {
	if !m.store.isLoadedChunk(chunkNum, m.seekable) && !m.closed.Load() {
		if m.requestSearch(searcher, chunkNum) {
			return true
		}
	}
	return false
}

// SearchLine searches the document and returns the matching line number.
func (m *Document) SearchLine(ctx context.Context, searcher Searcher, lineNum int) (int, error) {
	lineNum = max(lineNum, m.BufStartNum())
	startChunk, sn := chunkLineNum(lineNum)

	for cn := startChunk; ; cn++ {
		n, err := m.Search(ctx, searcher, cn, sn)
		if err == nil {
			return cn*ChunkSize + n, nil
		}
		select {
		case <-ctx.Done():
			return 0, ErrCancel
		default:
		}

		// lastChunkNum may be updated by Search.
		if cn >= m.store.lastChunkNum() {
			lineNum = cn*ChunkSize + n
			break
		}
		sn = 0
	}

	return lineNum, ErrNotFound
}

// BackSearchLine does a backward search on the document and returns a matching line number.
func (m *Document) BackSearchLine(ctx context.Context, searcher Searcher, lineNum int) (int, error) {
	lineNum = min(lineNum, m.BufEndNum()-1)
	startChunk, sn := chunkLineNum(lineNum)
	minChunk, _ := chunkLineNum(m.BufStartNum())
	for cn := startChunk; cn >= minChunk; cn-- {
		n, err := m.BackSearch(ctx, searcher, cn, sn)
		if err == nil {
			return cn*ChunkSize + n, nil
		}
		select {
		case <-ctx.Done():
			return 0, ErrCancel
		default:
		}
		sn = ChunkSize - 1
	}
	return 0, ErrNotFound
}

// cancelWait waits for key to cancel.
func (root *Root) cancelWait(cancel context.CancelFunc) error {
	cancelApp := func(_ *tcell.EventKey) *tcell.EventKey {
		cancel()
		root.setMessage("cancel")
		return nil
	}

	c := cbind.NewConfiguration()
	c, err := cancelKeys(c, root.cancelKeys, cancelApp)
	if err != nil {
		return err
	}
	// eventQueue stores events that occur during search.
	var eventQueue []tcell.Event
	for {
		ev := <-root.Screen.EventQ()
		switch ev := ev.(type) {
		case *tcell.EventKey: // cancel key?
			c.Capture(ev)
		case *eventSearchQuit, *eventSearchMove: // found or moved
			// Replay events that occurred during the search.
			for _, queued := range eventQueue {
				root.postEvent(queued)
			}
			return nil
		case *eventUpdateEndNum:
			root.updateEndNum()
		case *eventReachEOF:
			eventQueue = append(eventQueue, ev)
		default:
			// ignore other events.
			log.Println("cancelWait: ignore event", ev)
			return nil
		}
	}
}

// cancelKeys sets the cancel key.
func cancelKeys(c *cbind.Configuration, cancelKeys []string, cancelApp func(_ *tcell.EventKey) *tcell.EventKey) (*cbind.Configuration, error) {
	for _, k := range cancelKeys {
		err := c.Set(k, cancelApp)
		if err != nil {
			return nil, fmt.Errorf("cancelKeys: %w", err)
		}
	}
	return c, nil
}

// eventSearchQuit represents a search quit event.
type eventSearchQuit struct {
	tcell.EventTime
}

// sendSearchQuit fires the eventSearchQuit event.
func (root *Root) sendSearchQuit() {
	ev := &eventSearchQuit{}
	ev.SetEventNow()
	root.postEvent(ev)
}

// eventSearchMove represents the move input mode.
type eventSearchMove struct {
	tcell.EventTime
	ln       int
	searcher Searcher
}

func (root *Root) sendSearchMove(searcher Searcher, lineNum int) {
	ev := &eventSearchMove{}
	ev.SetEventNow()
	ev.ln = lineNum
	ev.searcher = searcher
	root.postEvent(ev)
}

// incSearch implements incremental forward/back search.
func (root *Root) incSearch(ctx context.Context, forward bool) {
	root.Doc.topLN = root.returnStartPosition()
	searcher := root.setSearcher(root.input.value, root.Config.CaseSensitive)
	if searcher == nil {
		return
	}
	if !root.Config.Incsearch {
		return
	}

	root.undoHighlight = false
	lineNum := root.startSearchLN()
	ctx = root.cancelRestart(ctx)
	go func() {
		n, err := root.Doc.searchLine(ctx, searcher, forward, lineNum)
		if err != nil {
			root.debugMessage(fmt.Sprintf("incSearch: %s", err))
			return
		}
		root.sendSearchMove(searcher, n)
	}()
}

// cancelRestart calls the cancel function and sets the cancel function again.
func (root *Root) cancelRestart(ctx context.Context) context.Context {
	if root.cancelFunc != nil {
		root.cancelFunc()
	}
	ctx, cancel := context.WithCancel(ctx)
	root.cancelFunc = cancel
	return ctx
}

// returnStartPosition checks the input value and returns the start position.
func (root *Root) returnStartPosition() int {
	word := ""
	if root.searcher != nil {
		word = root.searcher.String()
	}
	start := root.Doc.topLN
	if !strings.Contains(word, root.OriginStr) {
		start = root.OriginPos
	}
	root.OriginStr = word
	return start
}

// startSearchLN returns the start position of the search.
func (root *Root) startSearchLN() int {
	top := root.Doc.topLN + root.Doc.firstLine()
	height := root.Doc.sectionHeaderHeight
	if root.Doc.jumpTargetHeight > 0 {
		height = root.Doc.jumpTargetHeight
	}
	current := root.scr.lineNumber(root.Doc.headerHeight + height)
	if root.Doc.topLN == 0 && root.Doc.jumpTargetHeight > 0 {
		top = top - current.number
	}

	if root.Doc.lastSearchLN < 0 {
		return top
	}
	if top > root.Doc.lastSearchLN || root.Doc.bottomLN < root.Doc.lastSearchLN {
		return top
	}
	headerLines := root.Doc.SectionHeaderNum
	if root.Doc.multilineSection != nil && height > 0 {
		headerLines = max(headerLines, root.scr.sectionHeaderEnd-root.scr.sectionHeaderLN)
	}
	if root.Doc.lastSearchLN < current.number-headerLines {
		return top
	}
	if root.Doc.lastSearchLN > current.number+headerLines {
		return top
	}
	return root.Doc.lastSearchLN
}

// firstSearch performs the first search immediately after the input.
func (root *Root) firstSearch(ctx context.Context, value string, t searchType) {
	switch t {
	case forward:
		root.forwardSearch(ctx, value, 0)
	case backward:
		root.backSearch(ctx, value, 0)
	case filter:
		root.filter(ctx, value)
	case markByPattern:
		root.markByPattern(ctx, value)
	}
}

// eventFirstSearch represents a first search execution event.
// It is used by both confirmed input and non-interactive API calls.
type eventFirstSearch struct {
	tcell.EventTime
	value      string
	searchType searchType
}

// sendFirstSearch fires the eventFirstSearch event.
func (root *Root) sendFirstSearch(value string, t searchType) {
	ev := &eventFirstSearch{}
	ev.value = value
	ev.searchType = t
	ev.SetEventNow()
	root.postEvent(ev)
}

// forwardSearch performs the forward search.
func (root *Root) forwardSearch(ctx context.Context, str string, next int) {
	root.undoHighlight = false
	searcher := root.setSearcher(str, root.Config.CaseSensitive)
	root.searchMove(ctx, true, root.startSearchLN()+next, searcher)
}

// backSearch performs the back search.
func (root *Root) backSearch(ctx context.Context, str string, next int) {
	root.undoHighlight = false
	searcher := root.setSearcher(str, root.Config.CaseSensitive)
	root.searchMove(ctx, false, root.startSearchLN()+next, searcher)
}

// eventNextSearch represents search event.
type eventNextSearch struct {
	tcell.EventTime
	str string
}

// sendNextSearch fires the eventNextSearch event.
func (root *Root) sendNextSearch(context.Context) {
	if root.searcher == nil {
		return
	}

	ev := &eventNextSearch{}
	ev.str = root.searcher.String()
	ev.SetEventNow()
	root.postEvent(ev)
}

// eventNextBackSearch represents backward search event.
type eventNextBackSearch struct {
	tcell.EventTime
	str string
}

// sendNextBackSearch fires the eventNextBackSearch event.
func (root *Root) sendNextBackSearch(context.Context) {
	if root.searcher == nil {
		return
	}

	ev := &eventNextBackSearch{}
	ev.str = root.searcher.String()
	ev.SetEventNow()
	root.postEvent(ev)
}

// Search fires a forward search event.
// This is for calling Search from the outside.
// Normally, the event is executed from Confirm.
func (root *Root) Search(str string) {
	root.Pattern = str
	go func() {
		root.Doc.WaitEOFWithTimeout(root.Config.ReadWaitTime)
		root.sendSearch(str)
	}()
}

// eventSearch represents search event.
type eventSearch struct {
	tcell.EventTime
	str string
}

// sendSearch fires the eventSearch event.
func (root *Root) sendSearch(str string) {
	ev := &eventSearch{}
	ev.str = str
	ev.SetEventNow()
	root.postEvent(ev)
}

// BackSearch fires a backward search event.
// This is for calling Search from the outside.
// Normally, the event is executed from Confirm.
func (root *Root) BackSearch(str string) {
	root.sendBackSearch(str)
}

func (root *Root) sendBackSearch(str string) {
	ev := &eventNextBackSearch{}
	ev.str = str
	ev.SetEventNow()
	root.postEvent(ev)
}

// searchChunk searches in a Chunk without loading it into memory.
func (m *Document) searchChunk(searcher Searcher, chunkNum int) (int, error) {
	// Seek to the start of the chunk.
	chunk := m.store.chunks[chunkNum]
	if _, err := m.file.Seek(chunk.start, io.SeekStart); err != nil {
		return 0, fmt.Errorf("seek: %w", err)
	}

	// Read the chunk line by line.
	reader := bufio.NewReader(m.file)
	var line bytes.Buffer
	num := 0
	for num < ChunkSize {
		// Read a line.
		buf, err := reader.ReadSlice('\n')
		isPrefix := errors.Is(err, bufio.ErrBufferFull)
		if isPrefix {
			err = nil
		}
		line.Write(buf)

		// If the line is complete, check if it matches.
		if !isPrefix {
			if searcher.Match(bytes.TrimSuffix(line.Bytes(), []byte("\n"))) {
				return num, nil
			}
			num++
			line.Reset()
		}

		// If we hit the end of the file, stop.
		if err != nil {
			break
		}
	}
	return 0, ErrNotFound
}

// allMatchedLines returns lines matching the pattern.
func (m *Document) allMatchedLines(ctx context.Context, searcher Searcher, offset int) []MatchedLine {
	if searcher == nil {
		return nil
	}
	return m.collectMatchedLines(ctx, offset, func(ctx context.Context, ln int) (int, error) {
		return m.SearchLine(ctx, searcher, ln)
	})
}

// collectMatchedLines collects each matching line for marks or the sections sidebar.
func (m *Document) collectMatchedLines(ctx context.Context, offset int, find func(context.Context, int) (int, error)) []MatchedLine {
	if !m.allMatchedLinesRunning.CompareAndSwap(false, true) {
		return nil
	}
	defer m.allMatchedLinesRunning.Store(false)

	var lines []MatchedLine
	for lN := m.BufStartNum(); lN < m.BufEndNum(); lN++ {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		lineNum, err := find(ctx, lN)
		if err != nil {
			// Not found
			break
		}
		lN = lineNum
		// Found
		if offset != 0 {
			lineNum = lineNum + offset
		}
		line, err := m.Line(lineNum)
		if err != nil {
			// deleted?
			log.Printf("failed to get line %d: %v", lineNum, err)
			break
		}
		match := MatchedLine{lineNum: lineNum, line: line}
		lines = append(lines, match)
	}
	return lines
}
