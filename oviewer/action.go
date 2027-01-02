package oviewer

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/term"
)

// toggleWrapMode toggles wrapMode each time it is called.
func (root *Root) toggleWrapMode(context.Context) {
	m := root.Doc
	m.WrapMode = !m.WrapMode
	root.resetSelect()
	if m.Converter == convWordWrap {
		m.Converter = convEscaped
		m.ClearCache()
	}

	// Move cursor to correct position
	x, err := m.optimalX(root.scr, m.columnCursor)
	if err != nil {
		root.setMessageLog(err.Error())
		return
	}
	m.scrollX = x
	root.setMessagef("Set WrapMode %t", m.WrapMode)
}

// toggleWordWrap toggles word wrap mode each time it is called.
func (root *Root) toggleWordWrap(context.Context) {
	m := root.Doc
	m.ClearCache()
	root.resetSelect()
	if m.Converter != convWordWrap {
		m.Converter = convWordWrap
		m.WrapMode = true
	} else {
		m.Converter = convEscaped
		m.WrapMode = false
	}
	root.setMessagef("Set WordWrap %t", m.Converter == convWordWrap)
}

// toggleColumnMode toggles ColumnMode each time it is called.
func (root *Root) toggleColumnMode(context.Context) {
	root.Doc.ColumnMode = !root.Doc.ColumnMode

	if root.Doc.ColumnMode {
		root.prepareLines(root.scr.lines)
		root.Doc.columnCursor = root.Doc.optimalCursor(root.scr, root.Doc.columnCursor)
	}
	root.setMessagef("Set ColumnMode %t", root.Doc.ColumnMode)
}

// toggleColumnWidth toggles ColumnWidth each time it is called.
func (root *Root) toggleColumnWidth(context.Context) {
	if root.Doc.ColumnWidth {
		root.Doc.ColumnWidth = false
		root.Doc.ColumnMode = false
	} else {
		root.Doc.ColumnWidth = true
		root.Doc.ColumnMode = true
	}
	root.Doc.columnWidths = nil
	root.setMessagef("Set ColumnWidth %t", root.Doc.ColumnWidth)
}

// toggleAlternateRows toggles the AlternateRows each time it is called.
func (root *Root) toggleAlternateRows(context.Context) {
	root.Doc.AlternateRows = !root.Doc.AlternateRows
	root.setMessagef("Set AlternateRows %t", root.Doc.AlternateRows)
}

// toggleLineNumMode toggles LineNumMode every time it is called.
func (root *Root) toggleLineNumMode(ctx context.Context) {
	root.Doc.LineNumMode = !root.Doc.LineNumMode
	if root.Doc.Converter == convWordWrap {
		root.Doc.ClearCache()
	}
	root.ViewSync(ctx)
	root.setMessagef("Set LineNumMode %t", root.Doc.LineNumMode)
}

// togglePlain toggles plain mode.
func (root *Root) togglePlain(context.Context) {
	root.Doc.PlainMode = !root.Doc.PlainMode
	root.setMessagef("Set PlainMode %t", root.Doc.PlainMode)
}

// toggleRainbow toggles the column rainbow mode.
// When enabled, each column will be displayed in a different color for better visual distinction.
func (root *Root) toggleRainbow(context.Context) {
	root.Doc.ColumnRainbow = !root.Doc.ColumnRainbow
	root.setMessagef("Set Column Rainbow Mode %t", root.Doc.ColumnRainbow)
}

// toggleFollowMode toggles follow mode.
func (root *Root) toggleFollowMode(context.Context) {
	root.Doc.setFollowMode(!root.Doc.followModeEnabled())
	root.Doc.pauseFollow = false
}

// toggleFollowAll toggles follow all mode.
func (root *Root) toggleFollowAll(context.Context) {
	root.setFollowAll(!root.followAllEnabled())
	root.Doc.pauseFollow = false
	root.mu.Lock()
	for _, doc := range root.DocList {
		doc.latestNum = doc.BufEndNum()
	}
	root.mu.Unlock()
}

// toggleFollowSection toggles follow section mode.
func (root *Root) toggleFollowSection(context.Context) {
	root.Doc.pauseFollow = false
	root.Doc.setFollowSection(!root.Doc.followSectionEnabled())
}

// toggleHideOtherSection toggles hide other section mode.
func (root *Root) toggleHideOtherSection(context.Context) {
	root.Doc.HideOtherSection = !root.Doc.HideOtherSection
	root.setMessagef("Set HideOtherSection %t", root.Doc.HideOtherSection)
}

