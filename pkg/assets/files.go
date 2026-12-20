/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package assets

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"go.osspkg.com/errors"
)

const FileSuffix = "_assets.go"

var (
	ErrUndefinedFormat = errors.New("undefined format")
)

func (c *Cache) fileCreate(filename string, call func(w io.Writer) error) error {
	dir := filepath.Dir(filename)
	tmp, err := os.CreateTemp(dir, ".assets-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()

	if err = call(tmp); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err = tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err = os.Rename(tmpName, filename); err != nil {
		_ = os.Remove(tmpName)
		return err
	}

	return nil
}

func (c *Cache) fileOpen(filename string, call func(r io.Reader) error) error {
	fi, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer fi.Close() //nolint:errcheck
	return call(fi)
}

func (c *Cache) FromFile(filename string) error {
	name := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(name, ".tar.gz"):
		return c.fileOpen(filename, func(v io.Reader) error {
			return c.FromTGZ(v)
		})

	case strings.HasSuffix(name, ".tar"):
		return c.fileOpen(filename, func(v io.Reader) error {
			return c.FromTar(v)
		})

	default:
		return ErrUndefinedFormat
	}
}

func (c *Cache) FromDir(dir string) error {
	if v, err := filepath.Abs(dir); err == nil {
		dir = v
	} else {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close() //nolint:errcheck

	return fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if strings.HasSuffix(name, FileSuffix) {
			return nil
		}

		b, err := root.ReadFile(name)
		if err != nil {
			return err
		}
		c.Set("/"+name, b)
		return nil
	})
}

func (c *Cache) ToFile(filename string) error {
	name := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(name, ".tar.gz"):
		return c.fileCreate(filename, func(w io.Writer) error {
			return c.ToTGZ(w)
		})

	case strings.HasSuffix(name, ".tar"):
		return c.fileCreate(filename, func(w io.Writer) error {
			return c.ToTar(w)
		})

	default:
		return ErrUndefinedFormat
	}
}
