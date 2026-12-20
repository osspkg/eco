/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package console

import (
	"strings"
	"testing"
)

func newCompletionConsole() *Console {
	c := New("app", "test app")
	c.AddGlobal(NewCommand(func(s CommandSetter) {
		s.Setup("global", "global options")
		s.Flag(func(f FlagsSetter) {
			f.Bool("verbose", "verbose output")
		})
		s.ExecFunc(func(bool) {})
	}))
	serve := NewCommand(func(s CommandSetter) {
		s.Setup("serve", "start server")
		s.Flag(func(f FlagsSetter) {
			f.StringVar("addr", ":8080", "listen address")
			f.Bool("tls", "enable TLS")
		})
		s.ExecFunc(func(string, bool) {})
		s.AddCommand(NewCommand(func(s CommandSetter) {
			s.Setup("status", "show status")
			s.ExecFunc(func() {})
		}))
	})
	status := newTestCommand("status", "show status", nil)
	c.AddCommand(status, serve)
	return c
}

func values(candidates []Candidate) []string {
	result := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		result = append(result, candidate.Value)
	}
	return result
}

func TestCompleteCommands(t *testing.T) {
	c := newCompletionConsole()

	got := values(c.Complete([]string{""}))
	if strings.Join(got, ",") != "serve,status" {
		t.Fatalf("root commands = %v", got)
	}

	got = values(c.Complete([]string{"serve", "st"}))
	if strings.Join(got, ",") != "status" {
		t.Fatalf("nested command = %v", got)
	}

	got = values(c.Complete([]string{"serve", ""}))
	if strings.Join(got, ",") != "status" {
		t.Fatalf("nested commands = %v", got)
	}
}

func TestCompleteFlags(t *testing.T) {
	c := newCompletionConsole()

	got := values(c.Complete([]string{"serve", "--"}))
	if !contains(got, "--addr") || !contains(got, "--tls") || !contains(got, "--verbose") {
		t.Fatalf("flags = %v", got)
	}

	if got := c.Complete([]string{"serve", "--addr", ""}); got != nil {
		t.Fatalf("pending value should not complete, got %v", values(got))
	}
	if got := c.Complete([]string{"serve", "--addr", "--t"}); got != nil {
		t.Fatalf("pending value starting with dash should not complete, got %v", values(got))
	}
	if got := values(c.Complete([]string{"serve", "--addr=:9000", "--t"})); !contains(got, "--tls") {
		t.Fatalf("flag after value = %v", got)
	}
	if got := values(c.Complete([]string{"serve", "--tls", "st"})); !contains(got, "status") {
		t.Fatalf("command after bool flag = %v", got)
	}
}

func contains(items []string, value string) bool {
	for _, item := range items {
		if item == value {
			return true
		}
	}
	return false
}

func TestCompletionScript(t *testing.T) {
	c := newCompletionConsole()

	script, err := c.CompletionScript("bash")
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"_app_completions()", "command \"app\" __complete", "complete -o default -F _app_completions \"app\""} {
		if !strings.Contains(script, part) {
			t.Fatalf("script missing %q:\n%s", part, script)
		}
	}

	if _, err := c.CompletionScript("zsh"); err == nil {
		t.Fatal("CompletionScript should reject unsupported shell")
	}
}