// toggleMouse toggles mouse control.
// When disabled, the mouse is controlled on the terminal side.
func (root *Root) toggleMouse(context.Context) {
	root.Config.DisableMouse = !root.Config.DisableMouse
	if root.Config.DisableMouse {
		root.resetSelect()
		root.Screen.DisableMouse()
		root.setMessage("Disable Mouse")
	} else {
		root.Screen.EnableMouse(MouseFlags)
		root.setMessage("Enable Mouse")
	}
}

// toggleStatusLine toggles the status line visibility.
func (root *Root) toggleStatusLine(context.Context) {
	root.Doc.StatusLine = !root.Doc.StatusLine
	if root.Doc.StatusLine {
		root.setMessage("Status Line shown")
	} else {
		root.setMessage("Status Line hidden")
	}
}

// unHighlight disables highlighting until the next search.
func (root *Root) unHighlight(context.Context) {
	root.undoHighlight = true
}

// toggleRuler cycles through the ruler types (None, Relative, Absolute) each time it is called.
func (root *Root) toggleRuler(ctx context.Context) {
	switch root.Doc.RulerType {
	case RulerNone:
		root.Doc.RulerType = RulerRelative
	case RulerRelative:
		root.Doc.RulerType = RulerAbsolute
	case RulerAbsolute:
		root.Doc.RulerType = RulerNone
	}
	root.setMessagef("Set Ruler %s", root.Doc.RulerType.String())
	root.resetSelect()
	root.ViewSync(ctx)
}

// closeFile requests the file to be closed.
func (root *Root) closeFile(context.Context) {
	if err := root.Doc.closeFile(); err != nil {
		root.setMessageLog(err.Error())
		return
	}
	root.setMessageLogf("close file %s", root.Doc.FileName)
}

// reload performs a reload of the current document.
func (root *Root) reload(m *Document) {
	if err := m.reload(); err != nil {
		root.setMessageLogf("cannot reload: %s", err)
		return
	}
	root.releaseEventBuffer()
	// Reserve time to read.
	time.Sleep(100 * time.Millisecond)
	root.setMessageLogf("reload file %s", root.Doc.FileName)
}

// toggleWatch toggles watch mode.
func (root *Root) toggleWatch(context.Context) {
	if root.Doc.WatchMode {
		root.Doc.unwatchMode()
	} else {
		root.Doc.watchMode()
	}
	root.Doc.watchRestart.Store(true)
}

// watchControl start/stop watch mode.
func (root *Root) watchControl() {
	m := root.Doc
	m.WatchInterval = max(m.WatchInterval, 1)
	if m.tickerState.Load() {
		m.tickerDone <- struct{}{}
		<-m.tickerDone
	}
	if !root.Doc.WatchMode {
		return
	}
	log.Printf("watch start at interval: %d\n", m.WatchInterval)
	m.ticker = time.NewTicker(time.Duration(m.WatchInterval) * time.Second)
	m.tickerState.Store(true)
	go func() {
		for {
			select {
			case <-m.tickerDone:
				log.Println("watch stop")
				m.ticker.Stop()
				m.tickerState.Store(false)
				m.tickerDone <- struct{}{}
				return
			case <-m.ticker.C:
				root.sendReload(m)
			}
		}
	}()
}

// searchGo will go to the line with the matching term after searching.
// Jump by section if JumpTargetSection is true.
func (root *Root) searchGo(ctx context.Context, lN int, searcher Searcher) {
	root.setPauseFollow()
	root.resetSelect()
	root.Doc.lastSearchLN = lN
	start, end := root.searchXPos(searcher, lN)
	if root.Doc.jumpTargetSection {
		root.Doc.searchGoSection(ctx, lN, start, end)
		return
	}
	root.debugMessage(fmt.Sprintf("searchGo:%d->%d", root.Doc.topLN, lN))
	root.Doc.searchGoTo(lN, start, end)
}

