package oviewer

import (
	"context"
	"log"
	"strings"
	"time"
	"unicode"

	"github.com/gdamore/tcell/v3"
	"golang.design/x/clipboard"
)

// ClickType represents the type of mouse click.
type ClickType int

// ClickSingle and the following values identify mouse click events.
const (
	// ClickSingle represents a single click.
	ClickSingle ClickType = iota
	// ClickDouble represents a double click.
	ClickDouble
	// ClickTriple represents a triple click.
	ClickTriple
	// ClickExpired indicates the click sequence timed out and state should reset.
	ClickExpired
)

const (
	charTypeWhitespace   = 0
	charTypeAlphanumeric = 1
	charTypeOther        = 2
)

var (
	// ClickInterval is the threshold used for multi-click detection.
	ClickInterval = 500 * time.Millisecond
	// ClickDistance is the max movement allowed between clicks for multi-click detection.
	ClickDistance = 2
)

// ClickState holds the state for click detection.
type ClickState struct {
	lastClickTime time.Time
	lastClickX    int
	lastClickY    int
	clickCount    int
}

// MouseSelectState represents the state of mouse selection.
type MouseSelectState int

// SelectNone and the following values identify mouse selection states.
const (
	// SelectNone means there is no active selection.
	SelectNone MouseSelectState = iota
	// SelectActive means selection is currently in progress.
	SelectActive
	// SelectCopied means the last selection has been copied.
	SelectCopied
)

// mouseEvent handles mouse events.
func (root *Root) mouseEvent(ctx context.Context, ev *tcell.EventMouse) {
	button := ev.Buttons()
	mod := ev.Modifiers()

	var horizontal bool
	if mod&tcell.ModShift != 0 {
		horizontal = true
	}

	if button&tcell.WheelUp != 0 {
		if horizontal {
			root.wheelLeft(ctx)
			return
		}
		root.wheelUp(ctx)
		return
	}

	if button&tcell.WheelDown != 0 {
		if horizontal {
			root.wheelRight(ctx)
			return
		}
		root.wheelDown(ctx)
		return
	}

	if button&tcell.WheelLeft != 0 {
		root.wheelLeft(ctx)
		return
	}
	if button&tcell.WheelRight != 0 {
		root.wheelRight(ctx)
		return
	}

	if root.mouseSelect(ctx, ev) {
		return
	}
	// Skip redraw for non-selection mouse events.
	root.skipDraw = true
}

// wheelUp moves the mouse wheel up.
func (root *Root) wheelUp(context.Context) {
	root.setMessage("")
	root.moveUp(root.Doc.VScrollLines)
}

// wheelDown moves the mouse wheel down.
func (root *Root) wheelDown(context.Context) {
	root.setMessage("")
	root.moveDown(root.Doc.VScrollLines)
}

// wheelRight moves the mouse wheel right.
func (root *Root) wheelRight(ctx context.Context) {
	root.setMessage("")
	if root.Doc.ColumnMode {
		root.moveRightOne(ctx)
	} else {
		root.moveRight(root.Doc.HScrollWidthNum)
	}
}

// wheelLeft moves the mouse wheel left.
func (root *Root) wheelLeft(ctx context.Context) {
	root.setMessage("")
	if root.Doc.ColumnMode {
		root.moveLeftOne(ctx)
	} else {
		root.moveLeft(root.Doc.HScrollWidthNum)
	}
}

// mouseSelect handles mouse selection.
func (root *Root) mouseSelect(ctx context.Context, ev *tcell.EventMouse) bool {
	button := ev.Buttons()

	// Handle middle button paste regardless of state
	if button == tcell.ButtonMiddle {
		root.Paste(ctx)
		root.setMessage("Paste")
		return true
	}

	switch root.scr.mouseSelect {
	case SelectNone:
		return root.handleSelectNone(ctx, ev, button)
	case SelectActive:
		return root.handleSelectActive(ctx, ev, button)
	case SelectCopied:
		return root.handleSelectCopied(ctx, ev, button)
	default:
		return false
	}
}

