/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package mime

import (
	"errors"
	"strings"

	"go.osspkg.com/syncing"
)

// ContentMatcher reports whether the sniffed content matches a custom type.
// The content slice contains at most sniffLen bytes read from the start of the
// input and may be shorter if the input is smaller.
type ContentMatcher func(content []byte) bool

var detectors = syncing.NewMap[string, ContentMatcher](8)

// RegisterContentDetector adds or replaces a custom content detector in the
// global registry. Custom detectors are checked before http.DetectContentType,
// so a detector can override or refine the standard detection (for example, to
// recognize JSON or CSV as a specific type). Repeated registration for the same
// contentType replaces the previous matcher.
// It returns an error if contentType is empty or malformed, or if match is nil.
func RegisterContentDetector(contentType string, match ContentMatcher) error {
	contentType = strings.TrimSpace(contentType)
	if contentType == "" || !strings.Contains(contentType, "/") {
		return errors.New("mime: invalid content type")
	}
	if match == nil {
		return errors.New("mime: nil content matcher")
	}

	detectors.Set(contentType, match)

	return nil
}

// UnregisterContentDetector removes the custom detector registered for the
// given content type from the global registry.
// It reports whether a detector was removed.
func UnregisterContentDetector(contentType string) {
	contentType = strings.TrimSpace(contentType)

	detectors.Del(contentType)
}

func detectCustomContent(content []byte) string {
	for contentType, match := range detectors.Yield() {
		if match(content) {
			return contentType
		}
	}

	return ""
}
