/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package xc

import "context"

func Get[K, V any](ctx context.Context, key K) (value V, ok bool) {
	v := ctx.Value(key)
	if v == nil {
		return
	}
	value, ok = v.(V)
	return
}

func Set[K, V any](ctx context.Context, key K, value V) context.Context {
	return context.WithValue(ctx, key, value)
}