// goLine will move to the specified line.
// decimal number > line number
// 10 -> line 10.
// decimal number + "." + decimal number > line number + number of wrapping lines
// 10.5 -> line 10 + 5 wrapping lines.
// "." + decimal is a percentage position
// .5 -> 50% of the way down the file.
// decimal + "%" is a percentage position
// 50% -> 50% of the way down the file.
// "bottom" moves to the bottom of the file.
func (root *Root) goLine(input string) {
	if len(input) == 0 {
		return
	}
	root.resetSelect()

	if strings.EqualFold(input, "bottom") {
		root.Doc.moveBottom()
		// Follow mode is unconditionally resumed when moving to the bottom.
		root.Doc.pauseFollow = false
		root.setMessage("Moved to bottom")
		return
	}

	num, err := calcPosition(input, root.Doc.BufEndNum())
	if err != nil {
		root.setMessage(ErrInvalidNumber.Error())
		return
	}

	if root.Doc.seekable && !root.Doc.BufEOF() {
		if strings.HasPrefix(input, ".") || strings.HasSuffix(input, "%") {
			root.Doc.WaitEOF()
		} else if line := int(num) - 1; line >= root.Doc.BufEndNum() {
			root.Doc.waitLine(line)
		}
		num, err = calcPosition(input, root.Doc.BufEndNum())
		if err != nil {
			root.setMessage(ErrInvalidNumber.Error())
			return
		}
	}

	integerPart, fractionalPart := math.Modf(num)
	lN := int(integerPart)
	// The fractional part is a single digit (the nTh wrapping line).
	// Round instead of truncate, because float64 cannot represent values
	// like 3.4 exactly (3.4 - 3 = 0.39999...), which would truncate to 3.
	nTh := min(int(math.Round(fractionalPart*10)), 9)
	if root.Doc.BufEndNum() > 0 {
		line := min(max(lN-1, 0), root.Doc.BufEndNum()-1)
		root.Doc.loadLine(line)
	}
	if nTh == 0 {
		lN = root.Doc.moveLine(lN - 1)
		root.Doc.showGotoF = true
		root.setMessagef("Moved to line %d", lN+1)
		return
	}
	lN, nTh = root.Doc.moveLineNth(lN-1, nTh)
	root.setMessagef("Moved to line %d.%d", lN+1, nTh)
}

// goLineNumber moves to the specified line number.
func (root *Root) goLineNumber(lN int) {
	root.resetSelect()
	lN = root.Doc.moveLine(lN - root.Doc.firstLine())
	root.setMessagef("Moved to line %d", lN+1)
}

// setHeader sets the number of lines in the header.
func (root *Root) setHeader(input string) {
	num, err := specifyOnScreen(input, root.scr.vHeight-1)
	if err != nil {
		root.setMessagef("Set header lines: %s", err.Error())
		return
	}
	if root.Doc.Header == num {
		return
	}

	root.Doc.Header = num
	root.Doc.columnWidths = nil
	root.setMessagef("Set header lines %d", num)
}

// setSkipLines sets the number of lines to skip.
func (root *Root) setSkipLines(input string) {
	num, err := specifyOnScreen(input, root.scr.vHeight-1)
	if err != nil {
		root.setMessagef("Set skip lines: %s", err.Error())
		return
	}
	if root.Doc.SkipLines == num {
		return
	}

	root.Doc.SkipLines = num
	root.Doc.columnWidths = nil
	root.setMessagef("Set skip lines %d", num)
}

// setSectionNum sets the number of section headers.
func (root *Root) setSectionNum(input string) {
	num, err := specifyOnScreen(input, root.scr.vHeight-1)
	if err != nil {
		root.setMessagef("Set section header num: %s", err.Error())
		return
	}
	if root.Doc.SectionHeaderNum == num {
		return
	}

	root.Doc.SectionHeaderNum = num
	root.setMessagef("Set section header num %d", num)
}

// specifyOnScreen checks if the input is a valid number.
func specifyOnScreen(input string, height int) (int, error) {
	num, err := strconv.Atoi(input)
	if err != nil {
		return 0, ErrInvalidNumber
	}
	if num < 0 || num > height {
		return 0, ErrOutOfRange
	}
	return num, nil
}

