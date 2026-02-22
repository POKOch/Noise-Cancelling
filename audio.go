package main

import (
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/gen2brain/malgo"
)

type AudioEngine struct {
	mu         sync.RWMutex
	denoiser   *DenoiseState
	effects    *EffectsChain
	ctx        *malgo.AllocatedContext
	capDevice  *malgo.Device
	playDevice *malgo.Device
	loopback   *LoopbackCapture
	enabled    bool
	gain       float64
	vadLevel   float32
	running    bool
	ringBuf    *RingBuffer

	lastInputName  string
	lastOutputName string
	lastInputID    malgo.DeviceID
	lastOutputID   malgo.DeviceID
	autoRestart    bool
	monitor        *DeviceMonitor
	onStatusChange func(string)
}

type RingBuffer struct {
	mu   sync.Mutex
	data []float32
	size int
}

func NewRingBuffer(size int) *RingBuffer {
	return &RingBuffer{data: make([]float32, 0, size), size: size}
}

func (r *RingBuffer) Write(samples []float32) {
	r.mu.Lock()
	r.data = append(r.data, samples...)
	if len(r.data) > r.size {
		r.data = r.data[len(r.data)-r.size:]
	}
	r.mu.Unlock()
}

func (r *RingBuffer) Read(n int) []float32 {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.data) < n {
		return make([]float32, n)
	}
	out := make([]float32, n)
	copy(out, r.data[:n])
	r.data = r.data[n:]
	return out
}

func NewAudioEngine() *AudioEngine {
	ae := &AudioEngine{
		denoiser:    NewDenoiseState(),
		effects:     NewEffectsChain(),
		enabled:     true,
		gain:        1.0,
		ringBuf:     NewRingBuffer(48000),
		autoRestart: true,
	}

	ae.loopback = NewLoopbackCapture(ae.effects.AEC)

	ae.monitor = NewDeviceMonitor(func() {
		ae.onDeviceChange()
	})
	ae.monitor.Start()

	return ae
}

func (a *AudioEngine) SetEnabled(v bool) {
	a.mu.Lock()
	a.enabled = v
	a.mu.Unlock()
}

func (a *AudioEngine) IsEnabled() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.enabled
}

func (a *AudioEngine) SetGain(v float64) {
	a.mu.Lock()
	a.gain = v
	a.mu.Unlock()
}

func (a *AudioEngine) GetVadLevel() float32 {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.vadLevel
}

func (a *AudioEngine) IsRunning() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.running
}

func (a *AudioEngine) SetAutoRestart(v bool) {
	a.mu.Lock()
	a.autoRestart = v
	a.mu.Unlock()
}

func (a *AudioEngine) SetStatusCallback(cb func(string)) {
	a.mu.Lock()
	a.onStatusChange = cb
	a.mu.Unlock()
}

func (a *AudioEngine) setStatus(msg string) {
	a.mu.RLock()
	cb := a.onStatusChange
	a.mu.RUnlock()
	if cb != nil {
		cb(msg)
	}
}

func (a *AudioEngine) onDeviceChange() {
	a.mu.RLock()
	wasRunning := a.running
	autoRestart := a.autoRestart
	inputName := a.lastInputName
	outputName := a.lastOutputName
	a.mu.RUnlock()

	if !wasRunning || !autoRestart {
		return
	}

	a.setStatus("🔄 Переподключение...")

	time.Sleep(1 * time.Second)

	inputs, outputs, err := GetDevices()
	if err != nil {
		a.setStatus(fmt.Sprintf("❌ %v", err))
		return
	}

	inputIdx := FindDeviceByName(inputs, inputName)
	outputIdx := FindDeviceByName(outputs, outputName)

	if inputIdx < 0 {
		a.setStatus(fmt.Sprintf("❌ '%s' not found", inputName))
		a.Stop()
		return
	}
	if outputIdx < 0 {
		a.setStatus(fmt.Sprintf("❌ '%s' not found", outputName))
		a.Stop()
		return
	}

	a.Stop()
	time.Sleep(500 * time.Millisecond)

	err = a.Start(inputs[inputIdx].ID, outputs[outputIdx].ID)
	if err != nil {
		a.setStatus(fmt.Sprintf("❌ %v", err))
	} else {
		a.setStatus("✅ Reconnected!")
	}
}

type DeviceInfo struct {
	Name string
	ID   malgo.DeviceID
}

func GetDevices() (inputs []DeviceInfo, outputs []DeviceInfo, err error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, nil, err
	}
	defer ctx.Free()

	caps, err := ctx.Devices(malgo.Capture)
	if err != nil {
		return nil, nil, err
	}
	for _, d := range caps {
		inputs = append(inputs, DeviceInfo{Name: d.Name(), ID: d.ID})
	}

	plays, err := ctx.Devices(malgo.Playback)
	if err != nil {
		return nil, nil, err
	}
	for _, d := range plays {
		outputs = append(outputs, DeviceInfo{Name: d.Name(), ID: d.ID})
	}
	return
}

func FindVBCable(devices []DeviceInfo) int {
	for i, d := range devices {
		if containsIgnoreCase(d.Name, "CABLE") ||
			containsIgnoreCase(d.Name, "VB-Audio") {
			return i
		}
	}
	return -1
}

func containsIgnoreCase(s, substr string) bool {
	s = toLower(s)
	substr = toLower(substr)
	return len(s) >= len(substr) && findSubstring(s, substr)
}

func toLower(s string) string {
	b := make([]byte, len(s))
	for i := range s {
		if s[i] >= 'A' && s[i] <= 'Z' {
			b[i] = s[i] + 32
		} else {
			b[i] = s[i]
		}
	}
	return string(b)
}

