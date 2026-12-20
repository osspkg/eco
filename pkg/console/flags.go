/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package console

import (
	"fmt"
	"strconv"
	"strings"
)

type (
	// Flags model
	Flags struct {
		d []FlagItem
	}
	// FlagItem element of flag model
	FlagItem struct {
		req   bool
		name  string
		value interface{}
		usage string
		call  func(getter ArgGetter) (interface{}, error)
	}
)

// FlagsGetter getter interface
type FlagsGetter interface {
	Info(cb func(bool, string, interface{}, string))
	Names() []string
	Call(g ArgGetter, cb func(interface{})) error
}

func (f *Flags) Names() []string {
	result := make([]string, 0, len(f.d))
	for _, item := range f.d {
		result = append(result, item.name)
	}
	return result
}

// FlagsSetter setter interface
type FlagsSetter interface {
	StringVar(name string, value string, usage string)
	String(name string, usage string)
	IntVar(name string, value int64, usage string)
	Int(name string, usage string)
	FloatVar(name string, value float64, usage string)
	Float(name string, usage string)
	Bool(name string, usage string)
}

// NewFlags init new flag
func NewFlags() *Flags {
	return &Flags{
		d: make([]FlagItem, 0),
	}
}

// Count of flags
func (f *Flags) Count() int {
	return len(f.d)
}

// Info about command
func (f *Flags) Info(cb func(req bool, name string, v interface{}, usage string)) {
	for _, item := range f.d {
		cb(item.req, item.name, item.value, item.usage)
	}
}

func (f *Flags) Call(g ArgGetter, cb func(interface{})) error {
	known := make(map[string]struct{}, len(f.d))
	for _, item := range f.d {
		known[item.name] = struct{}{}
	}
	return f.callWith(g, known, cb)
}

func (f *Flags) callWith(g ArgGetter, allowed map[string]struct{}, cb func(interface{})) error {
	if args, ok := g.(*Args); ok && allowed != nil {
		for _, arg := range args.List() {
			if _, exists := allowed[arg.Key]; !exists {
				return fmt.Errorf("unknown flag --%s", arg.Key)
			}
		}
	}
	for _, item := range f.d {
		v, err := item.call(g)
		if err != nil {
			return err
		}
		cb(v)
	}
	return nil
}

// StringVar flag decoder with default value
func (f *Flags) StringVar(name string, value string, usage string) {
	if f.has(name) {
		panic(fmt.Sprintf("duplicate flag: %s", name))
	}
	f.d = append(f.d, FlagItem{
		req:   false,
		name:  name,
		value: value,
		usage: usage,
		call: func(getter ArgGetter) (interface{}, error) {
			if val := getter.Get(name); val != nil {
				return *val, nil
			}
			return value, nil
		},
	})
}

// String flag decoder
func (f *Flags) String(name string, usage string) {
	if f.has(name) {
		panic(fmt.Sprintf("duplicate flag: %s", name))
	}
	f.d = append(f.d, FlagItem{
		req:   true,
		name:  name,
		usage: usage,
		call: func(getter ArgGetter) (interface{}, error) {
			if val := getter.Get(name); val != nil && len(*val) > 0 {
				return *val, nil
			}
			return nil, fmt.Errorf("--%s is not found", name)
		},
	})
}

// IntVar flag decoder with default value
func (f *Flags) IntVar(name string, value int64, usage string) {
	if f.has(name) {
		panic(fmt.Sprintf("duplicate flag: %s", name))
	}
	f.d = append(f.d, FlagItem{
		req:   false,
		value: value,
		name:  name,
		usage: usage,
		call: func(getter ArgGetter) (interface{}, error) {
			if val := getter.Get(name); val != nil && len(*val) > 0 {
				return strconv.ParseInt(*val, 10, 64)
			}
			return value, nil
		},
	})
}

// Int flag decoder
func (f *Flags) Int(name string, usage string) {
	if f.has(name) {
		panic(fmt.Sprintf("duplicate flag: %s", name))
	}
	f.d = append(f.d, FlagItem{
		req:   true,
		value: 0,
		name:  name,
		usage: usage,
		call: func(getter ArgGetter) (interface{}, error) {
			if val := getter.Get(name); val != nil && len(*val) > 0 {
				return strconv.ParseInt(*val, 10, 64)
			}
			return nil, fmt.Errorf("--%s is not found", name)
		},
	})
}

// FloatVar flag decoder with default value
func (f *Flags) FloatVar(name string, value float64, usage string) {
	if f.has(name) {
		panic(fmt.Sprintf("duplicate flag: %s", name))
	}
	f.d = append(f.d, FlagItem{
		req:   false,
		value: value,
		name:  name,
		usage: usage,
		call: func(getter ArgGetter) (interface{}, error) {
			if val := getter.Get(name); val != nil && len(*val) > 0 {
				return strconv.ParseFloat(*val, 64)
			}
			return value, nil
		},
	})
}

// Float flag decoder
func (f *Flags) Float(name string, usage string) {
	if f.has(name) {
		panic(fmt.Sprintf("duplicate flag: %s", name))
	}
	f.d = append(f.d, FlagItem{
		req:   true,
		value: 0.0,
		name:  name,
		usage: usage,
		call: func(getter ArgGetter) (interface{}, error) {
			if val := getter.Get(name); val != nil && len(*val) > 0 {
				return strconv.ParseFloat(*val, 64)
			}
			return nil, fmt.Errorf("--%s is not found", name)
		},
	})
}

// Bool flag decoder
func (f *Flags) Bool(name string, usage string) {
	if f.has(name) {
		panic(fmt.Sprintf("duplicate flag: %s", name))
	}
	f.d = append(f.d, FlagItem{
		req:   false,
		value: false,
		name:  name,
		usage: usage,
		call: func(getter ArgGetter) (interface{}, error) {
			val := getter.Get(name)
			if val == nil {
				return false, nil
			}
			switch strings.ToLower(*val) {
			case "", "true", "y", "yes", "1":
				return true, nil
			case "false", "n", "no", "0":
				return false, nil
			default:
				return nil, fmt.Errorf("--%s has invalid boolean value %q", name, *val)
			}
		},
	})
}

func (f *Flags) has(name string) bool {
	for _, item := range f.d {
		if item.name == name {
			return true
		}
	}
	return false
}