// suspend suspends the current screen display and runs the shell.
// It will return when you exit the shell.
func (root *Root) suspend(context.Context) {
	log.Println("Suspend")
	if err := root.Screen.Suspend(); err != nil {
		root.setMessageLog(err.Error())
		return
	}
	defer func() {
		log.Println("Resume")
		if err := root.Screen.Resume(); err != nil {
			log.Println(err)
		}
	}()

	subshell := os.Getenv("OV_SUBSHELL")
	// If the OS is something other than Windows
	// or if the environment variable Subshell is not set,
	// suspend with sigstop.
	if runtime.GOOS != "windows" && subshell != "1" {
		fmt.Println("suspended ov (use 'fg' to resume)")
		if err := suspendProcess(); err != nil {
			root.setMessageLog(err.Error())
		}
		return
	}

	// If the OS is Windows,
	// or if the environment variable Subshell is set,
	// start the subshell.
	fmt.Println("suspended ov (use 'exit' to resume)")
	shell := os.Getenv("SHELL")
	if err := root.subShell(shell); err != nil {
		root.setMessageLog(err.Error())
	}
}

// subShell starts a subshell and returns when it exits.
func (root *Root) subShell(shell string) error {
	if shell == "" {
		shell = getShell()
	}
	stdin := os.Stdin
	if !term.IsTerminal(int(stdin.Fd())) {
		tty, err := getTTY()
		if err != nil {
			return fmt.Errorf("failed to get stdin: %w", err)
		}
		defer closeFile(tty)
		stdin = tty
	}
	c := exec.Command(shell, "-l")
	c.Stdin = stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		return err
	}
	fmt.Println("resume ov")
	return nil
}

// setViewMode switches to the preset display mode.
func (root *Root) setViewMode(ctx context.Context, modeName string) {
	if modeName == "" {
		return
	}

	settings, err := root.modeConfig(modeName)
	if err != nil {
		n, s, err := root.modeNumberConfig(modeName)
		if err != nil {
			root.setMessageLog(err.Error())
			return
		}
		settings = s
		modeName = n
	}
	m := root.Doc
	m.RunTimeSettings = settings
	// Set caption.
	if settings.Caption != "" {
		m.Caption = settings.Caption
	}
	m.regexpCompile()
	m.ClearCache()
	root.ViewSync(ctx)
	root.setMessageLogf("Set mode %s", modeName)
}

// resetViewMode resets the current view mode to the General settings.
func (root *Root) resetViewMode(ctx context.Context) {
	m := root.Doc
	m.RunTimeSettings = root.generalRunTimeSettings()
	m.regexpCompile()
	m.ClearCache()
	root.ViewSync(ctx)
	root.setMessageLog("Reset mode to general")
}

// generalRunTimeSettings returns the general runtime settings.
func (root *Root) generalRunTimeSettings() RunTimeSettings {
	settings := setOldStyle(NewRunTimeSettings(), root.Config)
	settings = setOldPrompt(settings, root.Config)
	settings = updateRunTimeSettings(settings, root.Config.General)
	return updateRunTimeSettings(settings, root.Doc.General)
}

// modeConfig returns the configuration of the specified mode.
func (root *Root) modeConfig(modeName string) (RunTimeSettings, error) {
	if modeName == nameGeneral {
		settings := updateRunTimeSettings(root.Doc.RunTimeSettings, root.Config.General)
		return settings, nil
	}

	viewMode, ok := root.Config.Mode[modeName]
	if !ok {
		return RunTimeSettings{}, fmt.Errorf("%w: %s", ErrInvalidModeName, modeName)
	}
	settings := updateRunTimeSettings(root.Doc.RunTimeSettings, viewMode)
	return settings, nil
}

// modeNumberConfig returns the configuration of the specified mode number.
func (root *Root) modeNumberConfig(str string) (string, RunTimeSettings, error) {
	n, err := strconv.Atoi(str)
	if err != nil {
		return "", RunTimeSettings{}, fmt.Errorf("%w: %s", ErrInvalidModeName, str)
	}
	list := ListViewMode(root.Config)
	if n < 0 || n >= len(list) {
		return "", RunTimeSettings{}, fmt.Errorf("%w: %s", ErrInvalidModeName, str)
	}
	name := list[n]
	settings, err := root.modeConfig(name)
	if err != nil {
		return "", RunTimeSettings{}, err
	}
	return name, settings, nil
}

// setConverter sets the converter type.
func (root *Root) setConverter(ctx context.Context, name string) {
	m := root.Doc
	if m.Converter == name {
		return
	}
	m.Converter = name
	m.ClearCache()
	root.ViewSync(ctx)
	root.setMessagef("Set %s converter", name)
}

// alignFormat sets converter type to align.
func (root *Root) alignFormat(ctx context.Context) {
	if root.Doc.Converter == convAlign {
		root.esFormat(ctx)
		return
	}
	root.setConverter(ctx, convAlign)
}

