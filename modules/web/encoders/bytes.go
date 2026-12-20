/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package encoders

import (
	"fmt"
	"io"
	"net/http"

	"go.osspkg.com/errors"
	"go.osspkg.com/logx"

	"go.osspkg.com/eco/pkg/mime"
)

func StreamEncode(w http.ResponseWriter, code int, obj []byte, filename string) {
	w.Header().Set("Content-Type", mime.DetectByExt(filename))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.WriteHeader(code)

	if _, err := w.Write(obj); err != nil {
		logx.Error("web.encoders.StreamEncode", "err", err)
	}
}

func BytesEncode(w http.ResponseWriter, code int, obj []byte) {
	w.Header().Set("Content-Type", mime.DetectByContent(obj))
	w.WriteHeader(code)

	if _, err := w.Write(obj); err != nil {
		logx.Error("web.encoders.BytesEncode", "err", err)
	}
}

func RawEncode(w http.ResponseWriter, code int, contentType string, obj []byte) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(code)

	if _, err := w.Write(obj); err != nil {
		logx.Error("web.encoders.RawEncode", "err", err)
	}
}

func ReaderEncode(w http.ResponseWriter, code int, obj io.Reader, filename string) {
	sniff := make([]byte, 512)
	n, err := obj.Read(sniff)
	if err != nil && !errors.Is(err, io.EOF) {
		logx.Error("web.encoders.ReaderEncode", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if len(filename) > 0 {
		w.Header().Set("Content-Type", mime.DetectByExt(filename))
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	} else {
		w.Header().Set("Content-Type", mime.DetectByContent(sniff[:n]))
	}
	w.WriteHeader(code)

	if n > 0 {
		if _, err = w.Write(sniff[:n]); err != nil {
			logx.Error("web.encoders.ReaderEncode", "err", err)
		}
	}

	if errors.Is(err, io.EOF) {
		return
	}

	if _, err = io.Copy(w, obj); err != nil {
		logx.Error("web.encoders.ReaderEncode", "err", err)
	}
}
