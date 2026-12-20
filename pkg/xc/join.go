/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package xc

import (
	"context"
	"time"
)

type joinedCtx struct {
	main  context.Context
	multi []context.Context
}

func (j joinedCtx) Deadline() (deadline time.Time, has bool) {
	for _, ctx := range j.multi {
		dl, ok := ctx.Deadline()
		if !ok {
			continue
		}

		if !has {
			deadline, has = dl, true
			continue
		}

		if dl.Before(deadline) {
			deadline = dl
		}
	}

	return
}

func (j joinedCtx) Done() <-chan struct{} {
	return j.main.Done()
}

func (j joinedCtx) Err() error {
	return context.Cause(j.main)
}

func (j joinedCtx) Value(key any) any {
	for _, ctx := range j.multi {
		if value := ctx.Value(key); value != nil {
			return value
		}
	}
	return nil
}

func (joinedCtx) String() string {
	return "xc.Join"
}

func Join(multi ...context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancelCause(context.Background())

	children := make([]context.Context, 0, len(multi))
	stops := make([]func() bool, 0, len(multi))

	for _, c := range multi {
		if c == nil {
			continue
		}

		children = append(children, c)

		if err := c.Err(); err != nil {
			cancel(err)
			continue
		}

		stops = append(stops, context.AfterFunc(c, func() {
			cancel(c.Err())
		}))
	}

	if len(children) == 0 {
		return ctx, func() { cancel(nil) }
	}

	c := joinedCtx{
		main:  ctx,
		multi: children,
	}

	return c, func() {
		for _, stop := range stops {
			stop()
		}
		cancel(nil)
	}
}
