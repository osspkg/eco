/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package console

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// Candidate is a shell completion suggestion.
type Candidate struct {
	Value       string
	Description string
}

// Complete returns completion candidates for args. Args exclude the program
// name; the last element is the current (possibly empty) word being completed.
// Candidates are sorted by value and include subcommands or flags depending on
// the current prefix.
func (c *Console) Complete(args []string) []Candidate {
	prefix := ""
	words := args
	if len(args) > 0 {
		prefix = args[len(args)-1]
		words = args[:len(args)-1]
	}

	kinds := c.flagKinds()
	flagsOnly := strings.HasPrefix(prefix, "-")

	if len(words) > 0 {
		last := words[len(words)-1]
		if strings.HasPrefix(last, "-") && !strings.Contains(last, "=") {
			name := flagName(last)
			if isBool, ok := kinds[name]; !ok || !isBool {
				return nil
			}
		}
	}

	command := c.root
	for i := 0; i < len(words); i++ {
		word := words[i]
		if strings.HasPrefix(word, "-") {
			if !strings.Contains(word, "=") {
				name := flagName(word)
				if isBool, ok := kinds[name]; (!ok || !isBool) && i+1 < len(words) {
					i++
				}
			}
			continue
		}
		next := command.Next(word)
		if next == nil {
			break
		}
		command = next
	}

	var candidates []Candidate
	seen := make(map[string]struct{})

	add := func(value, desc string) {
		if !strings.HasPrefix(value, prefix) {
			return
		}
		if _, exists := seen[value]; exists {
			return
		}
		seen[value] = struct{}{}
		candidates = append(candidates, Candidate{Value: value, Description: desc})
	}

	if flagsOnly {
		for _, global := range c.global {
			for _, name := range global.Flags().Names() {
				add("--"+name, "global flag")
			}
		}
		for _, name := range command.Flags().Names() {
			add("--"+name, "flag")
		}
	} else {
		for _, item := range command.List() {
			add(item.Name(), item.Description())
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Value < candidates[j].Value
	})

	return candidates
}

// complete writes candidates for shell completion. The protocol is intended
// for shell scripts and uses one candidate per line: value<TAB>description.
func (c *Console) complete(args []string) {
	writeCompletions(os.Stdout, c.Complete(args))
}

func writeCompletions(w io.Writer, candidates []Candidate) {
	for _, candidate := range candidates {
		fmt.Fprintf(w, "%s\t%s\n", candidate.Value, candidate.Description)
	}
}

func flagName(token string) string {
	name := strings.TrimLeft(token, "-")
	if idx := strings.IndexByte(name, '='); idx >= 0 {
		name = name[:idx]
	}
	return name
}

func (c *Console) flagKinds() map[string]bool {
	known := make(map[string]bool)
	var collect func(getter CommandGetter)
	collect = func(getter CommandGetter) {
		getter.Flags().Info(func(_ bool, name string, value interface{}, _ string) {
			if _, ok := value.(bool); ok {
				if _, exists := known[name]; !exists {
					known[name] = true
				}
				return
			}
			known[name] = false
		})
		for _, next := range getter.List() {
			collect(next)
		}
	}
	for _, gc := range c.global {
		collect(gc)
	}
	collect(c.root)
	return known
}

// CompletionScript returns a shell completion script for the application.
// Supported shells: bash. The returned script registers completion for the
// application name using the `complete` builtin and calls the hidden
// `__complete` protocol of the binary.
func (c *Console) CompletionScript(shell string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(shell)) {
	case "bash":
		return c.bashCompletionScript(), nil
	default:
		return "", fmt.Errorf("unsupported shell: %s", shell)
	}
}

func (c *Console) bashCompletionScript() string {
	name := strings.TrimSpace(c.name)
	if name == "" {
		name = filepath.Base(os.Args[0])
	}
	ident := shellIdentifier(name)

	script := `# bash completion for %s

_%s_completions() {
    local -a args=()
    local i
    for ((i = 1; i <= COMP_CWORD; i++)); do
        args+=("${COMP_WORDS[i]}")
    done

    COMPREPLY=()
    local out line value
    out=$(command %q __complete "${args[@]}" 2>/dev/null) || return

    while IFS= read -r line; do
        [ -z "$line" ] && continue
        value="${line%%$'\t'*}"
        [ -n "$value" ] && COMPREPLY+=("$value")
    done <<< "$out"
}

complete -o default -F _%s_completions %q
`
	return fmt.Sprintf(script, name, ident, name, ident, name)
}

func shellIdentifier(name string) string {
	var b strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "app"
	}
	return b.String()
}
