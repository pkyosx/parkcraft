package main

import (
	"os"
	"syscall"
	"unsafe"
)

// levels is one more than elsewhere: Git Bash often puts another shell in between.
const levels = 3

// parents keeps a handle on the programs above this one. Windows gives nobody a new
// parent, but it tells when a program that is held has ended.
func parents() func() bool {
	above := map[uint32]uint32{}
	if all, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0); err == nil {
		entry := syscall.ProcessEntry32{Size: uint32(unsafe.Sizeof(syscall.ProcessEntry32{}))}
		for err = syscall.Process32First(all, &entry); err == nil; err = syscall.Process32Next(all, &entry) {
			above[entry.ProcessID] = entry.ParentProcessID
		}
		_ = syscall.CloseHandle(all)
	}
	var held []syscall.Handle
	child := uint32(os.Getpid())
	begun, known := beginOf(child)
	for range levels {
		parent := above[child]
		if parent == 0 {
			break
		}
		handle, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, parent)
		if err != nil {
			break
		}
		// A number is used again: whoever began later than its child is not the parent.
		first, ok := beginOf(parent)
		if !known || !ok || first > begun {
			_ = syscall.CloseHandle(handle)
			break
		}
		held, child, begun = append(held, handle), parent, first
	}
	return func() bool {
		for _, handle := range held {
			if event, err := syscall.WaitForSingleObject(handle, 0); err == nil && event == syscall.WAIT_OBJECT_0 {
				return false
			}
		}
		return true
	}
}

func beginOf(process uint32) (begun int64, ok bool) {
	const limitedInformation = 0x1000
	handle, err := syscall.OpenProcess(limitedInformation, false, process)
	if err != nil {
		return 0, false
	}
	defer syscall.CloseHandle(handle)
	var created, ended, kernel, user syscall.Filetime
	if err := syscall.GetProcessTimes(handle, &created, &ended, &kernel, &user); err != nil {
		return 0, false
	}
	return created.Nanoseconds(), true
}
