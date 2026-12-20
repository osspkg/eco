/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package encoders

import (
	"encoding/json"
	"io"
	"net/http"

	"go.osspkg.com/logx"
)

func JSONEncode(w http.ResponseWriter, code int, obj any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)

	b, err := json.Marshal(obj)
	if err != nil {
		logx.Error("web.encoders.JSONEncode", "err", err)
		return
	}
	if _, err = w.Write(b); err != nil {
		logx.Error("web.encoders.JSONEncode", "err", err)
	}
}

func JSONDecode(r *http.Request, obj any) error {
	b, err := io.ReadAll(io.LimitReader(r.Body, MaxRequestBodyBytes+1))
	if err != nil {
		return err
	}
	if int64(len(b)) > MaxRequestBodyBytes {
		return ErrRequestBodyTooLarge
	}
	return json.Unmarshal(b, obj)
}