func findSubstring(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func applyGain(frame []float32, gain float64) {
	for i := range frame {
		s := math.Max(-1, math.Min(1, float64(frame[i])*gain))
		frame[i] = float32(s)
	}
}

func (a *AudioEngine) Start(inputID, outputID malgo.DeviceID) error {
	a.Stop()

	inputs, outputs, _ := GetDevices()
	for _, d := range inputs {
		if d.ID == inputID {
			a.mu.Lock()
			a.lastInputName = d.Name
			a.lastInputID = d.ID
			a.mu.Unlock()
			break
		}
	}
	for _, d := range outputs {
		if d.ID == outputID {
			a.mu.Lock()
			a.lastOutputName = d.Name
			a.lastOutputID = d.ID
			a.mu.Unlock()
			break
		}
	}

	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return err
	}
	a.ctx = ctx

	// === ЗАХВАТ ===
	capCfg := malgo.DefaultDeviceConfig(malgo.Capture)
	capCfg.Capture.Format = malgo.FormatF32
	capCfg.Capture.Channels = 1
	capCfg.Capture.DeviceID = inputID.Pointer()
	capCfg.SampleRate = 48000
	capCfg.PeriodSizeInFrames = FrameSize

	denoiseBuf := make([]float32, 0, FrameSize*4)

	capCb := malgo.DeviceCallbacks{
		Data: func(out, in []byte, frames uint32) {
			a.mu.RLock()
			enabled := a.enabled
			gain := a.gain
			a.mu.RUnlock()

			samples := bytesToFloat32(in)
			denoiseBuf = append(denoiseBuf, samples...)

			for len(denoiseBuf) >= FrameSize {
				frame := make([]float32, FrameSize)
				copy(frame, denoiseBuf[:FrameSize])
				denoiseBuf = denoiseBuf[FrameSize:]

				var vad float32

				// RNNoise
				if enabled {
					for i := range frame {
						frame[i] *= 32767
					}
					vad = a.denoiser.ProcessFrame(frame)
					a.mu.Lock()
					a.vadLevel = vad
					a.mu.Unlock()
					for i := range frame {
						frame[i] /= 32767
					}
				}

				// Эффекты (возвращает retroactive фреймы)
				retroFrames := a.effects.Process(frame, vad)

				// Записываем retroactive фреймы ПЕРЕД текущим
				if retroFrames != nil {
					for _, rf := range retroFrames {
						applyGain(rf, gain)
						a.ringBuf.Write(rf)
					}
				}

				// Записываем текущий фрейм
				applyGain(frame, gain)
				a.ringBuf.Write(frame)
			}
		},
	}

	capDev, err := malgo.InitDevice(a.ctx.Context, capCfg, capCb)
	if err != nil {
		return err
	}
	a.capDevice = capDev

	// === ВЫВОД ===
	playCfg := malgo.DefaultDeviceConfig(malgo.Playback)
	playCfg.Playback.Format = malgo.FormatF32
	playCfg.Playback.Channels = 1
	playCfg.Playback.DeviceID = outputID.Pointer()
	playCfg.SampleRate = 48000
	playCfg.PeriodSizeInFrames = FrameSize

	playCb := malgo.DeviceCallbacks{
		Data: func(out, in []byte, frames uint32) {
			samples := a.ringBuf.Read(int(frames))
			copy(out, float32ToBytes(samples))
		},
	}

	playDev, err := malgo.InitDevice(a.ctx.Context, playCfg, playCb)
	if err != nil {
		capDev.Uninit()
		return err
	}
	a.playDevice = playDev

	if err := capDev.Start(); err != nil {
		return err
	}
	if err := playDev.Start(); err != nil {
		capDev.Stop()
		return err
	}

	if a.effects.AEC.enabled {
		a.startLoopback()
	}

	a.mu.Lock()
	a.running = true
	a.mu.Unlock()

	return nil
}

func (a *AudioEngine) startLoopback() {
	_, outputs, err := GetDevices()
	if err != nil {
		return
	}
	for _, d := range outputs {
		if containsIgnoreCase(d.Name, "CABLE") ||
			containsIgnoreCase(d.Name, "VB-Audio") {
			continue
		}
		_ = a.loopback.Start(d.ID)
		return
	}
}

func (a *AudioEngine) Stop() {
	if a.loopback != nil {
		a.loopback.Stop()
	}
	if a.capDevice != nil {
		a.capDevice.Stop()
		a.capDevice.Uninit()
		a.capDevice = nil
	}
	if a.playDevice != nil {
		a.playDevice.Stop()
		a.playDevice.Uninit()
		a.playDevice = nil
	}
	if a.ctx != nil {
		a.ctx.Free()
		a.ctx = nil
	}
	a.mu.Lock()
	a.running = false
	a.mu.Unlock()
}

func (a *AudioEngine) Destroy() {
	if a.monitor != nil {
		a.monitor.Stop()
	}
	a.Stop()
	if a.denoiser != nil {
		a.denoiser.Destroy()
	}
}

func bytesToFloat32(b []byte) []float32 {
	s := make([]float32, len(b)/4)
	for i := range s {
		bits := uint32(b[i*4]) | uint32(b[i*4+1])<<8 |
			uint32(b[i*4+2])<<16 | uint32(b[i*4+3])<<24
		s[i] = math.Float32frombits(bits)
	}
	return s
}

func float32ToBytes(s []float32) []byte {
	b := make([]byte, len(s)*4)
	for i, v := range s {
		bits := math.Float32bits(v)
		b[i*4] = byte(bits)
		b[i*4+1] = byte(bits >> 8)
		b[i*4+2] = byte(bits >> 16)
		b[i*4+3] = byte(bits >> 24)
	}
	return b
}