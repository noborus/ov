package oviewer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
	"runtime"
	"strings"
)

// ErrEmptyPipeCommand is returned when no command is given to the pipe action.
var ErrEmptyPipeCommand = errors.New("empty pipe command")

// normalizePipeCommand removes the leading pipe symbol and surrounding spaces.
func normalizePipeCommand(command string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(command), "|"))
}

// runPipeCommand runs command with input as its standard input and returns the
// standard output and standard error of the command.
func runPipeCommand(command string, input io.Reader) ([]byte, []byte, error) {
	command = normalizePipeCommand(command)
	if command == "" {
		return nil, nil, ErrEmptyPipeCommand
	}

	name := getShell()
	flag := "-c"
	if runtime.GOOS == "windows" {
		flag = "/c"
	}
	cmd := exec.Command(name, flag, command)
	cmd.Stdin = input
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

// pipe sends the current buffer to a shell command and displays the output in
// a new document.
func (root *Root) pipe(ctx context.Context, command string) {
	command = normalizePipeCommand(command)
	if command == "" {
		root.setMessage("pipe requires a command")
		return
	}

	var input bytes.Buffer
	if err := root.Doc.Export(&input, root.Doc.BufStartNum(), root.Doc.BufEndNum()); err != nil {
		root.setMessageLog(err.Error())
		return
	}

	stdout, stderr, err := runPipeCommand(command, &input)
	if err != nil {
		msg := strings.TrimSpace(string(stderr))
		if msg == "" {
			msg = err.Error()
		}
		root.setMessageLog(msg)
		return
	}

	if len(bytes.TrimSpace(stdout)) == 0 {
		if msg := strings.TrimSpace(string(stderr)); msg != "" {
			root.setMessage(msg)
		} else {
			root.setMessage("pipe command produced no output")
		}
		return
	}

	m, err := renderDoc(root.Doc, bytes.NewReader(stdout))
	if err != nil {
		root.setMessageLog(err.Error())
		return
	}
	m.Caption = "pipe:" + command
	root.insertDocument(ctx, root.CurrentDoc, m)
}
