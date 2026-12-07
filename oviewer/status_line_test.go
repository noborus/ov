package oviewer

import (
	"context"
	"testing"
)

func TestRoot_statusMode(t *testing.T) {
	type fields struct {
		FollowSection bool
		FollowAll     bool
		FollowMode    bool
		FollowName    bool
		WatchMode     bool
		pauseFollow   bool
	}
	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		{
			name: "test watch",
			fields: fields{
				WatchMode: true,
			},
			want: "(Watch)",
		},
		{
			name: "test follow section",
			fields: fields{
				FollowSection: true,
			},
			want: "(Follow Section)",
		},
		{
			name: "test follow all",
			fields: fields{
				FollowAll: true,
			},
			want: "(Follow All)",
		},
		{
			name: "test follow name",
			fields: fields{
				FollowMode: true,
				FollowName: true,
			},
			want: "(Follow Name)",
		},
		{
			name: "test follow mode",
			fields: fields{
				FollowMode: true,
			},
			want: "(Follow Mode)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := rootHelper(t)
			root.Doc.WatchMode = tt.fields.WatchMode
			root.Doc.setFollowSection(tt.fields.FollowSection)
			root.setFollowAll(tt.fields.FollowAll)
			root.Doc.FollowName = tt.fields.FollowName
			root.Doc.setFollowMode(tt.fields.FollowMode)
			root.Doc.pauseFollow = tt.fields.pauseFollow
			if got := root.statusMode(); got != tt.want {
				t.Errorf("Root.statusDisplay() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRoot_drawStatusInputMode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		mode InputMode
		want string
	}{
		{
			name: "normal mode",
			mode: Normal,
			want: "",
		},
		{
			name: "search mode",
			mode: Search,
			want: "/",
		},
		{
			name: "backsearch mode",
			mode: Backsearch,
			want: "?",
		},
		{
			name: "filter mode",
			mode: Filter,
			want: "&",
		},
		{
			name: "delimiter mode",
			mode: Delimiter,
			want: "Delimiter:",
		},
		{
			name: "header mode",
			mode: Header,
			want: "Header length:",
		},
		{
			name: "goline mode",
			mode: Goline,
			want: "Goto line:",
		},
		{
			name: "tabwidth mode",
			mode: TabWidth,
			want: "TAB width:",
		},
		{
			name: "breakindent mode",
			mode: BreakIndentInput,
			want: "Break indent:",
		},
		{
			name: "signmode mode",
			mode: SignModeInput,
			want: "Sign mode (bitmask):",
		},
		{
			name: "skiplines mode",
			mode: SkipLines,
			want: "Skip lines:",
		},
		{
			name: "watch mode",
			mode: Watch,
			want: "Watch interval:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := rootHelper(t)
			ctx := context.Background()

			switch tt.mode {
			case Normal:
				root.input.Event = normal()
			case Search:
				root.inputForwardSearch(ctx)
			case Backsearch:
				root.inputBackSearch(ctx)
			case Filter:
				root.inputSearchFilter(ctx)
			case Delimiter:
				root.inputDelimiter(ctx)
			case Header:
				root.inputHeader(ctx)
			case Goline:
				root.inputGoLine(ctx)
			case TabWidth:
				root.inputTabWidth(ctx)
			case BreakIndentInput:
				root.inputBreakIndent(ctx)
			case SignModeInput:
				root.inputSignMode(ctx)
			case SkipLines:
				root.inputSkipLines(ctx)
			case Watch:
				root.inputWatchInterval(ctx)
			}

			prompt := root.inputPrompt()
			if prompt != tt.want {
				t.Errorf("inputPrompt() = %q, want %q", prompt, tt.want)
			}

			// Verify drawStatus doesn't panic when in input mode
			// and statusLineHeight is set
			root.scr.statusLineHeight = 1
			root.drawStatus()
		})
	}
}

func TestRoot_drawStatusInputModeWithValue(t *testing.T) {
	t.Parallel()
	root := rootHelper(t)
	ctx := context.Background()

	// Set search mode and enter some input
	root.inputForwardSearch(ctx)
	root.input.value = "test"
	root.input.cursorX = 4

	// Verify that the input prompt contains the search prefix
	prompt := root.inputPrompt()
	if prompt != "/" {
		t.Errorf("inputPrompt() = %q, want %q", prompt, "/")
	}

	// Verify drawStatus doesn't panic when processing input
	root.scr.statusLineHeight = 1
	root.drawStatus()
}

func TestRoot_inputLeftStatus(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		value    string
		cursorX  int
		mode     InputMode
		hasPrompt bool
	}{
		{
			name:     "empty search input",
			value:    "",
			cursorX:  0,
			mode:     Search,
			hasPrompt: true,
		},
		{
			name:     "search with text",
			value:    "pattern",
			cursorX:  7,
			mode:     Search,
			hasPrompt: true,
		},
		{
			name:     "search with cursor in middle",
			value:    "pattern",
			cursorX:  3,
			mode:     Search,
			hasPrompt: true,
		},
		{
			name:     "delimiter input",
			value:    ",",
			cursorX:  1,
			mode:     Delimiter,
			hasPrompt: true,
		},
		{
			name:     "normal mode with no value",
			value:    "",
			cursorX:  0,
			mode:     Normal,
			hasPrompt: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := rootHelper(t)
			ctx := context.Background()

			switch tt.mode {
			case Normal:
				root.input.Event = normal()
			case Search:
				root.inputForwardSearch(ctx)
			case Delimiter:
				root.inputDelimiter(ctx)
			}

			root.input.value = tt.value
			root.input.cursorX = tt.cursorX

			// Get the prompt and verify it matches expectations
			prompt := root.inputPrompt()
			if tt.hasPrompt && prompt == "" && tt.mode != Normal {
				t.Errorf("inputPrompt() should not be empty for mode %v", tt.mode)
			}

			// Call inputLeftStatus and verify cursor position is returned
			root.scr.statusLineHeight = 1
			cursorPos := root.inputLeftStatus()

			// Cursor position should be prompt width + cursor X position
			if cursorPos < 0 {
				t.Errorf("inputLeftStatus() returned negative cursor position: %d", cursorPos)
			}
		})
	}
}


