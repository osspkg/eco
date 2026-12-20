/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package console

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

type testContextKey struct{}

func TestContextFromGlobalToCommand(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	var gotContextValue any
	var gotArgs []string
	var gotFlag string

	c := New("app", "desc")
	c.AddGlobal(NewCommand(func(s CommandSetter) {
		s.Setup("global", "")
		s.Flag(func(f FlagsSetter) {
			f.Bool("verbose", "")
		})
		s.ExecFunc(func(ctx context.Context, verbose bool) context.Context {
			if !verbose {
				t.Error("verbose flag not passed to global")
			}
			return context.WithValue(ctx, testContextKey{}, "from-global")
		})
	}))
	c.AddCommand(NewCommand(func(s CommandSetter) {
		s.Setup("run", "run command")
		s.Flag(func(f FlagsSetter) {
			f.String("name", "name")
		})
		s.ArgumentFunc(func(args []string) ([]string, error) {
			return args, nil
		})
		s.ExecFunc(func(ctx context.Context, args []string, name string) {
			gotContextValue = ctx.Value(testContextKey{})
			gotArgs = args
			gotFlag = name
		})
	}))

	os.Args = []string{"app", "--verbose", "run", "--name", "test", "arg1", "arg2"}
	c.ExecContext(context.Background())

	if gotContextValue != "from-global" {
		t.Fatalf("context value = %v", gotContextValue)
	}
	if strings.Join(gotArgs, ",") != "arg1,arg2" {
		t.Fatalf("args = %v", gotArgs)
	}
	if gotFlag != "test" {
		t.Fatalf("flag = %q", gotFlag)
	}
}

func TestContextCancellation(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	started := make(chan struct{})
	var gotErr error

	c := New("app", "desc")
	c.AddCommand(NewCommand(func(s CommandSetter) {
		s.Setup("wait", "wait for cancellation")
		s.ExecFunc(func(ctx context.Context) {
			close(started)
			<-ctx.Done()
			gotErr = ctx.Err()
		})
	}))

	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-started
		cancel()
	}()

	os.Args = []string{"app", "wait"}
	c.ExecContext(parent)

	if !errors.Is(gotErr, context.Canceled) {
		t.Fatalf("ctx.Err() = %v, want context.Canceled", gotErr)
	}
}

func TestValidateContextExecFunc(t *testing.T) {
	valid := NewCommand(func(s CommandSetter) {
		s.Setup("valid", "")
		s.Flag(func(f FlagsSetter) { f.Bool("debug", "") })
		s.ArgumentFunc(func(args []string) ([]string, error) { return args, nil })
		s.ExecFunc(func(ctx context.Context, args []string, debug bool) context.Context {
			return ctx
		})
	})
	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate() valid = %v", err)
	}

	wrongOrder := NewCommand(func(s CommandSetter) {
		s.Setup("wrong", "")
		s.Flag(func(f FlagsSetter) { f.Bool("debug", "") })
		s.ExecFunc(func(args []string, ctx context.Context, debug bool) {})
	})
	if err := wrongOrder.Validate(); err == nil {
		t.Fatal("Validate() should reject context after []string")
	}

	wrongReturn := NewCommand(func(s CommandSetter) {
		s.Setup("wrong", "")
		s.ExecFunc(func() error { return nil })
	})
	if err := wrongReturn.Validate(); err == nil {
		t.Fatal("Validate() should reject non-context return")
	}
}