// handleSelectNone handles mouse events when no selection is active.
func (root *Root) handleSelectNone(ctx context.Context, ev *tcell.EventMouse, button tcell.ButtonMask) bool {
	if button == tcell.ButtonPrimary {
		return root.handlePrimaryButtonClick(ctx, ev)
	}

	if button == tcell.ButtonSecondary {
		return root.handleSecondaryButtonClick(ctx, ev)
	}

	return false
}

// handleSelectCopied handles mouse events when selection is copied.
func (root *Root) handleSelectCopied(ctx context.Context, ev *tcell.EventMouse, button tcell.ButtonMask) bool {
	if button != tcell.ButtonPrimary {
		return false
	}

	// Reset previous selection before handling new click
	root.resetSelect()
	return root.handlePrimaryButtonClick(ctx, ev)
}

// handlePrimaryButtonClick handles single/double/triple click events.
func (root *Root) handlePrimaryButtonClick(ctx context.Context, ev *tcell.EventMouse) bool {
	x, y := ev.Position()
	mod := ev.Modifiers()
	now := time.Now()

	// Alt+click extension has priority over click type detection
	if mod&tcell.ModAlt != 0 && root.scr.hasAnchorPoint {
		// Update click state for Alt+click (to maintain consistency)
		root.updateClickState(x, y, now)
		return root.extendSelectionWithAltClick(ev)
	}

	clickType := root.checkClickType(x, y, now)

	switch clickType {
	case ClickTriple:
		root.handleTripleClick(ctx, ev)
		root.resetClickState()
		return true
	case ClickDouble:
		root.handleDoubleClick(ctx, ev)
		root.updateClickState(x, y, now)
		return true
	case ClickExpired:
		root.resetClickState()
		fallthrough
	case ClickSingle:
		root.updateClickState(x, y, now)
		root.startSelection(x, y, ev.Modifiers())
		return true
	}

	return false
}

func (root *Root) handleSecondaryButtonClick(ctx context.Context, ev *tcell.EventMouse) bool {
	if !root.scr.hasAnchorPoint {
		return false
	}
	x, y := ev.Position()
	root.scr.x2, root.scr.y2 = root.adjustPositionForWideChar(x, y)
	root.CopySelect(ctx)
	root.scr.mousePressed = false
	return true
}

// extendSelectionWithAltClick extends the current selection to the Alt+click position.
// This implements the anchor-and-extend selection workflow where the first click
// sets an anchor point and Alt+click extends the selection to the new position.
func (root *Root) extendSelectionWithAltClick(ev *tcell.EventMouse) bool {
	x, y := ev.Position()
	root.scr.x2, root.scr.y2 = root.adjustPositionForWideChar(x, y)
	root.scr.mouseSelect = SelectActive
	return true
}

// startSelection initializes a new selection.
func (root *Root) startSelection(x, y int, modifiers tcell.ModMask) {
	x, y = root.adjustPositionForWideChar(x, y)
	root.scr.x1, root.scr.y1 = x, y
	root.scr.x2, root.scr.y2 = x, y

	root.scr.mouseSelect = SelectActive
	root.scr.hasAnchorPoint = true
	root.scr.mousePressed = true
	root.scr.mouseRectangle = false
	// If Ctrl is pressed, enable rectangle selection
	if modifiers&tcell.ModCtrl != 0 {
		root.scr.mouseRectangle = true
	}
}

// handleSelectActive handles mouse events during active selection.
func (root *Root) handleSelectActive(ctx context.Context, ev *tcell.EventMouse, button tcell.ButtonMask) bool {
	switch button {
	case tcell.ButtonPrimary:
		x, y := ev.Position()
		root.scr.x2, root.scr.y2 = root.adjustPositionForWideChar(x, y)
		return true
	case tcell.ButtonNone:
		// Check if mouse has moved enough to be considered a selection
		if root.scr.x1 != root.scr.x2 || root.scr.y1 != root.scr.y2 {
			root.CopySelect(ctx)
		} else {
			// No selection made, reset
			root.scr.mouseSelect = SelectNone
			root.scr.mousePressed = false
		}
		return true
	default:
		return true
	}
}

// adjustPositionForWideChar adjusts the position if a wide character is clicked.
func (root *Root) adjustPositionForWideChar(x, y int) (int, int) {
	p, _, _ := root.Screen.Get(x, y)
	if p == " " && x > 0 {
		_, _, w := root.Screen.Get(x-1, y) // Adjust for clicking the second half of a wide character
		if w == 2 {
			x--
		}
	}
	return x, y
}

