package main

import (
	"strings"
	"sync"
	"time"
)

type DeviceMonitor struct {
	mu            sync.Mutex
	lastInputs    []string
	lastOutputs   []string
	onChange      func()
	stopCh        chan struct{}
	running       bool
	checkInterval time.Duration
}

func NewDeviceMonitor(onChange func()) *DeviceMonitor {
	return &DeviceMonitor{
		onChange:      onChange,
		stopCh:        make(chan struct{}),
		checkInterval: 2 * time.Second,
	}
}

func (dm *DeviceMonitor) Start() {
	dm.mu.Lock()
	if dm.running {
		dm.mu.Unlock()
		return
	}
	dm.running = true
	dm.mu.Unlock()

	// Начальный снимок устройств
	dm.snapshot()

	go dm.loop()
}

func (dm *DeviceMonitor) Stop() {
	dm.mu.Lock()
	if !dm.running {
		dm.mu.Unlock()
		return
	}
	dm.running = false
	dm.mu.Unlock()
	close(dm.stopCh)
}

func (dm *DeviceMonitor) snapshot() {
	inputs, outputs, err := GetDevices()
	if err != nil {
		return
	}

	dm.mu.Lock()
	dm.lastInputs = deviceNames(inputs)
	dm.lastOutputs = deviceNames(outputs)
	dm.mu.Unlock()
}

func (dm *DeviceMonitor) loop() {
	ticker := time.NewTicker(dm.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-dm.stopCh:
			return
		case <-ticker.C:
			dm.check()
		}
	}
}

func (dm *DeviceMonitor) check() {
	inputs, outputs, err := GetDevices()
	if err != nil {
		return
	}

	currentInputs := deviceNames(inputs)
	currentOutputs := deviceNames(outputs)

	dm.mu.Lock()
	changed := !sliceEqual(dm.lastInputs, currentInputs) ||
		!sliceEqual(dm.lastOutputs, currentOutputs)
	dm.lastInputs = currentInputs
	dm.lastOutputs = currentOutputs
	dm.mu.Unlock()

	if changed && dm.onChange != nil {
		dm.onChange()
	}
}

func deviceNames(devices []DeviceInfo) []string {
	names := make([]string, len(devices))
	for i, d := range devices {
		names[i] = d.Name
	}
	return names
}

func sliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Поиск устройства по имени (для переподключения)
func FindDeviceByName(devices []DeviceInfo, name string) int {
	// Точное совпадение
	for i, d := range devices {
		if d.Name == name {
			return i
		}
	}
	// Частичное совпадение
	for i, d := range devices {
		if strings.Contains(d.Name, name) || strings.Contains(name, d.Name) {
			return i
		}
	}
	return -1
}