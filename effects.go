package main

import (
	"math"
	"sync"
)

// ─── Noise Gate ───

type NoiseGate struct {
	threshold float64
	attack    float64
	release   float64
	envelope  float64
	enabled   bool
}

func NewNoiseGate() *NoiseGate {
	return &NoiseGate{
		threshold: 0.01,
		attack:    0.1,
		release:   0.05,
		enabled:   false,
	}
}

func (ng *NoiseGate) Process(samples []float32) {
	if !ng.enabled {
		return
	}
	for i, s := range samples {
		level := math.Abs(float64(s))
		if level > ng.envelope {
			ng.envelope += ng.attack * (level - ng.envelope)
		} else {
			ng.envelope += ng.release * (level - ng.envelope)
		}
		if ng.envelope < ng.threshold {
			samples[i] = 0
		}
	}
}

// ─── VAD Gate ───

type VADGate struct {
	threshold     float32
	gracePeriodMs int
	retroactiveMs int
	enabled       bool

	graceFrames int
	retroFrames int
	holdCount   int
	open        bool
	fadeGain    float64

	retroBuf   [][]float32
	retroHead  int
	retroFull  bool
	justOpened bool
}

func NewVADGate() *VADGate {
	vg := &VADGate{
		threshold:     0.5,
		gracePeriodMs: 300,
		retroactiveMs: 200,
		enabled:       false,
	}
	vg.recalcFrames()
	return vg
}

func (vg *VADGate) recalcFrames() {
	vg.graceFrames = vg.gracePeriodMs / 10
	if vg.graceFrames < 1 {
		vg.graceFrames = 1
	}
	vg.retroFrames = vg.retroactiveMs / 10
	if vg.retroFrames < 0 {
		vg.retroFrames = 0
	}
	if vg.retroFrames > 0 {
		vg.retroBuf = make([][]float32, vg.retroFrames)
		vg.retroHead = 0
		vg.retroFull = false
	} else {
		vg.retroBuf = nil
	}
}

func (vg *VADGate) SetThreshold(v float32) {
	vg.threshold = v
}

func (vg *VADGate) SetGracePeriod(ms int) {
	vg.gracePeriodMs = ms
	vg.recalcFrames()
}

func (vg *VADGate) SetRetroactive(ms int) {
	vg.retroactiveMs = ms
	vg.recalcFrames()
}

func (vg *VADGate) Update(vadLevel float32) {
	wasOpen := vg.open
	if vadLevel >= vg.threshold {
		vg.open = true
		vg.holdCount = vg.graceFrames
	} else if vg.holdCount > 0 {
		vg.holdCount--
	} else {
		vg.open = false
	}
	vg.justOpened = !wasOpen && vg.open
}

func (vg *VADGate) GetRetroFrames() [][]float32 {
	if !vg.justOpened || vg.retroBuf == nil {
		return nil
	}
	vg.justOpened = false
	var frames [][]float32
	if vg.retroFull {
		for i := 0; i < vg.retroFrames; i++ {
			idx := (vg.retroHead + i) % vg.retroFrames
			if vg.retroBuf[idx] != nil {
				frameCopy := make([]float32, len(vg.retroBuf[idx]))
				copy(frameCopy, vg.retroBuf[idx])
				frames = append(frames, frameCopy)
			}
		}
	} else {
		for i := 0; i < vg.retroHead; i++ {
			if vg.retroBuf[i] != nil {
				frameCopy := make([]float32, len(vg.retroBuf[i]))
				copy(frameCopy, vg.retroBuf[i])
				frames = append(frames, frameCopy)
			}
		}
	}
	return frames
}

func (vg *VADGate) SaveToRetro(frame []float32) {
	if vg.retroBuf == nil || vg.retroFrames == 0 {
		return
	}
	frameCopy := make([]float32, len(frame))
	copy(frameCopy, frame)
	vg.retroBuf[vg.retroHead] = frameCopy
	vg.retroHead = (vg.retroHead + 1) % vg.retroFrames
	if vg.retroHead == 0 {
		vg.retroFull = true
	}
}

func (vg *VADGate) Process(samples []float32) {
	if !vg.enabled {
		return
	}
	if !vg.open {
		vg.SaveToRetro(samples)
		for i := range samples {
			vg.fadeGain += 0.05 * (0.0 - vg.fadeGain)
			samples[i] = float32(float64(samples[i]) * vg.fadeGain)
		}
		return
	}
	for i := range samples {
		vg.fadeGain += 0.05 * (1.0 - vg.fadeGain)
		samples[i] = float32(float64(samples[i]) * vg.fadeGain)
	}
}

