package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/noborus/ov/oviewer"
	"golang.org/x/term"
)

func Test_initConfig(t *testing.T) {
	tests := []struct {
		name    string
		xdg     string
		cfgFile string
		wantErr bool
	}{
		{
			name:    "test-ov.yaml",
			xdg:     "",
			cfgFile: "ov.yaml",
			wantErr: false,
		},
		{
			name:    "test-ov-less.yaml",
			xdg:     "",
			cfgFile: "ov-less.yaml",
			wantErr: false,
		},
		{
			name:    "no-file.yaml",
			xdg:     "",
			cfgFile: "no-file.yaml",
			wantErr: true,
		},
		{
			name:    "not found",
			xdg:     "dummy",
			cfgFile: "",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.xdg != "" {
				t.Setenv("XDG_CONFIG_HOME", tt.xdg)
			}

			cfgFile = tt.cfgFile
			// Backup original stderr
			origStderr := os.Stderr

			// Create a buffer to capture stderr output
			r, w, _ := os.Pipe()
			os.Stderr = w

			initConfig()
			w.Close()
			// Restore original stderr
			os.Stderr = origStderr

			// Read captured stderr output
			var buf bytes.Buffer
			if _, err := io.Copy(&buf, r); err != nil {
				t.Fatal(err)
			}

			capturedStderr := buf.String()

			// Now you can assert capturedStderr
			// For example, check if it contains a specific error message
			got := len(capturedStderr) > 0
			if got != tt.wantErr {
				t.Errorf("initConfig() error = %v, wantErr %v", capturedStderr, tt.wantErr)
			}
		})
	}
}

func TestRunOviewer_QuitIfOneScreenWithFilter(t *testing.T) {
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		t.Skip("requires TTY")
	}

	tmp, err := os.CreateTemp(t.TempDir(), "ov-filter-*.txt")
	if err != nil {
		t.Fatalf("CreateTemp() error = %v", err)
	}
	defer tmp.Close()

	if _, err := tmp.WriteString("ok\nng\n"); err != nil {
		t.Fatalf("WriteString() error = %v", err)
	}

	origConfig := config
	origFilter := filter
	origNonMatchFilter := nonMatchFilter
	origPattern := pattern
	t.Cleanup(func() {
		config = origConfig
		filter = origFilter
		nonMatchFilter = origNonMatchFilter
		pattern = origPattern
	})

	config = oviewer.NewConfig()
	config.QuitSmall = true
	filter = "ok"
	nonMatchFilter = ""
	pattern = ""

	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Pipe() error = %v", err)
	}
	os.Stdout = w
	t.Cleanup(func() {
		os.Stdout = origStdout
	})

	runErr := RunOviewer([]string{tmp.Name()})
	if err := w.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if runErr != nil {
		t.Fatalf("RunOviewer() error = %v", runErr)
	}

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("Copy() error = %v", err)
	}

	got := buf.String()
	if !strings.Contains(got, "ok") {
		t.Errorf("output = %q, want to contain %q", got, "ok")
	}
	if strings.Contains(got, "ng") {
		t.Errorf("output = %q, want not to contain %q", got, "ng")
	}
}

func TestRootCmd_FlagFAndFilter(t *testing.T) {
	origConfig := config
	origFilter := filter
	origGoLine := goLine
	origCfgFile := cfgFile
	origGenerateConfig := generateConfig
	t.Cleanup(func() {
		config = origConfig
		filter = origFilter
		goLine = origGoLine
		cfgFile = origCfgFile
		generateConfig = origGenerateConfig
	})

	config = oviewer.NewConfig()
	filter = ""
	goLine = ""
	cfgFile = ""

	rootCmd.SetArgs([]string{"-F", "--filter", "ok", "--go-line", "42.5", "--version"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("rootCmd.Execute() error = %v", err)
	}

	if !config.QuitSmall {
		t.Errorf("config.QuitSmall = %v, want true", config.QuitSmall)
	}
	if filter != "ok" {
		t.Errorf("filter = %q, want %q", filter, "ok")
	}
	if goLine != "42.5" {
		t.Errorf("goLine = %q, want %q", goLine, "42.5")
	}
}

func TestRootCmd_GoLineAcceptsPosition(t *testing.T) {
	origGoLine := goLine
	origVer := ver
	t.Cleanup(func() {
		goLine = origGoLine
		ver = origVer
	})

	goLine = ""
	ver = false

	for _, input := range []string{"bottom", "10", "10.5", ".5", "50%", "-1"} {
		rootCmd.SetArgs([]string{"--go-line", input, "--version"})
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("rootCmd.Execute() with --go-line %q: %v", input, err)
		}
		if goLine != input {
			t.Errorf("goLine = %q, want %q", goLine, input)
		}
	}
}

func TestRenderConfigTemplate(t *testing.T) {
	content, err := renderConfigTemplate("default")
	if err != nil {
		t.Fatalf("renderConfigTemplate() error = %v", err)
	}

	if strings.Contains(content, keybindTag) {
		t.Fatalf("rendered content contains unresolved tag %q", keybindTag)
	}
	if !strings.Contains(content, "KeyBind:\n") {
		t.Fatalf("rendered content does not contain KeyBind section")
	}
}

func TestRenderConfigTemplate_Mode(t *testing.T) {
	defaultContent, err := renderConfigTemplate("default")
	if err != nil {
		t.Fatalf("renderConfigTemplate(default) error = %v", err)
	}

	lessContent, err := renderConfigTemplate("less")
	if err != nil {
		t.Fatalf("renderConfigTemplate(less) error = %v", err)
	}

	if defaultContent == lessContent {
		t.Fatalf("rendered content for default and less should be different")
	}
}

func TestRootCmd_GenerateConfigStdout(t *testing.T) {
	origGenerateConfig := generateConfig
	origVer := ver
	origStdout := os.Stdout
	origCfgFile := cfgFile
	t.Cleanup(func() {
		generateConfig = origGenerateConfig
		ver = origVer
		os.Stdout = origStdout
		cfgFile = origCfgFile
	})

	cfgFile = ""
	ver = false

	// Create a temporary file to capture stdout
	tmpFile, err := os.CreateTemp("", "test-stdout-*.txt")
	if err != nil {
		t.Fatalf("CreateTemp() error = %v", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	os.Stdout = tmpFile

	rootCmd.SetArgs([]string{"--generate-config=default"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("rootCmd.Execute() error = %v", err)
	}

	// Seek back to the beginning to read the content
	if _, err := tmpFile.Seek(0, 0); err != nil {
		t.Fatalf("Seek() error = %v", err)
	}

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, tmpFile); err != nil {
		t.Fatalf("Copy() error = %v", err)
	}

	got := buf.String()
	if strings.Contains(got, keybindTag) {
		t.Fatalf("generated output contains unresolved tag %q", keybindTag)
	}
	if !strings.Contains(got, "KeyBind:\n") {
		t.Fatalf("generated output does not contain KeyBind section")
	}
}