// resetClickState resets the click state.
func (root *Root) resetClickState() {
	root.clickState.clickCount = 0
	root.clickState.lastClickTime = time.Time{}
	root.clickState.lastClickX = 0
	root.clickState.lastClickY = 0
}

// checkClickType determines the type of click based on timing and position.
func (root *Root) checkClickType(x, y int, now time.Time) ClickType {
	if root.clickState.clickCount == 0 {
		return ClickSingle
	}

	timeDiff := now.Sub(root.clickState.lastClickTime)
	if timeDiff > ClickInterval {
		return ClickExpired
	}

	distanceX := abs(x - root.clickState.lastClickX)
	distanceY := abs(y - root.clickState.lastClickY)

	if distanceX <= ClickDistance && distanceY <= ClickDistance {
		switch root.clickState.clickCount {
		case 1:
			return ClickDouble
		case 2:
			return ClickTriple
		}
	}
	return ClickSingle
}

// handleDoubleClick handles double click events for word/column selection (triple click uses handleTripleClick).
func (root *Root) handleDoubleClick(ctx context.Context, ev *tcell.EventMouse) {
	root.doubleClickSetRange(ev)

	// Check if a valid selection range was created
	if root.scr.x1 == root.scr.x2 && root.scr.y1 == root.scr.y2 {
		// No selection range found, clear anchor and reset
		root.resetSelect()
		return
	}
	root.scr.mouseSelect = SelectCopied
	root.scr.mousePressed = false
	root.CopySelect(ctx)
}

// doubleClickSetRange sets the selection range for double click events.
func (root *Root) doubleClickSetRange(ev *tcell.EventMouse) {
	x, y := ev.Position()
	ln := root.scr.lineNumber(y)
	lineC, ok := root.scr.lines[ln.number]
	if !ok || !lineC.valid {
		root.scr.x1, root.scr.y1 = x, y
		root.scr.x2, root.scr.y2 = x, y
		return
	}

	if len(lineC.columnRanges) > 0 {
		startX, startY, endX, endY := root.findColumnBoundaries(x, y, lineC, ln)
		if startX != endX || startY != endY {
			root.scr.x1, root.scr.y1 = startX, startY
			root.scr.x2, root.scr.y2 = endX, endY
			return
		}
		// If no column found, fall through to word selection.
	}

	startX, startY, endX, endY := root.findWordBoundariesInLine(x, y, lineC, ln)
	root.scr.x1, root.scr.y1 = startX, startY
	root.scr.x2, root.scr.y2 = endX, endY
}

// updateClickState updates the click state.
func (root *Root) updateClickState(x, y int, now time.Time) {
	root.clickState.lastClickTime = now
	root.clickState.lastClickX = x
	root.clickState.lastClickY = y
	root.clickState.clickCount++
}

// findColumnBoundaries selects the entire column at the given position.
func (root *Root) findColumnBoundaries(x, y int, lineC LineC, ln LineNumber) (int, int, int, int) {
	contentX := root.Doc.visibleScrollX() + (x - root.Doc.bodyStartX) + branchWidth(lineC.lc, ln.wrap, root.scr.vWidth, root.Doc.bodyStartX)
	startCol, endCol, ok := findColumnRange(contentX, lineC.columnRanges)
	if !ok {
		return x, y, x, y
	}
	startX := x - (contentX - startCol)
	startY := y
	for startX < root.Doc.bodyStartX {
		startY--
		startX = root.scr.vWidth - (root.Doc.bodyStartX - startX)
	}
	endX := x + (endCol - contentX) - 1
	endY := y
	if !root.Doc.WrapMode {
		return startX, startY, endX, endY
	}
	// Handle wrapping for endX
	wrappedX := root.scr.vWidth - 1
	for endX > root.scr.vWidth-1 {
		prevIdx := wrappedX
		if prevIdx >= 0 && prevIdx < len(lineC.lc) && lineC.lc[prevIdx].width == 2 {
			endX++
		}
		endY++
		endX = root.Doc.bodyStartX + (endX - root.scr.vWidth)
		wrappedX += root.scr.vWidth
	}
	return startX, startY, endX, endY
}