// ─── AGC ───

type AGC struct {
	targetLevel  float64
	currentGain  float64
	attackSpeed  float64
	releaseSpeed float64
	maxGain      float64
	minGain      float64
	enabled      bool
}

func NewAGC() *AGC {
	return &AGC{
		targetLevel:  0.3,
		currentGain:  1.0,
		attackSpeed:  0.001,
		releaseSpeed: 0.0001,
		maxGain:      5.0,
		minGain:      0.1,
		enabled:      false,
	}
}

func (a *AGC) Process(samples []float32) {
	if !a.enabled {
		return
	}
	var sum float64
	for _, s := range samples {
		sum += float64(s) * float64(s)
	}
	rms := math.Sqrt(sum / float64(len(samples)))
	if rms < 0.0001 {
		return
	}
	desiredGain := a.targetLevel / rms
	if desiredGain < a.currentGain {
		a.currentGain += a.attackSpeed * (desiredGain - a.currentGain)
	} else {
		a.currentGain += a.releaseSpeed * (desiredGain - a.currentGain)
	}
	a.currentGain = math.Max(a.minGain, math.Min(a.maxGain, a.currentGain))
	for i, s := range samples {
		v := float64(s) * a.currentGain
		samples[i] = float32(math.Max(-1, math.Min(1, v)))
	}
}

// ─── Compressor ───

type Compressor struct {
	threshold  float64
	ratio      float64
	attack     float64
	release    float64
	envelope   float64
	makeupGain float64
	enabled    bool
}

func NewCompressor() *Compressor {
	return &Compressor{
		threshold:  0.3,
		ratio:      4.0,
		attack:     0.01,
		release:    0.005,
		makeupGain: 1.5,
		enabled:    false,
	}
}

func (c *Compressor) Process(samples []float32) {
	if !c.enabled {
		return
	}
	for i, s := range samples {
		level := math.Abs(float64(s))
		if level > c.envelope {
			c.envelope += c.attack * (level - c.envelope)
		} else {
			c.envelope += c.release * (level - c.envelope)
		}
		gain := 1.0
		if c.envelope > c.threshold {
			overDB := 20 * math.Log10(c.envelope/c.threshold)
			compressedDB := overDB / c.ratio
			gain = math.Pow(10, (compressedDB-overDB)/20)
		}
		v := float64(s) * gain * c.makeupGain
		samples[i] = float32(math.Max(-1, math.Min(1, v)))
	}
}

// ─── High-Pass Filter ───

type HighPassFilter struct {
	cutoff  float64
	prevIn  float64
	prevOut float64
	alpha   float64
	enabled bool
}

func NewHighPassFilter(sampleRate float64) *HighPassFilter {
	hpf := &HighPassFilter{cutoff: 80, enabled: false}
	hpf.calcAlpha(sampleRate)
	return hpf
}

func (h *HighPassFilter) calcAlpha(sampleRate float64) {
	rc := 1.0 / (2.0 * math.Pi * h.cutoff)
	dt := 1.0 / sampleRate
	h.alpha = rc / (rc + dt)
}

func (h *HighPassFilter) SetCutoff(freq, sampleRate float64) {
	h.cutoff = freq
	h.calcAlpha(sampleRate)
}

func (h *HighPassFilter) Process(samples []float32) {
	if !h.enabled {
		return
	}
	for i, s := range samples {
		in := float64(s)
		out := h.alpha * (h.prevOut + in - h.prevIn)
		h.prevIn = in
		h.prevOut = out
		samples[i] = float32(out)
	}
}

// ─── De-esser ───

type DeEsser struct {
	threshold  float64
	ratio      float64
	prevSample float64
	envelope   float64
	enabled    bool
}

func NewDeEsser() *DeEsser {
	return &DeEsser{
		threshold: 0.15,
		ratio:     3.0,
		enabled:   false,
	}
}

func (d *DeEsser) Process(samples []float32) {
	if !d.enabled {
		return
	}
	for i, s := range samples {
		highFreqEnergy := math.Abs(float64(s) - d.prevSample)
		d.prevSample = float64(s)
		if highFreqEnergy > d.envelope {
			d.envelope += 0.05 * (highFreqEnergy - d.envelope)
		} else {
			d.envelope += 0.01 * (highFreqEnergy - d.envelope)
		}
		if d.envelope > d.threshold {
			reduction := 1.0 - (d.envelope-d.threshold)*d.ratio
			if reduction < 0.2 {
				reduction = 0.2
			}
			samples[i] = float32(float64(s) * reduction)
		}
	}
}