// rawFormat sets converter type to raw.
func (root *Root) rawFormat(ctx context.Context) {
	if root.Doc.Converter == convRaw {
		root.esFormat(ctx)
		return
	}
	root.setConverter(ctx, convRaw)
}

// esFormat sets converter type to es.
func (root *Root) esFormat(ctx context.Context) {
	root.setConverter(ctx, convEscaped)
}

// setDelimiter sets the delimiter string.
func (root *Root) setDelimiter(input string) {
	root.Doc.setDelimiter(input)
	root.prepareLines(root.scr.lines)
	root.Doc.columnCursor = root.Doc.optimalCursor(root.scr, root.Doc.columnCursor)
	root.setMessagef("Set delimiter %s", input)
}

// setTabWidth sets the tab width.
func (root *Root) setTabWidth(input string) {
	width, err := strconv.Atoi(input)
	if err != nil {
		root.setMessage(ErrInvalidNumber.Error())
		return
	}
	if root.Doc.TabWidth == width {
		return
	}

	root.Doc.TabWidth = width
	root.setMessagef("Set tab width %d", width)
	root.Doc.ClearCache()
}

// setBreakIndent sets the indentation for wrapped lines.
func (root *Root) setBreakIndent(input string) {
	if input != "L" {
		number := input
		if strings.HasPrefix(input, "L+") || strings.HasPrefix(input, "L-") {
			number = input[1:]
		}
		if _, err := strconv.Atoi(number); err != nil {
			root.setMessage(ErrInvalidNumber.Error())
			return
		}
	}
	if root.Doc.BreakIndent == input {
		return
	}

	root.Doc.BreakIndent = input
	root.Doc.ClearCache()
	root.setMessagef("Set break indent %s", input)
}

// setSignMode sets the display marker bitmask.
func (root *Root) setSignMode(input string) {
	mode, err := strconv.Atoi(input)
	if err != nil {
		root.setMessage(ErrInvalidNumber.Error())
		return
	}
	if mode < 0 || mode&^int(SignBreak|SignContinue|SignTrunc) != 0 {
		root.setMessage(ErrInvalidNumber.Error())
		return
	}
	if root.Doc.SignMode == mode {
		return
	}

	root.Doc.SignMode = mode
	root.Doc.ClearCache()
	root.setMessagef("Set sign mode %d", mode)
}

// setWatchInterval sets the Watch interval.
func (root *Root) setWatchInterval(input string) {
	interval, err := strconv.Atoi(input)
	if err != nil {
		root.setMessage(ErrInvalidNumber.Error())
		return
	}
	if root.Doc.WatchInterval == interval {
		return
	}

	root.Doc.WatchInterval = interval
	if root.Doc.WatchInterval == 0 {
		root.Doc.unwatchMode()
	} else {
		root.Doc.watchMode()
	}
	root.Doc.watchRestart.Store(true)
	root.setMessageLogf("Set watch interval %d", interval)
}

// setWriteBA sets the number before and after the line
// to be written at the end.
func (root *Root) setWriteBA(ctx context.Context, input string) {
	before, after, err := rangeBA(input)
	if err != nil {
		root.setMessage(ErrInvalidNumber.Error())
		return
	}
	root.Config.BeforeWriteOriginal = before
	root.Config.AfterWriteOriginal = after
	root.debugMessage(fmt.Sprintf("Before:After:%d:%d", root.Config.BeforeWriteOriginal, root.Config.AfterWriteOriginal))
	root.Config.IsWriteOnExit = true
	root.Quit(ctx)
}

// rangeBA returns the before after number from a string.
func rangeBA(str string) (int, int, error) {
	ba := strings.Split(str, ":")
	bstr := ba[0]
	if bstr == "" {
		bstr = "0"
	}
	before, err := strconv.Atoi(bstr)
	if err != nil {
		return 0, 0, err
	}

	if len(ba) == 1 {
		return before, 0, nil
	}

	astr := ba[1]
	if astr == "" {
		astr = "0"
	}
	after, err := strconv.Atoi(astr)
	if err != nil {
		return before, 0, err
	}
	return before, after, nil
}

// setSectionDelimiter sets the delimiter string.
func (root *Root) setSectionDelimiter(input string) {
	root.Doc.setSectionDelimiter(input)
	root.generateSectionList()
	root.setMessagef("Set section delimiter %s", input)
}

