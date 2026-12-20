//go:build windows

/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package console

import (
	"fmt"
	"sync"
	"syscall"
	"unsafe"

	"go.osspkg.com/errors"
)

const (
	enableProcessedInput = 0x0001
	enableLineInput      = 0x0002
	enableEchoInput      = 0x0004
	enableVTProcessing   = 0x0004
	enableVTInput        = 0x0200
	stdOutputHandle      = -11
)

var (
	kernel32                   = syscall.NewLazyDLL("kernel32.dll")
	procSetConsoleMode         = kernel32.NewProc("SetConsoleMode")
	procGetConsoleScreenBuffer = kernel32.NewProc("GetConsoleScreenBufferInfo")

	terminalStateMu sync.Mutex
	inputMode       uint32
	outputMode      uint32
	hasInputMode    bool
	hasOutputMode   bool
)

type coord struct {
	X int16
	Y int16
}

type smallRect struct {
	Left   int16
	Top    int16
	Right  int16
	Bottom int16
}

type consoleScreenBufferInfo struct {
	Size              coord
	CursorPosition    coord
	Attributes        uint16
	Window            smallRect
	MaximumWindowSize coord
}

func setConsoleMode(handle syscall.Handle, mode uint32) error {
	r1, _, err := procSetConsoleMode.Call(uintptr(handle), uintptr(mode))
	if r1 == 0 {
		return err
	}
	return nil
}

func disableInputBuffering() error {
	fmt.Print(cursorHide)

	handle, err := syscall.GetStdHandle(syscall.STD_INPUT_HANDLE)
	if err != nil {
		fmt.Print(cursorShow)
		return errors.New(err.Error())
	}

	var mode uint32
	if err = syscall.GetConsoleMode(handle, &mode); err != nil {
		fmt.Print(cursorShow)
		return errors.New(err.Error())
	}

	terminalStateMu.Lock()
	inputMode = mode
	hasInputMode = true
	terminalStateMu.Unlock()

	raw := mode &^ (enableProcessedInput | enableLineInput | enableEchoInput)
	raw |= enableVTInput

	if err = setConsoleMode(handle, raw); err != nil {
		// Older consoles may not support virtual terminal input.
		if err = setConsoleMode(handle, mode&^(enableProcessedInput|enableLineInput|enableEchoInput)); err != nil {
			fmt.Print(cursorShow)
			return errors.New(err.Error())
		}
	}

	if outHandle, outErr := syscall.GetStdHandle(stdOutputHandle); outErr == nil {
		var outMode uint32
		if syscall.GetConsoleMode(outHandle, &outMode) == nil {
			terminalStateMu.Lock()
			outputMode = outMode
			hasOutputMode = true
			terminalStateMu.Unlock()
			_ = setConsoleMode(outHandle, outMode|enableVTProcessing)
		}
	}

	return nil
}

func enableInputBuffering() error {
	terminalStateMu.Lock()
	savedInput, restoreInput := inputMode, hasInputMode
	savedOutput, restoreOutput := outputMode, hasOutputMode
	hasInputMode = false
	hasOutputMode = false
	terminalStateMu.Unlock()

	var firstErr error
	if restoreInput {
		if handle, err := syscall.GetStdHandle(syscall.STD_INPUT_HANDLE); err == nil {
			if err := setConsoleMode(handle, savedInput); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	if restoreOutput {
		if handle, err := syscall.GetStdHandle(stdOutputHandle); err == nil {
			if err := setConsoleMode(handle, savedOutput); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}

	fmt.Print(cursorShow)
	if firstErr != nil {
		return errors.New(firstErr.Error())
	}
	return nil
}

func getTerminalWidth() (int, int) {
	handle, err := syscall.GetStdHandle(stdOutputHandle)
	if err != nil {
		return 80, 24
	}

	var info consoleScreenBufferInfo
	r1, _, _ := procGetConsoleScreenBuffer.Call(uintptr(handle), uintptr(unsafe.Pointer(&info)))
	if r1 == 0 {
		return 80, 24
	}

	w := int(info.Window.Right-info.Window.Left) + 1
	h := int(info.Window.Bottom-info.Window.Top) + 1
	if w <= 0 || h <= 0 {
		return 80, 24
	}
	return w, h
}
