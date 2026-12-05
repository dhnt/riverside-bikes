//go:build windows

package main

import "syscall"

// detachedAttr returns empty attributes on Windows, which has no Setsid.
func detachedAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{}
}
