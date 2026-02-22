package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	Language         string  `json:"language"`
	InputDevice      string  `json:"input_device"`
	OutputDevice     string  `json:"output_device"`
	Gain             float64 `json:"gain"`
	DenoiseOn        bool    `json:"denoise_on"`
	AutoStart        bool    `json:"auto_start"`
	AutoRestart      bool    `json:"auto_restart"`
	AutoRun          bool    `json:"auto_run"`
	AutoProcess      bool    `json:"auto_process"`
	WasRunning       bool    `json:"was_running"`
	NoiseGateOn      bool    `json:"noise_gate_on"`
	VADGateOn        bool    `json:"vad_gate_on"`
	HighPassOn       bool    `json:"high_pass_on"`
	DeEsserOn        bool    `json:"de_esser_on"`
	CompressorOn     bool    `json:"compressor_on"`
	AGCOn            bool    `json:"agc_on"`
	AECOn            bool    `json:"aec_on"`
	PostProcOn       bool    `json:"postproc_on"`
	ComfortNoiseOn   bool    `json:"comfort_noise_on"`
	SoftTransitionOn bool    `json:"soft_transition_on"`
	VADThreshold     int     `json:"vad_threshold"`
	VADGracePeriod   int     `json:"vad_grace_period"`
	VADRetroactive   int     `json:"vad_retroactive"`
}

func DefaultConfig() *Config {
	return &Config{
		Language:         "",
		Gain:             1.0,
		DenoiseOn:        true,
		AutoRestart:      true,
		AutoProcess:      false,
		WasRunning:       false,
		PostProcOn:       true,
		ComfortNoiseOn:   true,
		SoftTransitionOn: true,
		VADThreshold:     50,
		VADGracePeriod:   300,
		VADRetroactive:   200,
	}
}

func configPath() string {
	dir, _ := os.UserConfigDir()
	return filepath.Join(dir, "NoiseSuppressor", "config.json")
}

func LoadConfig() *Config {
	cfg := DefaultConfig()
	data, err := os.ReadFile(configPath())
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, cfg)
	return cfg
}

func SaveConfig(cfg *Config) {
	dir := filepath.Dir(configPath())
	_ = os.MkdirAll(dir, 0755)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(configPath(), data, 0644)
}