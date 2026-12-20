/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.osspkg.com/eco/pkg/console"
)

type contextKey struct{}

func main() {
	app := console.New("console-demo", "example CLI built with pkg/console")

	app.AddGlobal(console.NewCommand(func(c console.CommandSetter) {
		c.Setup("global", "global options")
		c.Flag(func(f console.FlagsSetter) {
			f.Bool("verbose", "print debug information")
		})
		c.ExecFunc(func(ctx context.Context, verbose bool) context.Context {
			console.ShowDebug(verbose)
			return context.WithValue(ctx, contextKey{}, "value from global")
		})
	}))

	app.AddCommand(
		// Command with flags.
		console.NewCommand(func(c console.CommandSetter) {
			c.Setup("serve", "start HTTP server")
			c.Flag(func(f console.FlagsSetter) {
				f.StringVar("addr", ":8080", "listen address")
				f.Bool("tls", "enable TLS")
			})
			c.ExecFunc(func(ctx context.Context, addr string, tls bool) {
				console.Infof("starting server on %s (tls=%v, context=%v)", addr, tls, ctx.Value(contextKey{}))
				console.Debugf("debug mode is enabled")
			})
		}),

		// Command with positional arguments and validation.
		console.NewCommand(func(c console.CommandSetter) {
			c.Setup("echo", "print positional arguments")
			c.Flag(func(f console.FlagsSetter) {
				f.Bool("upper", "convert to upper case")
			})
			c.ArgumentFunc(func(args []string) ([]string, error) {
				if len(args) == 0 {
					return nil, errors.New("at least one argument is required")
				}
				return []string{strings.Join(args, " ")}, nil
			})
			c.ExecFunc(func(args []string, upper bool) {
				text := args[0]
				if upper {
					text = strings.ToUpper(text)
				}
				console.Rawf("%s", text)
			})
		}),

		// Nested commands.
		console.NewCommand(func(c console.CommandSetter) {
			c.Setup("db", "database management")

			c.AddCommand(
				console.NewCommand(func(c console.CommandSetter) {
					c.Setup("migrate", "apply database migrations")
					c.ExecFunc(func() {
						console.Infof("migrations applied")
					})
				}),
				console.NewCommand(func(c console.CommandSetter) {
					c.Setup("seed", "fill database with seed data")
					c.ExecFunc(func() {
						console.Infof("seed data inserted")
					})
				}),
			)
		}),

		// Command that stops gracefully on Ctrl+C / SIGTERM.
		console.NewCommand(func(c console.CommandSetter) {
			c.Setup("wait", "wait until interrupted")
			c.ExecFunc(func(ctx context.Context) {
				console.Infof("waiting for interrupt (Ctrl+C)...")
				<-ctx.Done()
				console.Infof("stopped: %v", ctx.Err())
			})
		}),

		// Shell completion script: console-demo completion --shell bash.
		console.NewCommand(func(c console.CommandSetter) {
			c.Setup("completion", "print shell completion script")
			c.Flag(func(f console.FlagsSetter) {
				f.StringVar("shell", "bash", "target shell")
			})
			c.ExecFunc(func(shell string) {
				script, err := app.CompletionScript(shell)
				if err != nil {
					console.Fatalf("%s", err.Error())
				}
				fmt.Print(script)
			})
		}),

		// Interactive selection.
		console.NewCommand(func(c console.CommandSetter) {
			c.Setup("pick", "choose and print items interactively")
			c.ExecFunc(func() {
				console.InteractiveMenu{
					Title:       "Pick items",
					Items:       []string{"alpha", "beta", "gamma"},
					MultiChoice: true,
					MaxCols:     2,
					CallBack: func(selected ...string) {
						fmt.Println("selected:", strings.Join(selected, ", "))
					},
				}.Run()
			})
		}),
	)

	app.Exec()
}