// setSectionStart sets the section start position.
func (root *Root) setSectionStart(input string) {
	num, err := strconv.Atoi(input)
	if err != nil {
		root.setMessagef("Set section start position: %s", ErrInvalidNumber.Error())
		return
	}
	if num < -root.scr.vHeight || num > root.scr.vHeight-1 {
		root.setMessagef("Set section start position: %s", ErrOutOfRange.Error())
		return
	}
	root.Doc.SectionStartPosition = num
	root.Doc.sectionListDirty = true
	root.generateSectionList()
	root.setMessagef("Set section start position %s", input)
}

// generateSectionList runs generateSectionList in a goroutine.
func (root *Root) generateSectionList() {
	if root.sidebarMode != SidebarModeSections {
		return
	}
	m := root.Doc
	if !m.sectionListDirty {
		return
	}
	if m.SectionDelimiter == "" {
		root.sendUpdateSections(nil)
		return
	}
	sectionDelimiter := m.SectionDelimiter
	sectionDelimiterReg := m.SectionDelimiterReg
	sectionStartPosition := m.SectionStartPosition
	searcher := NewSearcher(sectionDelimiter, sectionDelimiterReg, true, true)
	if searcher == nil {
		root.sendUpdateSections(nil)
		return
	}
	root.debugMessage("generate sectionList")
	ctx := context.Background()
	go func() {
		sections := m.allMatchedLines(ctx, searcher, sectionStartPosition)
		root.sendUpdateSections(sections)
	}()
}

// updateSectionList updates the section list.
// This function is called via the event channel.
func (root *Root) updateSectionList(ctx context.Context, sections MatchedLineList) {
	m := root.Doc
	m.sectionList = sections
	m.sectionListDirty = false
	root.setMessagef("Added %d sections", len(sections))
	root.debugMessage("update sectionList")
	root.ViewSync(ctx)
}

// setMultiColor set multiple strings to highlight with multiple colors.
func (root *Root) setMultiColor(input string) {
	root.Doc.setMultiColorWords(parseMultiColorWords(input))
	root.setMessagef("Set multicolor strings [%s]", input)
}

// parseMultiColorWords parses multi color words from input while preserving quoted groups.
func parseMultiColorWords(input string) []string {
	quoted := false
	fields := strings.FieldsFunc(input, func(r rune) bool {
		if r == '"' {
			quoted = !quoted
		}
		return !quoted && r == ' '
	})
	for i, v := range fields {
		fields[i] = strings.Trim(v, "\"")
	}
	return fields
}

// formatMultiColorWords formats words for the multicolor input field.
// Words containing spaces are wrapped in double quotes so they round-trip through parseMultiColorWords.
func formatMultiColorWords(words []string) string {
	formatted := make([]string, len(words))
	for i, word := range words {
		if strings.ContainsRune(word, ' ') {
			formatted[i] = "\"" + word + "\""
			continue
		}
		formatted[i] = word
	}
	return strings.Join(formatted, " ")
}

// setJumpTarget sets the position of the search result.
func (root *Root) setJumpTarget(input string) {
	if input == "" {
		return // no change
	}

	root.Doc.JumpTarget = input
	num, section := jumpPosition(input, root.scr.vHeight)
	root.Doc.jumpTargetSection = section
	if root.Doc.jumpTargetSection {
		root.setMessagef("Set JumpTarget section start")
		return
	}
	if num < 0 || num > root.scr.vHeight-1 {
		root.setMessagef("Set JumpTarget %d: %s", num, ErrOutOfRange.Error())
		return
	}
	if root.Doc.jumpTargetHeight == num {
		return
	}
	root.Doc.jumpTargetHeight = num
	root.setMessagef("Set JumpTarget %d", num)
}

// setVerticalHeader sets the vertical header position.
func (root *Root) setVerticalHeader(input string) {
	num, err := specifyOnScreen(input, root.scr.vWidth-1)
	if err != nil {
		root.setMessagef("Set vertical header: %s", err.Error())
		return
	}
	root.Doc.HeaderColumn = 0
	if root.Doc.VerticalHeader == num {
		return
	}

	root.Doc.VerticalHeader = num
	root.setMessagef("Set vertical header %d", num)
}

// setHeaderColumn sets the vertical header column position.
func (root *Root) setHeaderColumn(input string) {
	num, err := strconv.Atoi(input)
	if err != nil {
		root.setMessagef("Set vertical header column: %s", ErrInvalidNumber)
		return
	}
	root.Doc.VerticalHeader = 0
	if root.Doc.HeaderColumn == num {
		return
	}

	root.Doc.HeaderColumn = num
	root.setMessagef("Set vertical header column %d", num)
}

