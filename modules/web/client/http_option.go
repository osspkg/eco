/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package client

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"runtime"
	"time"

	"go.osspkg.com/eco/modules/auth/signature"
	"go.osspkg.com/eco/modules/web/client/comparison"
)

type HTTPOption func(c *httpCli)

func WithProxy(proxy string) HTTPOption {
	return func(c *httpCli) {
		c.nativeClient.Transport.(*http.Transport).Proxy = proxyUrl(proxy)
	}
}

func WithTimeouts(timeout, keepAlive time.Duration) HTTPOption {
	return func(c *httpCli) {
		c.netDialer.Timeout = timeout
		c.netDialer.KeepAlive = keepAlive
	}
}

func WithMaxIdleConns(count int) HTTPOption {
	return func(c *httpCli) {
		c.nativeClient.Transport.(*http.Transport).MaxIdleConns = count
	}
}

func WithUnixSocket(path string) HTTPOption {
	return func(c *httpCli) {
		if runtime.GOOS == "windows" {
			c.nativeClient.Transport.(*http.Transport).DialContext = func(context.Context, string, string) (net.Conn, error) {
				return nil, fmt.Errorf("unix sockets are not supported on Windows; use TCP or named pipes")
			}
			return
		}
		c.nativeClient.Transport.(*http.Transport).DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return c.netDialer.Dial("unix", path)
		}
	}
}

func WithStaticHeader(key, value string) HTTPOption {
	return func(c *httpCli) {
		c.defaultHeaders.Set(key, value)
	}
}

func WithContextHeaderValue(header string, key any) HTTPOption {
	return func(c *httpCli) {
		c.contextHeaders[header] = key
	}
}

func WithComparisonType(types ...comparison.Type) HTTPOption {
	return func(c *httpCli) {
		c.types = types
	}
}

func WithSignatures(sigs map[string]signature.Signature) HTTPOption {
	return func(c *httpCli) {
		c.signStore.Replace(sigs)
	}
}
