/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package console

import (
	"fmt"
	"reflect"
)

type Command struct {
	root    bool
	name    string
	desc    string
	flags   *Flags
	args    *Argument
	execute interface{}

	next []CommandGetter
}

type CommandGetter interface {
	Next(string) CommandGetter
	List() []CommandGetter
	Validate() error
	Is(string) bool
	Name() string
	Description() string
	ArgCall(d []string) ([]string, error)
	Flags() FlagsGetter
	Call() interface{}
	AddCommand(...CommandGetter)
	AsRoot() CommandGetter
	IsRoot() bool
}

type CommandSetter interface {
	Setup(string, string)
	Flag(cb func(FlagsSetter))
	ArgumentFunc(call ValidFunc)
	ExecFunc(interface{})
	AddCommand(...CommandGetter)
}

func NewCommand(cb func(CommandSetter)) CommandGetter {
	cmd := &Command{
		next:  make([]CommandGetter, 0, 2),
		flags: NewFlags(),
		args:  NewArgument(),
	}
	cb(cmd)
	return cmd
}

func (c *Command) Setup(name, description string) {
	c.name, c.desc = name, description
}

func (c *Command) AsRoot() CommandGetter {
	c.root = true
	c.name = ""
	return c
}

func (c *Command) IsRoot() bool {
	return c.root
}

func (c *Command) Name() string {
	return c.name
}

func (c *Command) Description() string {
	return c.desc
}

func (c *Command) Flag(cb func(FlagsSetter)) {
	cb(c.flags)
}

func (c *Command) Flags() FlagsGetter {
	return c.flags
}

func (c *Command) ArgumentFunc(call ValidFunc) {
	c.args.ValidFunc = call
}

func (c *Command) ArgCall(d []string) ([]string, error) {
	if c.args.ValidFunc == nil {
		return d, nil
	}
	return c.args.ValidFunc(d)
}

func (c *Command) ExecFunc(i interface{}) {
	c.execute = i
}

func (c *Command) Next(cmd string) CommandGetter {
	for _, getter := range c.next {
		if getter.Is(cmd) {
			return getter
		}
	}
	return nil
}

func (c *Command) List() []CommandGetter {
	return append([]CommandGetter(nil), c.next...)
}

func (c *Command) Validate() error {
	if len(c.name) == 0 && !c.IsRoot() {
		return fmt.Errorf("command name is empty. use Setup(name, description)")
	}
	if c.execute == nil {
		return nil
	}
	vRef := reflect.ValueOf(c.execute)
	if vRef.Kind() != reflect.Func {
		return fmt.Errorf("command [%s] ExecFunc must be a function", c.name)
	}
	count := c.flags.Count()
	fnType := vRef.Type()
	numIn := fnType.NumIn()

	idx := 0
	if numIn > idx && fnType.In(idx) == contextType {
		idx++
	}
	if numIn > idx && fnType.In(idx) == reflect.TypeOf([]string{}) {
		idx++
	}
	if numIn != idx+count {
		return fmt.Errorf("command [%s] Flags: fewer arguments declared than expected in ExecFunc", c.name)
	}
	if fnType.IsVariadic() {
		return fmt.Errorf("command [%s] ExecFunc must not be variadic", c.name)
	}
	if numOut := fnType.NumOut(); numOut > 1 || (numOut == 1 && fnType.Out(0) != contextType) {
		return fmt.Errorf("command [%s] ExecFunc must return nothing or context.Context", c.name)
	}
	return nil
}

func (c *Command) Call() interface{} {
	return c.execute
}

func (c *Command) Is(s string) bool {
	return c.name == s
}

func (c *Command) AddCommand(getter ...CommandGetter) {
	for _, v := range getter {
		if v == nil {
			panic("nil command")
		}
		if c.Next(v.Name()) != nil {
			panic(fmt.Sprintf("duplicate command: %s", v.Name()))
		}
		if err := v.Validate(); err != nil {
			Fatalf(err.Error())
		}
		c.next = append(c.next, v)
	}
}
