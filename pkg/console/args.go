/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package console

import (
	"strconv"
	"strings"
)

type (
	// ValidFunc validate argument interface
	ValidFunc func([]string) ([]string, error)
	// Argument model
	Argument struct {
		ValidFunc ValidFunc
	}
)

func (a *Args) List() []Arg { return append([]Arg(nil), a.list...) }

// NewArgument constructor
func NewArgument() *Argument {
	return &Argument{}
}

type (
	// Args list model
	Args struct {
		list []Arg
		next []string
	}
	// Arg model
	Arg struct {
		Key   string
		Value string
	}
	// ArgGetter argument getter interface
	ArgGetter interface {
		Has(name string) bool
		Get(name string) *string
	}
)

// NewArgs constructor
func NewArgs() *Args {
	return &Args{
		list: make([]Arg, 0),
		next: make([]string, 0),
	}
}

func (a *Args) Has(name string) bool {
	for i := len(a.list) - 1; i >= 0; i-- {
		v := a.list[i]
		if v.Key == name {
			return true
		}
	}
	return false
}

func (a *Args) Get(name string) *string {
	for i := range a.list {
		if a.list[i].Key == name {
			value := a.list[i].Value
			return &value
		}
	}
	return nil
}

func (a *Args) Next() []string {
	return a.next
}

// Parse parses command line arguments. Flag names passed as boolFlags are
// treated as boolean switches: they do not consume the following argument and
// `--flag` without a value is stored as an empty value.
func (a *Args) Parse(list []string, boolFlags ...string) *Args {
	bools := make(map[string]struct{}, len(boolFlags))
	for _, name := range boolFlags {
		bools[name] = struct{}{}
	}

	for i := 0; i < len(list); i++ {
		token := list[i]

		if token == "--" {
			a.next = append(a.next, list[i+1:]...)
			break
		}

		if !isFlagToken(token) {
			a.next = append(a.next, token)
			continue
		}

		v := strings.TrimPrefix(token, "-")
		if strings.HasPrefix(v, "-") {
			v = v[1:]
		}

		vs := strings.SplitN(v, "=", 2)
		arg := Arg{Key: vs[0]}

		if len(vs) == 2 {
			arg.Value = vs[1]
			a.list = append(a.list, arg)
			continue
		}

		_, isBool := bools[arg.Key]
		if !isBool && i+1 < len(list) && !isFlagToken(list[i+1]) {
			arg.Value = list[i+1]
			i++
		}

		a.list = append(a.list, arg)
	}

	return a
}

func isFlagToken(token string) bool {
	if len(token) < 2 || token[0] != '-' {
		return false
	}
	if _, err := strconv.ParseFloat(token, 64); err == nil {
		return false
	}
	return true
}
