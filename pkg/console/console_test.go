/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package console

import (
	"io"
	"os"
	"strings"
	"testing"
)

func newTestCommand(name, desc string, setup func(CommandSetter)) CommandGetter {
	return NewCommand(func(s CommandSetter) {
		s.Setup(name, desc)
		s.ExecFunc(func() {})
		if setup != nil {
			setup(s)
		}
	})
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w

	defer func() {
		os.Stdout = old
	}()

	fn()

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestBuildArgs(t *testing.T) {
	sub := newTestCommand("sub", "sub command", nil)
	serve := newTestCommand("serve", "serve command", func(s CommandSetter) {
		s.AddCommand(sub)
	})

	c := New("app", "desc")
	c.AddCommand(serve)

	tests := []struct {
		name      string
		input     []string
		wantCmd   string
		wantCur   []string
		wantMount []string
	}{
		{
			name:    "single command",
			input:   []string{"serve"},
			wantCmd: "serve",
			wantCur: []string{"serve"},
		},
		{
			name:    "nested command",
			input:   []string{"serve", "sub"},
			wantCmd: "sub",
			wantCur: []string{"serve", "sub"},
		},
		{
			name:      "command with argument",
			input:     []string{"serve", "foo"},
			wantCmd:   "serve",
			wantCur:   []string{"serve"},
			wantMount: []string{"foo"},
		},
		{
			name:      "root fallback",
			input:     []string{"foo", "bar"},
			wantCmd:   "",
			wantCur:   nil,
			wantMount: []string{"foo", "bar"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := NewArgs().Parse(tt.input)
			cmd, cur, help := c.build(args)
			if help {
				t.Fatal("unexpected help")
			}
			if cmd.Name() != tt.wantCmd {
				t.Fatalf("command = %q, want %q", cmd.Name(), tt.wantCmd)
			}
			if strings.Join(cur, ",") != strings.Join(tt.wantCur, ",") {
				t.Fatalf("cur = %v, want %v", cur, tt.wantCur)
			}
			rest := args.Next()[len(cur):]
			if strings.Join(rest, ",") != strings.Join(tt.wantMount, ",") {
				t.Fatalf("command args = %v, want %v", rest, tt.wantMount)
			}
		})
	}
}

func TestBoolFlags(t *testing.T) {
	f := NewFlags()
	f.Bool("debug", "debug mode")

	var value bool
	call := func(args *Args) error {
		value = false
		return f.Call(args, func(v interface{}) { value = v.(bool) })
	}

	args := NewArgs().Parse([]string{"serve", "--debug"}, "debug")
	if err := call(args); err != nil {
		t.Fatalf("Call(--debug) error: %v", err)
	}
	if !value {
		t.Fatal("--debug = false, want true")
	}
	if got := strings.Join(args.Next(), ","); got != "serve" {
		t.Fatalf("Next() = %q, want %q", got, "serve")
	}

	args = NewArgs().Parse([]string{"--debug", "serve"}, "debug")
	if err := call(args); err != nil {
		t.Fatalf("Call(--debug serve) error: %v", err)
	}
	if !value {
		t.Fatal("--debug serve: debug = false, want true")
	}
	if got := strings.Join(args.Next(), ","); got != "serve" {
		t.Fatalf("Next() = %q, want %q", got, "serve")
	}

	args = NewArgs().Parse([]string{"--debug=false", "serve"}, "debug")
	if err := call(args); err != nil {
		t.Fatalf("Call(--debug=false) error: %v", err)
	}
	if value {
		t.Fatal("--debug=false: debug = true, want false")
	}

	args = NewArgs().Parse([]string{"serve", "--debug"})
	if err := call(args); err != nil {
		t.Fatalf("Call(bare --debug) error: %v", err)
	}
	if !value {
		t.Fatal("bare --debug = false, want true")
	}
	if got := strings.Join(args.Next(), ","); got != "serve" {
		t.Fatalf("Next() = %q, want %q", got, "serve")
	}
}

func TestGlobalAndCommandFlags(t *testing.T) {
	global := NewCommand(func(s CommandSetter) {
		s.Setup("global", "")
		s.Flag(func(f FlagsSetter) { f.Bool("debug", "debug") })
		s.ExecFunc(func(bool) {})
	})

	command := NewCommand(func(s CommandSetter) {
		s.Setup("serve", "")
		s.Flag(func(f FlagsSetter) { f.StringVar("name", "default", "name") })
		s.ExecFunc(func(string) {})
	})

	c := New("app", "desc")
	c.AddGlobal(global)
	c.AddCommand(command)

	allowed := c.allowedFlags(command)
	args := NewArgs().Parse([]string{"--debug", "--name", "test", "serve"}, "debug")

	var debug bool
	if err := callFlags(global.Flags(), args, allowed, func(v interface{}) { debug = v.(bool) }); err != nil {
		t.Fatalf("global flags call error: %v", err)
	}
	if !debug {
		t.Fatal("global --debug = false, want true")
	}

	var name string
	if err := callFlags(command.Flags(), args, allowed, func(v interface{}) { name = v.(string) }); err != nil {
		t.Fatalf("command flags call error: %v", err)
	}
	if name != "test" {
		t.Fatalf("--name = %q, want %q", name, "test")
	}

	unknown := NewArgs().Parse([]string{"--unknown", "x"})
	if err := callFlags(command.Flags(), unknown, allowed, func(interface{}) {}); err == nil {
		t.Fatal("unknown flag should return an error")
	}
}

func TestParseEdgeCases(t *testing.T) {
	args := NewArgs().Parse([]string{"--", "--flag", "-", "-1"})
	if len(args.List()) != 0 {
		t.Fatalf("flags after -- parsed: %v", args.List())
	}
	if got := strings.Join(args.Next(), ","); got != "--flag,-,-1" {
		t.Fatalf("Next() = %q", got)
	}

	args = NewArgs().Parse([]string{"-", "-1", "cmd"})
	if len(args.List()) != 0 {
		t.Fatalf("dash/negative parsed as flags: %v", args.List())
	}
	if got := strings.Join(args.Next(), ","); got != "-,-1,cmd" {
		t.Fatalf("Next() = %q", got)
	}

	args = NewArgs().Parse([]string{"--name=value", "cmd"})
	val := args.Get("name")
	if val == nil || *val != "value" {
		t.Fatalf("Get(name) = %v", val)
	}

	args = NewArgs().Parse([]string{"--name", "value", "cmd"})
	val = args.Get("name")
	if val == nil || *val != "value" {
		t.Fatalf("Get(name) = %v", val)
	}
	if got := strings.Join(args.Next(), ","); got != "cmd" {
		t.Fatalf("Next() = %q", got)
	}
}

func TestCommandListCopy(t *testing.T) {
	first := newTestCommand("first", "", nil)
	second := newTestCommand("second", "", nil)
	parent := newTestCommand("parent", "", func(s CommandSetter) {
		s.AddCommand(first, second)
	})

	list := parent.List()
	list[0] = newTestCommand("hacked", "", nil)

	if parent.List()[0].Name() != "first" {
		t.Fatalf("List() mutation changed command tree: %s", parent.List()[0].Name())
	}
}

func TestValidateNonFunctionExec(t *testing.T) {
	cmd := NewCommand(func(s CommandSetter) {
		s.Setup("bad", "bad")
		s.ExecFunc(42)
	})
	if err := cmd.Validate(); err == nil {
		t.Fatal("Validate() with non-function ExecFunc should return an error")
	}
}

func TestWriteWithColorPercent(t *testing.T) {
	out := captureStdout(t, func() {
		Rawf("100% done")
	})
	if !strings.Contains(out, "100% done") || strings.Contains(out, "MISSING") {
		t.Fatalf("Rawf output = %q", out)
	}

	out = captureStdout(t, func() {
		Infof("n=%d", 5)
	})
	if !strings.Contains(out, "n=5") {
		t.Fatalf("Infof output = %q", out)
	}
}

func TestCompleteNestedCommand(t *testing.T) {
	sub := newTestCommand("sub", "sub description", nil)
	serve := NewCommand(func(s CommandSetter) {
		s.Setup("serve", "serve description")
		s.Flag(func(f FlagsSetter) { f.Bool("verbose", "verbose") })
		s.ExecFunc(func(bool) {})
		s.AddCommand(sub)
	})

	c := New("app", "desc")
	c.AddCommand(serve)

	out := captureStdout(t, func() {
		c.complete([]string{"serve", "su"})
	})
	if out != "sub\tsub description\n" {
		t.Fatalf("complete nested = %q", out)
	}

	out = captureStdout(t, func() {
		c.complete([]string{"serve", "--v"})
	})
	if !strings.Contains(out, "--verbose\tflag\n") {
		t.Fatalf("complete flags = %q", out)
	}
}

func TestRenderHelpCommands(t *testing.T) {
	serve := NewCommand(func(s CommandSetter) {
		s.Setup("serve", "start server")
		s.Flag(func(f FlagsSetter) {
			f.StringVar("addr", ":8080", "listen address")
			f.Bool("debug", "debug mode")
		})
		s.ExecFunc(func(string, bool) {})
	})
	status := newTestCommand("status", "show status", nil)
	initCmd := newTestCommand("init", "", nil)

	root := New("app", "test app")
	root.AddCommand(serve, status, initCmd)

	outRoot := renderHelp("app", "test app", root.root, nil, nil)
	if !strings.Contains(outRoot, "COMMANDS\n") {
		t.Fatalf("missing COMMANDS section:\n%s", outRoot)
	}
	want := "    init\n    serve   start server\n    status  show status\n"
	if !strings.Contains(outRoot, want) {
		t.Fatalf("commands block not formatted:\n%s\nwant contained:\n%s", outRoot, want)
	}

	outServe := renderHelp("app", "test app", serve, nil, []string{"serve"})
	if !strings.Contains(outServe, "FLAGS\n    --addr   listen address (default: :8080)\n    --debug  debug mode (default: false)\n") {
		t.Fatalf("flags block not formatted:\n%s", outServe)
	}
}
