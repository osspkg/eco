/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package broker

import (
	"fmt"
	"reflect"

	"go.osspkg.com/errors"
	"go.osspkg.com/logx"

	"go.osspkg.com/eco/pkg/xc"

	"go.osspkg.com/eco/pkg/dic"
)

type UniversalBroker[T any] struct {
	objects []T
	index   int

	onStartCallback func(xc.Context, T) error
	onStopCallback  func(T) error
}

func WithUniversalBroker[T any](
	onStartCallback func(xc.Context, T) error,
	onStopCallback func(T) error,
) *UniversalBroker[T] {
	return &UniversalBroker[T]{
		objects:         make([]T, 0, 10),
		index:           0,
		onStartCallback: onStartCallback,
		onStopCallback:  onStopCallback,
	}
}

func (u *UniversalBroker[T]) Name() string {
	return fmt.Sprintf("UniversalBroker: %s", getTypeName[T]())
}

func (u *UniversalBroker[T]) Priority() int {
	return 0
}

func (u *UniversalBroker[T]) Apply(arg any) {
	if arg == nil {
		return
	}
	if v, ok := arg.(T); ok {
		u.objects = append(u.objects, v)
	}
}

func (u *UniversalBroker[T]) OnStart(ctx xc.Context) error {
	logx.Info("Universal Broker", "do", "start", "type", getTypeName[T](), "count", len(u.objects))

	if u.onStartCallback == nil || len(u.objects) == 0 {
		return nil
	}

	for i := 0; i < len(u.objects); i++ {
		if err := u.onStartCallback(ctx, u.objects[i]); err != nil {
			return err
		}
		u.index = i + 1
	}

	return nil
}

func (u *UniversalBroker[T]) OnStop() error {
	logx.Info("Universal Broker", "do", "stop", "type", getTypeName[T](), "count", len(u.objects))

	if u.onStopCallback == nil || len(u.objects) == 0 {
		return nil
	}

	var errResult error
	for ; u.index > 0; u.index-- {
		i := u.index - 1
		if err := u.onStopCallback(u.objects[i]); err != nil {
			errResult = errors.Wrap(
				errResult,
				errors.Wrapf(err, "down [%T] service error", u.objects[i]),
			)
		}
	}

	return errResult
}

func getTypeName[T any]() string {
	ref := reflect.ValueOf(new(T)).Elem()
	return dic.ResolveAddress(ref.Type(), ref)
}
