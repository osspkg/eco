/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package console

import (
	"context"
	"os"
	"os/signal"
	"reflect"
	"syscall"
)

const helpArg = "help"

var contextType = reflect.TypeOf((*context.Context)(nil)).Elem()

type Console struct {
	name        string
	description string
	global      []CommandGetter
	root        CommandGetter
}

func New(name, description string) *Console {
	return &Console{
		name:        name,
		description: description,
		global:      make([]CommandGetter, 0, 2),
		root:        NewCommand(func(_ CommandSetter) {}).AsRoot(),
	}
}

func (c *Console) recover() {
	if d := recover(); d != nil {
		Fatalf("%+v", d)
	}
}

func (c *Console) AddGlobal(getter ...CommandGetter) {
	defer c.recover()

	c.global = append(c.global, getter...)
}

func (c *Console) AddCommand(getter ...CommandGetter) {
	defer c.recover()

	c.root.AddCommand(getter...)
}

func (c *Console) RootCommand(getter CommandGetter) {
	defer c.recover()

	next := c.root.List()
	c.root = getter.AsRoot()
	if err := c.root.Validate(); err != nil {
		Fatalf(err.Error())
	}
	c.root.AddCommand(next...)
}

// Exec executes the application with os.Args. The execution context is
// cancelled on os.Interrupt or syscall.SIGTERM, allowing commands that accept
// context.Context to finish gracefully.
func (c *Console) Exec() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	c.exec(ctx)
}

// ExecContext executes the application with os.Args using the provided parent
// context. Cancellation of ctx is propagated to global and command ExecFuncs
// that accept context.Context.
func (c *Console) ExecContext(ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	c.exec(ctx)
}

func (c *Console) exec(ctx context.Context) {
	defer c.recover()
	if len(os.Args) > 1 && os.Args[1] == "__complete" {
		c.complete(os.Args[2:])
		return
	}

	args := NewArgs().Parse(os.Args[1:], c.boolFlags()...)
	cmd, cur, help := c.build(args)

	if help {
		helpView(os.Args[0], c.description, cmd, c.global, cur)
		return
	}

	allowed := c.allowedFlags(cmd)
	rest := args.Next()[len(cur):]

	for _, gc := range c.global {
		ctx = c.run(gc, rest, args, allowed, ctx)
	}

	c.run(cmd, rest, args, allowed, ctx)
}

func (c *Console) boolFlags() []string {
	kinds := c.flagKinds()
	names := make([]string, 0, len(kinds))
	for name, isBool := range kinds {
		if isBool {
			names = append(names, name)
		}
	}
	return names
}

func (c *Console) allowedFlags(command CommandGetter) map[string]struct{} {
	allowed := make(map[string]struct{})
	for _, gc := range c.global {
		for _, name := range gc.Flags().Names() {
			allowed[name] = struct{}{}
		}
	}
	if command != nil {
		for _, name := range command.Flags().Names() {
			allowed[name] = struct{}{}
		}
	}
	return allowed
}

func (c *Console) build(args *Args) (CommandGetter, []string, bool) {
	words := args.Next()
	command := c.root
	matched := 0

	for matched < len(words) {
		next := command.Next(words[matched])
		if next == nil {
			break
		}
		command = next
		matched++
	}

	return command, words[:matched], args.Has(helpArg)
}

func (c *Console) run(command CommandGetter, a []string, args *Args, allowed map[string]struct{}, ctx context.Context) context.Context {
	rv := make([]reflect.Value, 0)

	if command == nil || command.Call() == nil {
		Fatalf("command not found (use --help for information)")
	}

	if ctx == nil {
		ctx = context.Background()
	}

	callRef := reflect.ValueOf(command.Call())
	callType := callRef.Type()

	if callType.NumIn() > 0 && callType.In(0) == contextType {
		rv = append(rv, reflect.ValueOf(ctx))
	}

	argIdx := len(rv)
	if callType.NumIn() > argIdx && callType.In(argIdx) == reflect.TypeOf([]string{}) {
		val, err := command.ArgCall(a)
		if err != nil {
			Fatalf("command [%s] validate arguments: %s", command.Name(), err.Error())
		}
		rv = append(rv, reflect.ValueOf(val))
	}

	err := callFlags(command.Flags(), args, allowed, func(i interface{}) {
		rv = append(rv, reflect.ValueOf(i))
	})
	if err != nil {
		Fatalf("command [%s] validate flags: %s", command.Name(), err.Error())
	}

	if callType.NumIn() != len(rv) {
		Fatalf("command [%s] Flags: fewer arguments declared than expected in ExecFunc", command.Name())
	}

	out := callRef.Call(rv)
	if len(out) == 1 && !out[0].IsNil() {
		ctx = out[0].Interface().(context.Context)
	}

	return ctx
}

func callFlags(getter FlagsGetter, args *Args, allowed map[string]struct{}, cb func(interface{})) error {
	if flags, ok := getter.(*Flags); ok {
		return flags.callWith(args, allowed, cb)
	}
	return getter.Call(args, cb)
}
