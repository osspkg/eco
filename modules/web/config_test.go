/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package web

import (
	"testing"
	"time"

	"go.osspkg.com/casecheck"
	"go.osspkg.com/unic"
)

func TestUnit_ConfigUnic(t *testing.T) {
	data := []byte(`
http {
	tag main;
	addr 127.0.0.1:8080;
	network tcp;
	read_timeout 1000000000;
	write_timeout 2000000000;
	idle_timeout 3000000000;
	shutdown_timeout 4000000000;
	tls {
		autogen [localhost];
		next_protos [h2];
	}
}
`)

	var cfg ConfigGroup
	casecheck.NoError(t, unic.Unmarshal(data, &cfg))
	casecheck.Equal(t, 1, len(cfg.HTTP))

	item := cfg.HTTP[0]
	casecheck.Equal(t, "main", item.Tag)
	casecheck.Equal(t, "127.0.0.1:8080", item.Addr)
	casecheck.Equal(t, "tcp", item.Network)
	casecheck.Equal(t, time.Second, item.ReadTimeout)
	casecheck.Equal(t, 2*time.Second, item.WriteTimeout)
	casecheck.Equal(t, 3*time.Second, item.IdleTimeout)
	casecheck.Equal(t, 4*time.Second, item.ShutdownTimeout)
	casecheck.NotNil(t, item.Tls)
	casecheck.Equal(t, []string{"localhost"}, item.Tls.Autogen)
	casecheck.Equal(t, []string{"h2"}, item.Tls.NextProtos)
	casecheck.NoError(t, cfg.Validate())
}
