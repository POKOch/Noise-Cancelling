package main

import (
	"math"
	"sync"
)

// AEC — Acoustic Echo Cancellation
// Используем NLMS (Normalized Least Mean Squares) адаптивный фильтр
type AEC struct {
	mu         sync.Mutex
	filterLen  int       // длина фильтра (в сэмплах)
	weights    []float64 // коэффициенты адаптивного фильтра
	refBuffer  []float64 // буфер reference сигнала (колонки)
	stepSize   float64   // скорость адаптации (0.01 - 1.0)
	enabled    bool
	refReady   bool

	// Статистика
	echoLevel float64
}

func NewAEC(filterLen int) *AEC {
	return &AEC{
		filterLen: filterLen,
		weights:   make([]float64, filterLen),
		refBuffer: make([]float64, filterLen),
		stepSize:  0.3,
		enabled:   false,
	}
}

// FeedReference — подаёт reference сигнал (то что играет в колонках)
func (a *AEC) FeedReference(samples []float32) {
	a.mu.Lock()
	defer a.mu.Unlock()

	for _, s := range samples {
		// Сдвигаем буфер
		copy(a.refBuffer[1:], a.refBuffer[:a.filterLen-1])
		a.refBuffer[0] = float64(s)
	}
	a.refReady = true
}

// Process — убирает эхо из микрофонного сигнала
func (a *AEC) Process(micSamples []float32) {
	if !a.enabled {
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.refReady {
		return
	}

	for i, mic := range micSamples {
		micF := float64(mic)

		// Предсказываем эхо: свёртка reference * weights
		echoEstimate := 0.0
		for j := 0; j < a.filterLen; j++ {
			idx := j
			if idx < len(a.refBuffer) {
				echoEstimate += a.weights[j] * a.refBuffer[idx]
			}
		}

		// Ошибка = микрофон - предсказанное эхо
		errorSig := micF - echoEstimate

		// Нормализация (энергия reference)
		refEnergy := 0.0
		for j := 0; j < a.filterLen; j++ {
			refEnergy += a.refBuffer[j] * a.refBuffer[j]
		}

		// Обновляем веса фильтра (NLMS)
		if refEnergy > 1e-10 {
			norm := a.stepSize / (refEnergy + 1e-8)
			for j := 0; j < a.filterLen; j++ {
				a.weights[j] += norm * errorSig * a.refBuffer[j]
			}
		}

		// Выход = сигнал без эха
		out := errorSig

		// Ограничение
		out = math.Max(-1, math.Min(1, out))
		micSamples[i] = float32(out)

		// Сдвигаем reference буфер
		copy(a.refBuffer[1:], a.refBuffer[:a.filterLen-1])

		// Статистика
		a.echoLevel = math.Abs(echoEstimate)
	}
}

func (a *AEC) GetEchoLevel() float64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.echoLevel
}

func (a *AEC) SetStepSize(v float64) {
	a.mu.Lock()
	a.stepSize = math.Max(0.01, math.Min(1.0, v))
	a.mu.Unlock()
}

func (a *AEC) Reset() {
	a.mu.Lock()
	for i := range a.weights {
		a.weights[i] = 0
	}
	for i := range a.refBuffer {
		a.refBuffer[i] = 0
	}
	a.refReady = false
	a.mu.Unlock()
}