package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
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
	origCfgFile := cfgFile
	origGenerateConfig := generateConfig
	t.Cleanup(func() {
		config = origConfig
		filter = origFilter
		cfgFile = origCfgFile
		generateConfig = origGenerateConfig
	})

	config = oviewer.NewConfig()
	filter = ""
	cfgFile = ""

	rootCmd.SetArgs([]string{"-F", "--filter", "ok", "--version"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("rootCmd.Execute() error = %v", err)
	}

	if !config.QuitSmall {
		t.Errorf("config.QuitSmall = %v, want true", config.QuitSmall)
	}
	if filter != "ok" {
		t.Errorf("filter = %q, want %q", filter, "ok")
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

func TestRootCmd_RedirectedOutput(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, content string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}
		return path
	}
	one := write("one.txt", "one\n")
	two := write("two.txt", "two\n")
	stdin := write("stdin.txt", "stdin\n")
	missing := filepath.Join(dir, "missing.txt")
	output := filepath.Join(dir, "output.txt")

	origStdin := os.Stdin
	origStdout := os.Stdout
	origStdoutPipe := oviewer.STDOUTPIPE
	origStderrPipe := oviewer.STDERRPIPE
	origCfgFile := cfgFile
	origVer := ver
	origGenerateConfig := generateConfig
	origExecCommand := execCommand
	t.Cleanup(func() {
		os.Stdin = origStdin
		os.Stdout = origStdout
		oviewer.STDOUTPIPE = origStdoutPipe
		oviewer.STDERRPIPE = origStderrPipe
		cfgFile = origCfgFile
		ver = origVer
		generateConfig = origGenerateConfig
		execCommand = origExecCommand
	})

	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{name: "one file", args: []string{one}, want: "one\n"},
		{name: "stdin without arguments", args: []string{}, want: "stdin\n"},
		{name: "two files", args: []string{one, two}, want: "one\ntwo\n"},
		{name: "stdin and a file", args: []string{"-", one}, want: "stdin\none\n"},
		{name: "stdin twice", args: []string{"-", "-"}, want: "stdin\n"},
		{name: "missing file between two files", args: []string{one, missing, two}, want: "one\ntwo\n", wantErr: true},
		{name: "empty name between two files", args: []string{one, "", two}, want: "one\ntwo\n"},
		{name: "empty output file and a file", args: []string{output, one}, want: "one\n"},
		{name: "output file between two files", args: []string{one, output, two}, want: "one\ntwo\n", wantErr: true},
		{name: "exec arguments are not files", args: []string{"--exec", "--", missing, one}, want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in, err := os.Open(stdin)
			if err != nil {
				t.Fatalf("Open() error = %v", err)
			}
			defer in.Close()
			out, err := os.Create(output)
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			defer out.Close()

			os.Stdin = in
			os.Stdout = out
			cfgFile = ""
			ver = false
			generateConfig = ""
			execCommand = false

			rootCmd.SetArgs(tt.args)
			if err := rootCmd.Execute(); (err != nil) != tt.wantErr {
				t.Errorf("rootCmd.Execute() error = %v, wantErr %v", err, tt.wantErr)
			}

			got, err := os.ReadFile(output)
			if err != nil {
				t.Fatalf("ReadFile() error = %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("redirected output = %q, want %q", got, tt.want)
			}
		})
	}
}