// findWordBoundariesInLine selects the word at the given position.
func (root *Root) findWordBoundariesInLine(x, y int, lineC LineC, ln LineNumber) (int, int, int, int) {
	scrollX := root.Doc.visibleScrollX()
	x = scrollX + (x - root.Doc.bodyStartX)
	contentX := x + branchWidth(lineC.lc, ln.wrap, root.scr.vWidth, root.Doc.bodyStartX)
	if contentX < 0 || contentX >= len(lineC.lc) {
		// Out of bounds: return clicked position only
		return x + root.Doc.bodyStartX, y, x + root.Doc.bodyStartX, y
	}
	charType := getCharTypeAt(lineC, contentX)
	startX := x
	startY := y
	for ln.wrap >= 0 {
		testContentX := (startX - 1) + branchWidth(lineC.lc, ln.wrap, root.scr.vWidth, root.Doc.bodyStartX)
		if getCharTypeAt(lineC, testContentX) != charType {
			break
		}
		startX--
		if root.Doc.WrapMode && startX < 0 {
			if ln.wrap == 0 {
				break
			}
			ln.wrap--
			startX = root.Doc.bodyWidth
			startY--
		}
	}
	endX := startX
	endY := startY
	for endX < len(lineC.lc)-1 {
		testContentX := (endX + 1) + branchWidth(lineC.lc, ln.wrap, root.scr.vWidth, root.Doc.bodyStartX)
		if getCharTypeAt(lineC, testContentX) != charType {
			break
		}
		endX++
		if root.Doc.WrapMode && endX > root.Doc.bodyWidth {
			endX = 0
			endY++
			ln.wrap++
		}
	}
	return (startX + root.Doc.bodyStartX) - scrollX, startY, (endX + root.Doc.bodyStartX) - scrollX, endY
}

// findColumnRange returns the start and end of the column range containing contentX, or ok=false if not found.
func findColumnRange(contentX int, columnRanges []columnRange) (start, end int, ok bool) {
	for _, colRange := range columnRanges {
		if contentX >= colRange.start && contentX <= colRange.end {
			return colRange.start, colRange.end, true
		}
	}
	return 0, 0, false
}

// getCharTypeAt returns character type at the given content position.
func getCharTypeAt(line LineC, contentX int) int {
	if contentX < 0 || contentX >= len(line.lc) {
		return charTypeWhitespace // Out of bounds treated as whitespace
	}
	content := line.lc[contentX]
	char := firstRune(content.str)
	width := content.width
	if width == 0 && char == 0 {
		if contentX == 0 {
			return charTypeOther
		}
		// If width is 0, check the previous character.
		char = firstRune(line.lc[contentX-1].str)
	}
	if char == ' ' || char == '\t' {
		return charTypeWhitespace
	}
	if unicode.IsLetter(char) || unicode.IsDigit(char) || char == '_' {
		return charTypeAlphanumeric
	}
	return charTypeOther
}

// handleTripleClick handles triple click events (selects the whole line).
func (root *Root) handleTripleClick(ctx context.Context, ev *tcell.EventMouse) {
	x, y := ev.Position()
	ln := root.scr.lineNumber(y)
	ln.wrap = 0
	// Start with y at the beginning of the line.
	y = root.scr.lineY(ln)
	lineC, ok := root.scr.lines[ln.number]
	if !ok || !lineC.valid {
		root.scr.x1, root.scr.y1 = x, y
		root.scr.x2, root.scr.y2 = x, y
	} else {
		root.scr.x1, root.scr.y1 = root.Doc.bodyStartX, y
		lastY := y
		for endY := y; endY < len(root.scr.numbers) && root.scr.lineNumber(endY).number == ln.number; endY++ {
			lastY = endY
		}
		root.scr.x2, root.scr.y2 = root.Doc.bodyStartX+root.scr.vWidth-1, lastY
	}
	root.scr.mouseSelect = SelectCopied
	root.scr.mousePressed = false
	root.CopySelect(ctx)
}

