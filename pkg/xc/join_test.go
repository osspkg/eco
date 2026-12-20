/*
 *  Copyright (c) 2024 Mikhail Knyazhev <markus621@yandex.ru>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package xc

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestUnit_Join(t *testing.T) {
	c, cancel := Join(context.Background(), context.Background())
	if c == nil {
		t.Fatalf("xc.Join returned nil")
	}

	select {
	case <-c.Done():
		t.Fatalf("<-c.Done() == it should block")
	default:
	}

	if _, ok := c.Deadline(); ok {
		t.Fatalf("c.Deadline() == should not has deadline")
	}

	cancel()
	select {
	case <-c.Done():
	case <-time.After(time.Second):
		t.Fatalf("<-c.Done() it shouldn't block")
	}

	if err := c.Err(); err != context.Canceled {
		t.Fatalf("c.Err() = %v want %v", err, context.Canceled)
	}

	if got, want := fmt.Sprint(c), "xc.Join"; got != want {
		t.Fatalf("xc.Join() = %q want %q", got, want)
	}
}

func TestUnit_JoinTimeout(t *testing.T) {
	ct, cancelTimeout := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancelTimeout()

	c, cancel := Join(context.Background(), context.Background(), ct)
	defer cancel()
	if c == nil {
		t.Fatalf("xc.Join returned nil")
	}

	select {
	case <-c.Done():
		t.Fatalf("<-c.Done() == it should block")
	default:
	}

	if _, ok := c.Deadline(); !ok {
		t.Fatalf("c.Deadline() == should has deadline")
	}

	select {
	case <-c.Done():
	case <-time.After(time.Second):
		t.Fatalf("<-c.Done() it shouldn't block")
	}

	if err := c.Err(); err != context.DeadlineExceeded {
		t.Fatalf("c.Err() = %v want %v", err, context.DeadlineExceeded)
	}

	if got, want := fmt.Sprint(c), "xc.Join"; got != want {
		t.Fatalf("xc.Join() = %q want %q", got, want)
	}
}

func TestUnit_JoinValue(t *testing.T) {
	c, cncl := Join(
		Set(context.TODO(), "a", 123),
		Set(context.TODO(), "b", 321),
	)
	defer cncl()
	if c == nil {
		t.Fatalf("xc.Join returned nil")
	}

	if v, ok := Get[string, int](c, "a"); !ok || v != 123 {
		t.Fatalf("<-c.Value() should have value")
	}
	if v, ok := Get[string, int](c, "b"); !ok || v != 321 {
		t.Fatalf("<-c.Value() should have value")
	}
	if _, ok := Get[string, int](c, "c"); ok {
		t.Fatalf("<-c.Value() should have not value")
	}
	if _, ok := Get[string, string](c, "a"); ok {
		t.Fatalf("<-c.Value() should have not value")
	}
}

func TestUnit_JoinNilAndPreCanceled(t *testing.T) {
	p, cancelParent := context.WithCancel(context.Background())
	cancelParent()

	c, cancel := Join(nil, p)
	defer cancel()

	select {
	case <-c.Done():
	default:
		t.Fatalf("<-c.Done() it shouldn't block")
	}

	if err := c.Err(); err != context.Canceled {
		t.Fatalf("c.Err() = %v want %v", err, context.Canceled)
	}
}
