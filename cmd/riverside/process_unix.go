//go:build !windows

package main

import "syscall"

// detachedAttr starts the server in its own session so it survives the
// launcher exiting. Setsid is Unix-only; see process_windows.go.
func detachedAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}