// resetSelect resets the selection.
func (root *Root) resetSelect() {
	root.scr.mouseSelect = SelectNone
	root.scr.x1, root.scr.y1 = 0, 0
	root.scr.x2, root.scr.y2 = 0, 0
	root.scr.mousePressed = false
	root.scr.hasAnchorPoint = false
	root.setMessage("")
}

// eventCopySelect represents a mouse select event.
type eventCopySelect struct {
	tcell.EventTime
}

// CopySelect fires the eventCopySelect event.
func (root *Root) CopySelect(context.Context) {
	root.scr.mouseSelect = SelectCopied
	root.scr.mousePressed = false

	root.sendCopySelect()
}

func (root *Root) sendCopySelect() {
	ev := &eventCopySelect{}
	ev.SetEventNow()
	root.postEvent(ev)
}

// copyToClipboard writes the selection to the clipboard.
func (root *Root) copyToClipboard(ctx context.Context) {
	str, err := root.rangeToString(root.scr.x1, root.scr.y1, root.scr.x2, root.scr.y2)
	if err != nil {
		root.debugMessage("copyToClipboard: " + err.Error())
		return
	}
	if len(str) == 0 {
		return
	}

	root.copyClipboard(ctx, str)
	root.setMessage("Copy")
}

// selectClipboardMethod determines the clipboard method when it is not
// explicitly configured. OSC52 is used when the terminal reports support or
// when the system clipboard is unavailable.
// Some terminals support OSC52 without advertising it, so the system clipboard
// may be unusable even though OSC52 works. This includes older Windows Terminal
// versions running ov inside WSL.
func selectClipboardMethod(configured string, hasClipboard, systemAvailable bool) string {
	if configured == "OSC52" || configured == "system" {
		return configured
	}
	if hasClipboard || !systemAvailable {
		return "OSC52"
	}
	return "system"
}

// copyClipboard copies the string to the clipboard.
// The method of copying to the clipboard is determined by the configuration.
// Supported methods: "OSC52" (terminal escape sequence), "system" (native clipboard).
func (root *Root) copyClipboard(ctx context.Context, str string) {
	switch root.Config.ClipboardMethod {
	case "OSC52":
		root.Screen.SetClipboard([]byte(str))
	default: // "system" (use system clipboard)
		_, err := clipboard.Write(ctx, clipboard.FmtText, []byte(str))
		if err != nil {
			root.debugMessage("copyClipboard: " + err.Error())
			// Fall back to OSC52 when the system clipboard is unavailable.
			root.Screen.SetClipboard([]byte(str))
		}
	}
}

type eventPaste struct {
	tcell.EventTime
}

// Paste fires the eventPaste event.
func (root *Root) Paste(context.Context) {
	root.sendPaste()
}

func (root *Root) sendPaste() {
	ev := &eventPaste{}
	ev.SetEventNow()
	root.postEvent(ev)
}

// pasteFromClipboard writes a string from the clipboard.
func (root *Root) pasteFromClipboard(ctx context.Context) {
	input := root.input
	if input.Event.Mode() == Normal {
		return
	}

	buf, err := clipboard.Read(ctx, clipboard.FmtText)
	if err != nil {
		root.debugMessage("pasteFromClipboard: " + err.Error())
		return
	}
	str := string(buf)
	left, right := splitAtWidth(input.value, input.cursorX)
	input.value = left + str + right
	input.cursorX += stringWidth(str)
}

func (root *Root) rangeToString(startX, startY, endX, endY int) (string, error) {
	startX, startY, endX, endY = normalizeRange(startX, startY, endX, endY)
	if root.scr.mouseRectangle {
		return root.scr.rectangleToString(root.Doc, startX, startY, endX, endY)
	}
	return root.scr.lineRangeToString(root.Doc, startX, startY, endX, endY)
}

func normalizeRange(startX, startY, endX, endY int) (int, int, int, int) {
	if endY < startY {
		startY, endY = endY, startY
		startX, endX = endX, startX
	}
	if startY == endY {
		if endX < startX {
			startX, endX = endX, startX
		}
	}
	return startX, startY, endX, endY
}