// resize is a wrapper function that calls viewSync.
func (root *Root) resize(ctx context.Context) {
	if root.Doc.Converter == convWordWrap {
		root.Doc.ClearCache()
	}
	root.ViewSync(ctx)
}

// jumpPosition determines the position of the jump.
func jumpPosition(str string, height int) (int, bool) {
	s := strings.ToLower(strings.Trim(str, " "))
	if len(s) == 0 {
		return 0, false
	}
	if s[0] == 's' {
		return 0, true
	}
	n, err := calcPosition(s, height)
	if err != nil {
		return 0, false
	}
	num := int(math.Round(n))
	if num < 0 {
		return (height - 1) + num, false
	}
	return num, false
}

// calcPosition returns the number from the length for positive
// numbers (1), returns dot.number for percentages (.5) = 50%,
// and returns the % after the number for percentages (50%). return.
func calcPosition(str string, length int) (float64, error) {
	if len(str) == 0 || str == "0" {
		return 0, nil
	}

	var p float64 = 0
	if strings.HasPrefix(str, ".") {
		// ".25" is the fraction 0.25, so parse it whole rather than
		// stripping the dot and dividing by a fixed 10.
		i, err := strconv.ParseFloat(str, 64)
		if err != nil {
			return 0, err
		}
		p = i
	}
	if strings.HasSuffix(str, "%") {
		str = strings.TrimRight(str, "%")
		i, err := strconv.ParseFloat(str, 64)
		if err != nil {
			return 0, err
		}
		p = i / 100
	}

	if p > 0 {
		return float64(length) * p, nil
	}

	num, err := strconv.ParseFloat(str, 64)
	if err != nil {
		return 0, err
	}
	return num, nil
}

// TailSync move to tail and sync.
func (root *Root) TailSync(ctx context.Context) {
	if !root.Doc.pauseFollow {
		root.Doc.moveBottom()
	}
	root.ViewSync(ctx)
}

// tailSection moves to the last section
// and adjusts to its original position.
func (root *Root) tailSection(ctx context.Context) {
	if root.Doc.pauseFollow {
		return
	}
	moved := root.Doc.topLN - root.Doc.lastSectionPosNum
	root.Doc.moveLastSection(ctx)
	if moved > 0 && (root.Doc.topLN+moved) < root.Doc.BufEndNum() {
		root.Doc.moveLine(root.Doc.topLN + moved)
	}
	root.Doc.lastSectionPosNum = root.Doc.topLN
}

// updateEndNum updates the last line number.
func (root *Root) updateEndNum() {
	root.debugMessage(fmt.Sprintf("Update EndNum:%d", root.Doc.BufEndNum()))
	root.prepareStartX()
	root.drawStatus()
	root.Screen.Sync()
}

// updateLatestNum updates the last line number in follow mode.
func (root *Root) updateLatestNum() bool {
	num := root.Doc.BufEndNum()
	if root.Doc.latestNum == num {
		return false
	}
	root.skipDraw = false
	root.Doc.latestNum = num
	return true
}

// follow monitors and switches the document update
// in follow mode.
func (root *Root) follow(ctx context.Context) {
	if root.updateLatestNum() {
		root.TailSync(ctx)
	}
}

// followAll monitors and switches all document updates
// in follow all mode.
func (root *Root) followAll(ctx context.Context) {
	if root.Doc.documentType != DocNormal {
		return
	}

	current := root.CurrentDoc
	root.mu.RLock()
	for n, doc := range root.DocList {
		if doc.latestNum != doc.BufEndNum() {
			current = n
		}
	}
	root.mu.RUnlock()

	if root.CurrentDoc != current {
		root.switchDocument(ctx, current)
	}
	if root.updateLatestNum() {
		root.TailSync(ctx)
	}
}

// followSection monitors and switches the document update
// in follow section mode.
func (root *Root) followSection(ctx context.Context) {
	if root.updateLatestNum() {
		root.tailSection(ctx)
	}
}

// Cancel follow mode and follow all mode.
func (root *Root) Cancel(context.Context) {
	root.setFollowAll(false)
	root.Doc.setFollowMode(false)
}

