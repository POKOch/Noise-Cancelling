package main

import (
	"github.com/gen2brain/malgo"
)

// LoopbackCapture — захватывает то что играет в колонках
type LoopbackCapture struct {
	ctx    *malgo.AllocatedContext
	device *malgo.Device
	aec    *AEC
}

func NewLoopbackCapture(aec *AEC) *LoopbackCapture {
	return &LoopbackCapture{aec: aec}
}

func (lc *LoopbackCapture) Start(playbackDeviceID malgo.DeviceID) error {
	lc.Stop()

	ctx, err := malgo.InitContext(
		[]malgo.Backend{malgo.BackendWasapi},
		malgo.ContextConfig{},
		nil,
	)
	if err != nil {
		return err
	}
	lc.ctx = ctx

	cfg := malgo.DefaultDeviceConfig(malgo.Loopback)
	cfg.Capture.Format = malgo.FormatF32
	cfg.Capture.Channels = 1
	cfg.Capture.DeviceID = playbackDeviceID.Pointer()
	cfg.SampleRate = 48000
	cfg.PeriodSizeInFrames = FrameSize

	cb := malgo.DeviceCallbacks{
		Data: func(out, in []byte, frames uint32) {
			// in = то что играет в колонках
			samples := bytesToFloat32(in)
			lc.aec.FeedReference(samples)
		},
	}

	dev, err := malgo.InitDevice(lc.ctx.Context, cfg, cb)
	if err != nil {
		return err
	}
	lc.device = dev

	return dev.Start()
}

func (lc *LoopbackCapture) Stop() {
	if lc.device != nil {
		lc.device.Stop()
		lc.device.Uninit()
		lc.device = nil
	}
	if lc.ctx != nil {
		lc.ctx.Free()
		lc.ctx = nil
	}
}