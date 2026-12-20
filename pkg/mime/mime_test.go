/*
 *  Copyright (c) 2021-2023 Mikhail Knyazhev <markus621@gmail.com>. All rights reserved.
 *  Use of this source code is governed by a BSD-3-Clause license that can be found in the LICENSE file.
 */

package mime_test

import (
	"bytes"
	"os"
	"testing"

	"go.osspkg.com/eco/pkg/mime"
)

func TestDetectByExt(t *testing.T) {
	tests := []struct {
		filename string
		want     string
	}{
		{filename: "/style.css", want: "text/css"},
		{filename: "IMAGE.PNG", want: "image/png"},
		{filename: "archive.tar.gz", want: "application/gzip"},
		{filename: "unknown.unknown-ext", want: "application/octet-stream"},
		{filename: "no-extension", want: "application/octet-stream"},
	}
	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			if got := mime.DetectByExt(tt.filename); got != tt.want {
				t.Errorf("DetectByExt(%q) = %q, want %q", tt.filename, got, tt.want)
			}
		})
	}
}

func TestDetectByContent(t *testing.T) {
	tests := []struct {
		name    string
		content any
		want    string
	}{
		{name: "short text bytes", content: []byte("hello"), want: "text/plain; charset=utf-8"},
		{name: "short text string", content: "hello", want: "text/plain; charset=utf-8"},
		{name: "html", content: []byte("<html><body>hi</body></html>"), want: "text/html; charset=utf-8"},
		{name: "empty", content: []byte{}, want: "text/plain; charset=utf-8"},
		{name: "png", content: []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, want: "image/png"},
		{name: "unsupported type", content: 123, want: "application/octet-stream"},
		{name: "nil", content: nil, want: "application/octet-stream"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mime.DetectByContent(tt.content); got != tt.want {
				t.Errorf("DetectByContent(%q) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestDetectByContentReaderAtKeepsPosition(t *testing.T) {
	r := bytes.NewReader([]byte("hello world"))
	if got, want := mime.DetectByContent(r), "text/plain; charset=utf-8"; got != want {
		t.Fatalf("DetectByContent(reader) = %q, want %q", got, want)
	}
	if r.Len() != len("hello world") {
		t.Fatalf("bytes.Reader position changed: remaining = %d", r.Len())
	}
}

func TestDetectByContentReaderKeepsPosition(t *testing.T) {
	seeker := &readerSeeker{Reader: bytes.NewReader([]byte("hello world"))}
	if got, want := mime.DetectByContent(seeker), "text/plain; charset=utf-8"; got != want {
		t.Fatalf("DetectByContent(reader) = %q, want %q", got, want)
	}
	if got := seeker.Len(); got != len("hello world") {
		t.Fatalf("reader position changed: remaining = %d", got)
	}
}

func TestDetectByContentFileKeepsOffset(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "mime")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	if _, err = f.WriteString("hello world"); err != nil {
		t.Fatal(err)
	}
	if _, err = f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}

	if got, want := mime.DetectByContent(f), "text/plain; charset=utf-8"; got != want {
		t.Fatalf("DetectByContent(file) = %q, want %q", got, want)
	}
	pos, err := f.Seek(0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if pos != 0 {
		t.Fatalf("file offset changed: %d, want 0", pos)
	}
}

type readerSeeker struct {
	*bytes.Reader
}

func (r *readerSeeker) Read(p []byte) (int, error) {
	return r.Reader.Read(p)
}

func (r *readerSeeker) Seek(offset int64, whence int) (int64, error) {
	return r.Reader.Seek(offset, whence)
}
