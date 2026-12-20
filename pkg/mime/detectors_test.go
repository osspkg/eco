/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package mime_test

import (
	"bytes"
	"testing"

	"go.osspkg.com/eco/pkg/mime"
)

func TestCustomContentDetector(t *testing.T) {
	const jsonType = "application/x-custom-json"

	if err := mime.RegisterContentDetector("", func([]byte) bool { return true }); err == nil {
		t.Fatal("RegisterContentDetector with empty content type should fail")
	}
	if err := mime.RegisterContentDetector("text", func([]byte) bool { return true }); err == nil {
		t.Fatal("RegisterContentDetector with malformed content type should fail")
	}
	if err := mime.RegisterContentDetector(jsonType, nil); err == nil {
		t.Fatal("RegisterContentDetector with nil matcher should fail")
	}

	err := mime.RegisterContentDetector(jsonType, func(content []byte) bool {
		trimmed := bytes.TrimSpace(content)
		return len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[')
	})
	if err != nil {
		t.Fatal(err)
	}
	defer mime.UnregisterContentDetector(jsonType)

	input := []byte(`{"key":"value"}`)
	if got := mime.DetectByContent(input); got != jsonType {
		t.Fatalf("DetectByContent(json) = %q, want %q", got, jsonType)
	}
	if got := mime.DetectByContent(bytes.NewReader(input)); got != jsonType {
		t.Fatalf("DetectByContent(reader) = %q, want %q", got, jsonType)
	}

	mime.UnregisterContentDetector(jsonType)

	if got, want := mime.DetectByContent(input), "text/plain; charset=utf-8"; got != want {
		t.Fatalf("DetectByContent after unregister = %q, want %q", got, want)
	}

	mime.UnregisterContentDetector(jsonType)
}

func TestCustomContentDetectorOverridesStandard(t *testing.T) {
	const customType = "text/x-custom-hello"
	if err := mime.RegisterContentDetector(customType, func(content []byte) bool {
		return bytes.HasPrefix(content, []byte("hello"))
	}); err != nil {
		t.Fatal(err)
	}
	defer mime.UnregisterContentDetector(customType)

	if got := mime.DetectByContent("hello world"); got != customType {
		t.Fatalf("DetectByContent(hello world) = %q, want %q", got, customType)
	}
}