// lineRangeToString returns the selection.
// The arguments must be startX <= endX and startY <= endY.
// ...◼◻◻◻◻◻
// ◻◻◻◻◻◻◻◻
// ◻◻◻◼......
func (scr SCR) lineRangeToString(m *Document, startX, startY, endX, endY int) (string, error) {
	l1 := scr.lineNumber(startY)
	lineC1, ok := scr.lines[l1.number]
	if !ok || !lineC1.valid {
		return "", ErrOutOfRange
	}
	wx1 := branchWidth(lineC1.lc, l1.wrap, scr.vWidth, m.bodyStartX)
	var l2 LineNumber
	for y := endY; ; y-- {
		l := scr.lineNumber(y)
		if l.number < m.BufEndNum() {
			l2 = l
			endY = y
			break
		}
	}

	lineC2, ok := scr.lines[l2.number]
	if !ok || !lineC2.valid {
		return "", ErrOutOfRange
	}
	wx2 := branchWidth(lineC2.lc, l2.wrap, scr.vWidth, m.bodyStartX)
	scrollX := m.visibleScrollX()
	if l1.number == l2.number {
		x1 := scrollX + startX + wx1
		x2 := scrollX + endX + wx2
		return selectLine(lineC1, m.bodyStartX, x1, x2+1), nil
	}

	var buff strings.Builder

	first := selectLine(lineC1, m.bodyStartX, scrollX+startX+wx1, -1)
	buff.WriteString(first)
	buff.WriteByte('\n')

	for y := startY + 1; y < endY; y++ {
		ln := scr.lineNumber(y)
		if ln.number == l1.number || ln.number == l2.number || ln.wrap > 0 {
			continue
		}
		lineC, ok := scr.lines[ln.number]
		if !ok || !lineC.valid {
			break
		}
		str := selectLine(lineC, m.bodyStartX, scrollX, -1)
		buff.WriteString(str)
		buff.WriteByte('\n')
	}

	last := selectLine(lineC2, m.bodyStartX, 0, scrollX+endX+wx2+1)
	buff.WriteString(last)
	return buff.String(), nil
}

// rectangleToByte returns a rectangular range.
// The arguments must be startX <= endX and startY <= endY.
// ...◼◻◻...
// ...◻◻◻...
// ...◻◻◼...
func (scr SCR) rectangleToString(m *Document, startX, startY, endX, endY int) (string, error) {
	var buff strings.Builder
	scrollX := m.visibleScrollX()
	for y := startY; y <= endY; y++ {
		ln := scr.lineNumber(y)
		lineC, ok := scr.lines[ln.number]
		if !ok || !lineC.valid {
			break
		}
		wx := branchWidth(lineC.lc, ln.wrap, scr.vWidth, m.bodyStartX)
		str := selectLine(lineC, m.bodyStartX, scrollX+startX+wx, scrollX+endX+wx+1)
		buff.WriteString(str)
		buff.WriteByte('\n')
	}
	return buff.String(), nil
}

// branchWidth returns the leftmost position of the number of wrapped line.
// If the wide character is at the right end, it may wrap one character forward.
func branchWidth(lc contents, branch int, width int, offset int) int {
	branchCount := 0
	w := offset
	x := 0
	for _, c := range lc {
		if w+c.width > width {
			branchCount++
			w = offset
		}
		if branchCount >= branch {
			break
		}
		w += c.width
		x += c.width
	}
	return x
}

// selectLine returns a string in the specified range on one line.
// startX: start position (relative to the visible area), endX: end position (relative to the visible area, exclusive).
// If endX is -1, the substring from startX to the end of the line is returned.
// If the normalized start position is greater than the normalized end position, an empty string is returned.
func selectLine(lineC LineC, offset int, startX int, endX int) string {
	maxX := len(lineC.lc)

	startX -= offset
	startX = min(max(0, startX), maxX)
	start := lineC.pos.n(startX)
	if start > len(lineC.str) {
		log.Printf("selectLine:len(%d):start(%d)\n", len(lineC.str), start)
		return ""
	}

	// -1 is a special max value.
	if endX == -1 {
		return lineC.str[start:]
	}

	endX -= offset
	endX = min(max(0, endX), maxX)
	end := lineC.pos.n(endX)
	if end > len(lineC.str) || start > end {
		log.Printf("selectLine:len(%d):start(%d):end(%d)\n", len(lineC.str), start, end)
		return ""
	}

	return lineC.str[start:end]
}
