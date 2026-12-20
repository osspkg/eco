/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package assets

import (
	"bytes"
	"net/http"
	"sort"
	"strings"
	"sync"

	"go.osspkg.com/eco/pkg/mime"
	"go.osspkg.com/goppy/v3/plugins/web"
	"go.osspkg.com/syncing"
)

type Reader interface {
	Get(filename string) ([]byte, string)
	List() []string

	ResponseWrite(w http.ResponseWriter, filename string) error
}

// Cache model
type Cache struct {
	once  sync.Once
	files *syncing.Map[string, []byte]
}

func (c *Cache) init() *syncing.Map[string, []byte] {
	c.once.Do(func() {
		c.files = syncing.NewMap[string, []byte](0)
	})
	return c.files
}

// New init cache
func New() *Cache {
	c := &Cache{}
	c.init()
	return c
}

// Reset clean cache
func (c *Cache) Reset() {
	c.init().Reset()
}

// Set setting data to cache
func (c *Cache) Set(filename string, v []byte) {
	c.init().Set(filename, bytes.Clone(v))
}

// Get getting file by name
func (c *Cache) Get(filename string) ([]byte, string) {
	b, ok := c.init().Get(filename)
	if !ok {
		return nil, ""
	}
	return bytes.Clone(b), mime.DetectByExt(filename)
}

func (c *Cache) ResponseWrite(w http.ResponseWriter, filename string) error {
	b, ct := c.Get(filename)
	if b == nil {
		w.WriteHeader(http.StatusNotFound)
		return nil
	}

	w.Header().Set("Content-Type", ct)
	w.WriteHeader(http.StatusOK)
	_, err := w.Write(b)
	return err
}

type WebHandlerConfig struct {
	DefaultIndex  string
	NotFoundIndex string
	ReplacePrefix map[string]string
}

func (c *Cache) WebHandler(whc WebHandlerConfig) func(ctx web.Ctx) {
	prefixes := make([]string, 0, len(whc.ReplacePrefix))
	for from := range whc.ReplacePrefix {
		prefixes = append(prefixes, from)
	}
	sort.Slice(prefixes, func(i, j int) bool {
		if len(prefixes[i]) != len(prefixes[j]) {
			return len(prefixes[i]) > len(prefixes[j])
		}
		return prefixes[i] < prefixes[j]
	})

	list := make([]string, 0, len(prefixes)*2)
	for _, from := range prefixes {
		list = append(list, from, whc.ReplacePrefix[from])
	}
	repl := strings.NewReplacer(list...)
	return func(ctx web.Ctx) {
		filepath := ctx.Request().URL.Path

		switch filepath {
		case "", "/":
			filepath = whc.DefaultIndex
		default:
			filepath = repl.Replace(filepath)
		}

		code := http.StatusOK

		b, ct := c.Get(filepath)
		if b == nil {
			code = http.StatusNotFound
			filepath = whc.NotFoundIndex

			b, ct = c.Get(filepath)
		}

		if b == nil {
			ct = mime.TextHTML
		}

		ctx.Raw(code, ct, b)
	}
}

// List getting all files list
func (c *Cache) List() []string {
	result := c.init().Keys()

	sort.Strings(result)

	return result
}

func (c *Cache) snapshot() ([]string, map[string][]byte) {
	filesMap := c.init()
	names := make([]string, 0, filesMap.Size())
	files := make(map[string][]byte, filesMap.Size())

	for name, data := range filesMap.Yield() {
		names = append(names, name)
		files[name] = data
	}
	sort.Strings(names)

	return names, files
}
