/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package jsonrpc

import (
	"encoding/json"
	"fmt"
)

type requestRaw struct {
	Id     string          `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type bulkRequestRaw []requestRaw

func (br *bulkRequestRaw) Reset() {
	*br = (*br)[:0]
}

type requestAny struct {
	Id     string `json:"id"`
	Method string `json:"method"`
	Params any    `json:"params"`
}

type bulkRequestAny []requestAny

func (br *bulkRequestAny) Reset() {
	*br = (*br)[:0]
}

type responseRaw struct {
	Id     string          `json:"id"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *RPCError       `json:"error,omitempty"`
}

type bulkResponseRaw []responseRaw

func (br *bulkResponseRaw) Reset() {
	*br = (*br)[:0]
}

type responseAny struct {
	Id     string    `json:"id"`
	Result any       `json:"result,omitempty"`
	Error  *RPCError `json:"error,omitempty"`
}

type bulkResponseAny []responseAny

func (br *bulkResponseAny) Reset() {
	*br = (*br)[:0]
}

type RPCError struct {
	Message string            `json:"message"`
	Code    int64             `json:"code"`
	Ctx     map[string]string `json:"ctx,omitempty"`
}

func (e *RPCError) Error() string {
	if e.Ctx != nil {
		return fmt.Sprintf("#%d %v {%+v}", e.Code, e.Message, e.Ctx)
	}
	return fmt.Sprintf("#%d %v", e.Code, e.Message)
}

func errConvert(e error) *RPCError {
	if e == nil {
		return nil
	}
	err := &RPCError{}
	te, ok := e.(TError)
	if ok {
		err.Code = te.GetCode()
		err.Message = te.GetMessage()
		err.Ctx = te.GetContext()
	} else {
		err.Message = e.Error()
	}
	return err
}
