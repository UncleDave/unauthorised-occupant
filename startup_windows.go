package main

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

const occupantRunKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const occupantRunValue = "An Unauthorised Occupant"

var (
	advapi32        = syscall.NewLazyDLL("advapi32.dll")
	regSetStartup   = win(advapi32, "RegSetValueExW")
	regClearStartup = win(advapi32, "RegDeleteValueW")
)

func startupRegistered() (bool, error) {
	var key syscall.Handle
	err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, wide(occupantRunKey), 0, syscall.KEY_QUERY_VALUE, &key)
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer syscall.RegCloseKey(key)
	var size uint32
	err = syscall.RegQueryValueEx(key, wide(occupantRunValue), nil, nil, nil, &size)
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return false, nil
	}
	return err == nil, err
}

func setStartup(on bool) error {
	var value []uint16
	if on {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		command, err := startupCommand(exe)
		if err != nil {
			return err
		}
		value, err = syscall.UTF16FromString(command)
		if err != nil {
			return err
		}
	}
	var key syscall.Handle
	err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, wide(occupantRunKey), 0, syscall.KEY_SET_VALUE, &key)
	if !on && errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return nil
	}
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(key)

	name := wide(occupantRunValue)
	if !on {
		code, _, _ := regClearStartup.Call(uintptr(key), uintptr(unsafe.Pointer(name)))
		if code == 0 || syscall.Errno(code) == syscall.ERROR_FILE_NOT_FOUND {
			return nil
		}
		return syscall.Errno(code)
	}
	code, _, _ := regSetStartup.Call(uintptr(key), uintptr(unsafe.Pointer(name)), 0, syscall.REG_SZ, uintptr(unsafe.Pointer(&value[0])), uintptr(len(value)*2))
	if code != 0 {
		return syscall.Errno(code)
	}
	return nil
}
