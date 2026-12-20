/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package console

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

func helpView(tool string, desc string, c CommandGetter, global []CommandGetter, args []string) {
	if _, err := io.WriteString(os.Stdout, renderHelp(tool, desc, c, global, args)); err != nil {
		Fatalf("%s", err.Error())
	}
	os.Exit(0)
}

func renderHelp(tool string, desc string, c CommandGetter, global []CommandGetter, args []string) string {
	var b strings.Builder

	writeSection := func(title, body string) {
		if body == "" {
			return
		}
		b.WriteString(title)
		b.WriteByte('\n')
		b.WriteString(body)
		if !strings.HasSuffix(body, "\n") {
			b.WriteByte('\n')
		}
		b.WriteByte('\n')
	}

	writeSection("NAME", fmt.Sprintf("    %s - %s\n", tool, desc))

	var commandDesc string
	if c != nil {
		commandDesc = c.Description()
	}

	usage := []string{tool}
	usage = append(usage, args...)
	if c != nil && (len(c.Flags().Names()) > 0 || len(global) > 0) {
		usage = append(usage, "[flags]")
	}
	if c != nil && len(c.List()) > 0 {
		usage = append(usage, "<command>")
	}
	writeSection("SYNOPSIS", "    "+strings.Join(usage, " ")+"\n")

	if commandDesc != "" {
		writeSection("DESCRIPTION", "    "+commandDesc+"\n")
	}

	if c != nil {
		writeSection("FLAGS", formatFlags(c, global))
	}

	if c != nil {
		writeSection("COMMANDS", formatCommands(c.List()))
	}

	return strings.TrimRight(b.String(), "\n") + "\n"
}

func formatCommands(commands []CommandGetter) string {
	if len(commands) == 0 {
		return ""
	}

	sorted := append([]CommandGetter(nil), commands...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Name() < sorted[j].Name()
	})

	width := 0
	for _, cmd := range sorted {
		if n := len(cmd.Name()); n > width {
			width = n
		}
	}

	var b strings.Builder
	for _, cmd := range sorted {
		b.WriteString("    ")
		b.WriteString(cmd.Name())
		if desc := cmd.Description(); desc != "" {
			b.WriteString(strings.Repeat(" ", width-len(cmd.Name())+2))
			b.WriteString(desc)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func formatFlags(c CommandGetter, global []CommandGetter) string {
	type flagLine struct {
		prefix string
		name   string
		usage  string
	}

	var all, cmdFlags, globalFlags []flagLine

	collect := func(flags FlagsGetter, target *[]flagLine) {
		flags.Info(func(req bool, name string, value interface{}, usage string) {
			dashes := 1
			if len(name) > 1 {
				dashes = 2
			}
			defaultValue := ""
			if !req {
				defaultValue = fmt.Sprintf(" (default: %+v)", value)
			}
			line := flagLine{
				prefix: strings.Repeat("-", dashes),
				name:   name,
				usage:  strings.TrimSpace(usage + defaultValue),
			}
			*target = append(*target, line)
			all = append(all, line)
		})
	}

	for _, gc := range global {
		collect(gc.Flags(), &globalFlags)
	}
	collect(c.Flags(), &cmdFlags)

	width := 0
	for _, item := range all {
		if n := len(item.prefix) + len(item.name); n > width {
			width = n
		}
	}

	var b strings.Builder
	write := func(lines []flagLine, suffix string) {
		for _, item := range lines {
			flagName := item.prefix + item.name
			b.WriteString("    ")
			b.WriteString(flagName)
			if item.usage != "" || suffix != "" {
				b.WriteString(strings.Repeat(" ", width-len(flagName)+2))
				b.WriteString(item.usage)
				if suffix != "" {
					if item.usage != "" {
						b.WriteByte(' ')
					}
					b.WriteString(suffix)
				}
			}
			b.WriteByte('\n')
		}
	}

	write(globalFlags, "[GLOBAL]")
	write(cmdFlags, "")
	return b.String()
}