// ─── Spectral Subtraction ───

type SpectralSubtraction struct {
	mu          sync.Mutex
	noiseFloor  []float64
	alpha       float64
	beta        float64
	bins        int
	enabled     bool
	adapted     bool
	frameCount  int
	adaptFrames int
}

func NewSpectralSubtraction() *SpectralSubtraction {
	return &SpectralSubtraction{
		noiseFloor:  make([]float64, FrameSize),
		alpha:       0.02,
		beta:        1.5,
		bins:        FrameSize,
		enabled:     true,
		adaptFrames: 50,
	}
}

func (ss *SpectralSubtraction) Process(samples []float32, vadLevel float32) {
	if !ss.enabled {
		return
	}
	ss.mu.Lock()
	defer ss.mu.Unlock()

	if vadLevel < 0.3 {
		for i := 0; i < len(samples) && i < ss.bins; i++ {
			level := math.Abs(float64(samples[i]))
			if ss.frameCount < ss.adaptFrames {
				ss.noiseFloor[i] += 0.1 * (level - ss.noiseFloor[i])
			} else {
				ss.noiseFloor[i] += ss.alpha * (level - ss.noiseFloor[i])
			}
		}
		ss.frameCount++
		ss.adapted = ss.frameCount >= ss.adaptFrames
	}

	if !ss.adapted {
		return
	}

	for i := 0; i < len(samples) && i < ss.bins; i++ {
		level := float64(samples[i])
		sign := 1.0
		if level < 0 {
			sign = -1.0
		}
		cleaned := math.Abs(level) - ss.beta*ss.noiseFloor[i]
		if cleaned < 0 {
			cleaned = 0
		}
		samples[i] = float32(sign * cleaned)
	}
}

// ─── Wiener Filter ───

type WienerFilter struct {
	noiseEstimate []float64
	alpha         float64
	minGain       float64
	enabled       bool
	adapted       bool
	frameCount    int
}

func NewWienerFilter() *WienerFilter {
	return &WienerFilter{
		noiseEstimate: make([]float64, FrameSize),
		alpha:         0.03,
		minGain:       0.05,
		enabled:       true,
	}
}

func (wf *WienerFilter) Process(samples []float32, vadLevel float32) {
	if !wf.enabled {
		return
	}
	if vadLevel < 0.2 {
		for i := range samples {
			if i < len(wf.noiseEstimate) {
				power := float64(samples[i]) * float64(samples[i])
				wf.noiseEstimate[i] += wf.alpha * (power - wf.noiseEstimate[i])
			}
		}
		wf.frameCount++
		if wf.frameCount > 30 {
			wf.adapted = true
		}
	}
	if !wf.adapted {
		return
	}
	for i := range samples {
		if i < len(wf.noiseEstimate) {
			signalPower := float64(samples[i]) * float64(samples[i])
			if signalPower < 1e-10 {
				continue
			}
			gain := 1.0 - wf.noiseEstimate[i]/signalPower
			gain = math.Max(wf.minGain, math.Min(1.0, gain))
			samples[i] = float32(float64(samples[i]) * gain)
		}
	}
}

// ─── Temporal Smoothing ───

type TemporalSmoothing struct {
	prevFrame   []float32
	smoothAlpha float64
	enabled     bool
}

func NewTemporalSmoothing() *TemporalSmoothing {
	return &TemporalSmoothing{
		prevFrame:   make([]float32, FrameSize),
		smoothAlpha: 0.7,
		enabled:     true,
	}
}

func (ts *TemporalSmoothing) Process(samples []float32) {
	if !ts.enabled {
		return
	}
	for i := range samples {
		if i < len(ts.prevFrame) {
			smoothed := float32(ts.smoothAlpha)*samples[i] +
				float32(1.0-ts.smoothAlpha)*ts.prevFrame[i]
			ts.prevFrame[i] = samples[i]
			samples[i] = smoothed
		}
	}
}

// ─── Comfort Noise ───

type ComfortNoise struct {
	level   float64
	lfsr    uint32
	enabled bool
}

func NewComfortNoise() *ComfortNoise {
	return &ComfortNoise{
		level:   0.0003,
		lfsr:    0xACE1,
		enabled: true,
	}
}

