//go:build !windows

/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package console

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"go.osspkg.com/errors"
)

func sttyArgs(args ...string) []string {
	flag := "-F"
	switch runtime.GOOS {
	case "darwin", "freebsd", "openbsd", "netbsd", "dragonfly":
		flag = "-f"
	}
	return append([]string{flag, "/dev/tty"}, args...)
}

func stty(args ...string) error {
	return exec.Command("stty", sttyArgs(args...)...).Run()
}

func disableInputBuffering() error {
	fmt.Print(cursorHide)
	err := errors.Wrap(
		stty("cbreak", "min", "1"),
		stty("-echo"),
	)
	if err != nil {
		_ = stty("echo")
		fmt.Print(cursorShow)
		return err
	}
	return nil
}

func enableInputBuffering() error {
	err := stty("echo")
	fmt.Print(cursorShow)
	return err
}

func getTerminalWidth() (int, int) {
	cmd := exec.Command("stty", sttyArgs("size")...)
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return 80, 24 // fallback
	}
	parts := strings.Fields(string(out))
	if len(parts) < 2 {
		return 80, 24
	}
	h, errH := strconv.Atoi(parts[0])
	w, errW := strconv.Atoi(parts[1])
	if errH != nil || errW != nil || w <= 0 || h <= 0 {
		return 80, 24
	}
	return w, h
}
