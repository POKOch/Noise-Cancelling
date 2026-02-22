package main

/*
#cgo CFLAGS: -Iinclude
#cgo LDFLAGS: -L. -lrnnoise-0
#include "rnnoise.h"
*/
import "C"
import "unsafe"

const FrameSize = 480

type DenoiseState struct {
	state *C.DenoiseState
}

func NewDenoiseState() *DenoiseState {
	return &DenoiseState{state: C.rnnoise_create(nil)}
}

func (d *DenoiseState) Destroy() {
	if d.state != nil {
		C.rnnoise_destroy(d.state)
		d.state = nil
	}
}

func (d *DenoiseState) ProcessFrame(frame []float32) float32 {
	cFrame := make([]C.float, FrameSize)
	for i, v := range frame {
		cFrame[i] = C.float(v)
	}
	ptr := (*C.float)(unsafe.Pointer(&cFrame[0]))
	vad := C.rnnoise_process_frame(d.state, ptr, ptr)
	for i := range frame {
		frame[i] = float32(cFrame[i])
	}
	return float32(vad)
}