func (cn *ComfortNoise) nextNoise() float64 {
	bit := ((cn.lfsr >> 0) ^ (cn.lfsr >> 2) ^
		(cn.lfsr >> 3) ^ (cn.lfsr >> 5)) & 1
	cn.lfsr = (cn.lfsr >> 1) | (bit << 15)
	return (float64(cn.lfsr)/32768.0 - 1.0) * cn.level
}

func (cn *ComfortNoise) Process(samples []float32, vadLevel float32) {
	if !cn.enabled {
		return
	}
	if vadLevel < 0.3 {
		for i := range samples {
			if math.Abs(float64(samples[i])) < cn.level*2 {
				samples[i] = float32(cn.nextNoise())
			}
		}
	}
}

// ─── Soft Transition ───

type SoftTransition struct {
	currentGain float64
	targetGain  float64
	attackRate  float64
	releaseRate float64
	enabled     bool
}

func NewSoftTransition() *SoftTransition {
	return &SoftTransition{
		currentGain: 1.0,
		targetGain:  1.0,
		attackRate:  0.15,
		releaseRate: 0.03,
		enabled:     true,
	}
}

func (st *SoftTransition) Process(samples []float32, vadLevel float32) {
	if !st.enabled {
		return
	}
	if vadLevel > 0.5 {
		st.targetGain = 1.0
	} else if vadLevel > 0.2 {
		st.targetGain = float64(vadLevel) * 2.0
	} else {
		st.targetGain = 0.0
	}
	for i := range samples {
		if st.currentGain < st.targetGain {
			st.currentGain += st.attackRate * (st.targetGain - st.currentGain)
		} else {
			st.currentGain += st.releaseRate * (st.targetGain - st.currentGain)
		}
		if st.currentGain < 0.001 {
			st.currentGain = 0
		}
		if st.currentGain > 1.0 {
			st.currentGain = 1.0
		}
		samples[i] = float32(float64(samples[i]) * st.currentGain)
	}
}

// ─── PostProcessor ───

type PostProcessor struct {
	SpectralSub  *SpectralSubtraction
	Wiener       *WienerFilter
	Temporal     *TemporalSmoothing
	SoftTrans    *SoftTransition
	ComfortNoise *ComfortNoise
	enabled      bool
}

func NewPostProcessor() *PostProcessor {
	return &PostProcessor{
		SpectralSub:  NewSpectralSubtraction(),
		Wiener:       NewWienerFilter(),
		Temporal:     NewTemporalSmoothing(),
		SoftTrans:    NewSoftTransition(),
		ComfortNoise: NewComfortNoise(),
		enabled:      true,
	}
}

func (pp *PostProcessor) Process(samples []float32, vadLevel float32) {
	if !pp.enabled {
		return
	}
	pp.SpectralSub.Process(samples, vadLevel)
	pp.Wiener.Process(samples, vadLevel)
	pp.Temporal.Process(samples)
	pp.SoftTrans.Process(samples, vadLevel)
	pp.ComfortNoise.Process(samples, vadLevel)
}

// ─── Цепочка эффектов ───

type EffectsChain struct {
	AEC        *AEC
	NoiseGate  *NoiseGate
	VADGate    *VADGate
	HighPass   *HighPassFilter
	DeEsser    *DeEsser
	Compressor *Compressor
	AGC        *AGC
	PostProc   *PostProcessor
}

func NewEffectsChain() *EffectsChain {
	return &EffectsChain{
		AEC:        NewAEC(4800),
		NoiseGate:  NewNoiseGate(),
		VADGate:    NewVADGate(),
		HighPass:   NewHighPassFilter(48000),
		DeEsser:    NewDeEsser(),
		Compressor: NewCompressor(),
		AGC:        NewAGC(),
		PostProc:   NewPostProcessor(),
	}
}

func (ec *EffectsChain) Process(samples []float32, vadLevel float32) [][]float32 {
	ec.AEC.Process(samples)
	ec.HighPass.Process(samples)
	ec.PostProc.Process(samples, vadLevel)
	ec.NoiseGate.Process(samples)

	ec.VADGate.Update(vadLevel)
	retroFrames := ec.VADGate.GetRetroFrames()
	ec.VADGate.Process(samples)

	ec.DeEsser.Process(samples)
	ec.Compressor.Process(samples)
	ec.AGC.Process(samples)

	if retroFrames != nil {
		for _, rf := range retroFrames {
			ec.DeEsser.Process(rf)
			ec.Compressor.Process(rf)
			ec.AGC.Process(rf)
		}
	}

	return retroFrames
}