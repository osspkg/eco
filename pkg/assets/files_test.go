/*
 *  Copyright (c) 2021-2023 Mikhail Knyazhev <markus621@gmail.com>. All rights reserved.
 *  Use of this source code is governed by a BSD-3-Clause license that can be found in the LICENSE file.
 */

package assets_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"go.osspkg.com/casecheck"

	"go.osspkg.com/eco/pkg/assets"
)

func TestUnit_ReadDir(t *testing.T) {
	c := assets.New()

	casecheck.NoError(t, c.FromDir("."))
	casecheck.Equal(t, []string{
		"/cache.go",
		"/files.go",
		"/files_test.go",
		"/targz.go",
	}, c.List())
}

func TestFromDirNotFound(t *testing.T) {
	c := assets.New()
	err := c.FromDir(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("FromDir on missing directory should return an error")
	}
}

func TestCacheZeroValueAndCopy(t *testing.T) {
	var c assets.Cache

	input := []byte("hello")
	c.Set("/a.txt", input)
	input[0] = 'H'

	got, ct := c.Get("/a.txt")
	if string(got) != "hello" {
		t.Fatalf("Get() = %q, want %q", got, "hello")
	}
	if ct != "text/plain" {
		t.Fatalf("Get() content type = %q, want %q", ct, "text/plain")
	}

	got[0] = 'X'
	got2, _ := c.Get("/a.txt")
	if string(got2) != "hello" {
		t.Fatalf("Get() after mutating returned slice = %q, want %q", got2, "hello")
	}
}

func TestTarRoundTripSkipsNonRegular(t *testing.T) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	entries := []struct {
		name string
		body []byte
		typ  byte
	}{
		{name: "dir/", typ: tar.TypeDir},
		{name: "dir/file.txt", body: []byte("file"), typ: tar.TypeReg},
		{name: "/root.txt", body: []byte("root"), typ: tar.TypeReg},
	}
	for _, e := range entries {
		if err := tw.WriteHeader(&tar.Header{
			Name:     e.name,
			Mode:     0o644,
			Size:     int64(len(e.body)),
			Typeflag: e.typ,
		}); err != nil {
			t.Fatal(err)
		}
		if len(e.body) > 0 {
			if _, err := tw.Write(e.body); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}

	c := assets.New()
	casecheck.NoError(t, c.FromTar(&buf))
	casecheck.Equal(t, []string{"/dir/file.txt", "/root.txt"}, c.List())

	data, _ := c.Get("/dir/file.txt")
	casecheck.Equal(t, []byte("file"), data)
}

func TestTGZRoundTrip(t *testing.T) {
	src := assets.New()
	src.Set("/index.html", []byte("<html></html>"))
	src.Set("/app.js", []byte("console.log(1)"))

	var compressed bytes.Buffer
	casecheck.NoError(t, src.ToTGZ(&compressed))

	dst := assets.New()
	casecheck.NoError(t, dst.FromTGZ(&compressed))
	casecheck.Equal(t, []string{"/app.js", "/index.html"}, dst.List())

	got, ct := dst.Get("/index.html")
	casecheck.Equal(t, []byte("<html></html>"), got)
	casecheck.Equal(t, "text/html", ct)

	var b64 bytes.Buffer
	casecheck.NoError(t, src.ToBase64TGZ(&b64))

	fromB64 := assets.New()
	casecheck.NoError(t, fromB64.FromBase64TGZ(b64.String()))
	casecheck.Equal(t, []string{"/app.js", "/index.html"}, fromB64.List())
}

func TestTGZFromReader(t *testing.T) {
	src := assets.New()
	src.Set("/a.txt", []byte("a"))

	var compressed bytes.Buffer
	gw := gzip.NewWriter(&compressed)
	casecheck.NoError(t, src.ToTar(gw))
	casecheck.NoError(t, gw.Close())

	dst := assets.New()
	casecheck.NoError(t, dst.FromTGZ(bytes.NewReader(compressed.Bytes())))

	got, _ := dst.Get("/a.txt")
	casecheck.Equal(t, []byte("a"), got)
}

func TestToFileFromFile(t *testing.T) {
	dir := t.TempDir()

	src := assets.New()
	src.Set("/a.txt", []byte("content"))

	for _, name := range []string{"assets.tar", "assets.tar.gz"} {
		t.Run(name, func(t *testing.T) {
			filename := filepath.Join(dir, name)
			if err := src.ToFile(filename); err != nil {
				t.Fatal(err)
			}

			dst := assets.New()
			if err := dst.FromFile(filename); err != nil {
				t.Fatal(err)
			}

			got, _ := dst.Get("/a.txt")
			casecheck.Equal(t, []byte("content"), got)
		})
	}

	if err := src.ToFile(filepath.Join(dir, "assets.zip")); err == nil {
		t.Fatal("ToFile with unknown extension should return an error")
	}
}

func TestToTarConcurrentWithSet(t *testing.T) {
	c := assets.New()
	c.Set("/a.txt", []byte("hello"))

	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			var b bytes.Buffer
			if err := c.ToTar(&b); err != nil {
				t.Errorf("ToTar() error: %v", err)
			}
		}()
		go func() {
			defer wg.Done()
			c.Set("/b.txt", []byte("x"))
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("ToTar deadlocked with concurrent Set")
	}
}
