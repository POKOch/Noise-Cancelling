package main

import (
	"os"

	"golang.org/x/sys/windows/registry"
)

const (
	registryPath = `Software\Microsoft\Windows\CurrentVersion\Run`
	appName      = "NoiseSuppressor"
)

func IsAutoStartEnabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, registryPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()

	_, _, err = key.GetStringValue(appName)
	return err == nil
}

func SetAutoStart(enable bool) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, registryPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	if enable {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		return key.SetStringValue(appName, `"`+exe+`"`)
	}

	_ = key.DeleteValue(appName)
	return nil
}