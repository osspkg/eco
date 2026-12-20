/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package mime

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"go.osspkg.com/cast"
)

const (
	sniffLen = 512
)

// DetectByExt detects MIME type by filename extension.
// Returns OctetStream for unknown extensions.
func DetectByExt(filename string) string {
	ext := filepath.Ext(filename)
	ext = strings.ToLower(ext)
	if ct, ok := contentType[ext]; ok {
		return ct
	}
	return OctetStream
}

// DetectByContent detects MIME type by content.
// Supported types are []byte, string, io.ReaderAt, io.Reader and cast.Byter.
// io.ReaderAt is checked first so types implementing both interfaces are read
// without changing their position. For io.Seeker readers the position is
// restored after reading. Custom detectors registered via
// RegisterContentDetector are checked before http.DetectContentType.
// Unsupported types return OctetStream.
func DetectByContent(content any) string {
	sniff := make([]byte, sniffLen)
	n := 0
	try := true

	switch b := content.(type) {
	case []byte:
		n = copy(sniff, b)
	case string:
		n = copy(sniff, b)
	case io.ReaderAt:
		n, _ = b.ReadAt(sniff, 0)
	case io.Reader:
		var pos int64
		seeker, canSeek := b.(io.Seeker)
		if canSeek {
			if current, err := seeker.Seek(0, io.SeekCurrent); err == nil {
				pos = current
			} else {
				canSeek = false
			}
		}

		n, _ = b.Read(sniff)

		if canSeek {
			_, _ = seeker.Seek(pos, io.SeekStart)
		}
	case cast.Byter:
		n = copy(sniff, b.Bytes())
	default:
		try = false
	}

	if try {
		if ct := detectCustomContent(sniff[:n]); len(ct) > 0 {
			return ct
		}
		if ct := http.DetectContentType(sniff[:n]); len(ct) > 0 {
			return ct
		}
	}

	return OctetStream
}