// toggleWriteOriginal toggles the write flag.
func (root *Root) toggleWriteOriginal(context.Context) {
	root.Config.IsWriteOriginal = !root.Config.IsWriteOriginal
	root.setMessagef("Set WriteOriginal %t", root.Config.IsWriteOriginal)
}

// WriteQuit sets the write flag and executes a quit event.
func (root *Root) WriteQuit(ctx context.Context) {
	if root.Doc.documentType == DocHelp || root.Doc.documentType == DocLog {
		log.Println("WriteQuit: not a normal document")
		root.Quit(ctx)
		return
	}

	root.Config.IsWriteOnExit = true

	// Do not set OnExit if writing from original file.
	if !root.Config.IsWriteOriginal && root.Config.BeforeWriteOriginal == 0 && root.Config.AfterWriteOriginal == 0 {
		root.OnExit = root.ScreenContent()
	}

	root.Quit(ctx)
}

// toggleFixedColumn toggles the fixed column.
func (root *Root) toggleFixedColumn(context.Context) {
	cursor := root.Doc.columnCursor - root.Doc.columnStart + 1
	if root.Doc.HeaderColumn == cursor {
		cursor = 0
	}
	root.Doc.HeaderColumn = cursor
	root.Doc.VerticalHeader = 0
	root.setMessagef("Set Header Column %d", cursor)
}

// ShrinkColumn shrinks the specified column.
func (root *Root) ShrinkColumn(_ context.Context, cursor int) error {
	return root.Doc.shrinkColumn(cursor, true)
}

// ExpandColumn expands the specified column.
func (root *Root) ExpandColumn(_ context.Context, cursor int) error {
	return root.Doc.shrinkColumn(cursor, false)
}

// toggleShrinkColumn shrinks or expands the current cursor column.
func (root *Root) toggleShrinkColumn(_ context.Context) {
	cursor := root.Doc.columnCursor
	shrink, err := root.Doc.isColumnShrink(cursor)
	if err != nil {
		root.setMessage(err.Error())
	}
	if err := root.Doc.shrinkColumn(cursor, !shrink); err != nil {
		root.setMessage(err.Error())
	}
}

// shrinkColumn shrinks or expands the specified column.
func (m *Document) shrinkColumn(cursor int, shrink bool) error {
	if err := m.isValidColumn(cursor); err != nil {
		return err
	}
	m.alignConv.columnAttrs[cursor].shrink = shrink
	m.ClearCache()
	return nil
}

// isColumnShrink returns whether the specified column is shrink.
func (m *Document) isColumnShrink(cursor int) (bool, error) {
	if err := m.isValidColumn(cursor); err != nil {
		return false, err
	}
	return m.alignConv.columnAttrs[cursor].shrink, nil
}

// toggleRightAlign toggles the right align of the current cursor column.
func (root *Root) toggleRightAlign(_ context.Context) {
	m := root.Doc
	align, err := m.toggleRightAlign(m.columnCursor)
	if err != nil {
		root.setMessage(err.Error())
		return
	}
	root.setMessagef("Set %s", align)
}

// toggleRightAlign toggles the right align of the specified column.
func (m *Document) toggleRightAlign(cursor int) (specifiedAlign, error) {
	if err := m.isValidColumn(cursor); err != nil {
		return Unspecified, err
	}
	align := m.alignConv.columnAttrs[cursor].specifiedAlign + 1
	if align > LeftAlign {
		align = RightAlign
	}
	m.alignConv.columnAttrs[cursor].specifiedAlign = align
	m.ClearCache()
	return align, nil
}

// isValidColumn checks if the specified column is valid.
func (m *Document) isValidColumn(cursor int) error {
	if m.Converter != convAlign {
		return ErrNotAlignMode
	}
	if cursor < 0 || cursor >= len(m.alignConv.columnAttrs) {
		return ErrNoColumnSelected
	}
	return nil
}

// setPauseFollow sets pauseFollow to true if sticky follow is not disabled.
func (root *Root) setPauseFollow() {
	// If sticky follow is disabled, do nothing.
	if root.Config.DisableStickyFollow {
		return
	}
	// If already paused, do nothing.
	if root.Doc.pauseFollow {
		return
	}
	if root.followAllEnabled() || root.Doc.followModeEnabled() || root.Doc.followSectionEnabled() {
		root.Doc.pauseFollow = true
		root.Doc.pauseLastNum = max(root.Doc.BufEndNum()-1, 0)
	}
}
