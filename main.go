package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/getlantern/systray"
)

var (
	engine *AudioEngine
	cfg    *Config
	L      *Lang
)

func main() {
	engine = NewAudioEngine()
	cfg = LoadConfig()

	if cfg.Language == "" {
		cfg.Language = "en"
		SaveConfig(cfg)
	}

	if cfg.Language == "ru" {
		L = LangRU
	} else {
		L = LangEN
	}

	engine.effects.VADGate.SetThreshold(float32(cfg.VADThreshold) / 100.0)
	engine.effects.VADGate.SetGracePeriod(cfg.VADGracePeriod)
	engine.effects.VADGate.SetRetroactive(cfg.VADRetroactive)

	systray.Run(onReady, onExit)
}

func tryAutoStart(inputs []DeviceInfo, outputs []DeviceInfo,
	selectedInput int, selectedOutput int,
	mStart *systray.MenuItem, mStop *systray.MenuItem,
	mStatus *systray.MenuItem) {

	time.Sleep(500 * time.Millisecond)

	if selectedInput >= len(inputs) || selectedOutput >= len(outputs) {
		mStatus.SetTitle(fmt.Sprintf("%s: %s", L.Status, L.SelectDevices))
		return
	}

	err := engine.Start(
		inputs[selectedInput].ID,
		outputs[selectedOutput].ID,
	)
	if err != nil {
		mStatus.SetTitle(fmt.Sprintf("%s: ❌ %v", L.Status, err))
	} else {
		mStatus.SetTitle(fmt.Sprintf("%s: ✅ %s → %s",
			L.Status,
			inputs[selectedInput].Name,
			outputs[selectedOutput].Name))
		systray.SetTooltip(fmt.Sprintf("NoiseSuppressor — %s ✅", L.Working))
		mStart.Disable()
		mStop.Enable()
	}
}

type menuOption struct {
	label string
	value int
}

func makeSubMenu(parent *systray.MenuItem, options []menuOption,
	currentValue int, onChange func(int)) []*systray.MenuItem {

	items := make([]*systray.MenuItem, len(options))
	for i, opt := range options {
		items[i] = parent.AddSubMenuItemCheckbox(
			opt.label, "", opt.value == currentValue)
	}

	for i := range items {
		idx := i
		go func() {
			for range items[idx].ClickedCh {
				for j := range items {
					if j == idx {
						items[j].Check()
					} else {
						items[j].Uncheck()
					}
				}
				onChange(options[idx].value)
			}
		}()
	}

	return items
}

func onReady() {
	systray.SetIcon(getIcon())
	systray.SetTitle("NS")
	systray.SetTooltip(fmt.Sprintf("NoiseSuppressor — %s", L.Stopped))

	inputs, outputs, err := GetDevices()
	if err != nil {
		systray.SetTooltip(fmt.Sprintf("%s: %v", L.Error, err))
		return
	}

	// ─── Язык ───
	mLang := systray.AddMenuItem(L.ChooseLang, "")
	mLangRU := mLang.AddSubMenuItemCheckbox("🇷🇺 Русский", "", cfg.Language == "ru")
	mLangEN := mLang.AddSubMenuItemCheckbox("🇬🇧 English", "", cfg.Language == "en")

	systray.AddSeparator()

	// ─── Микрофон ───
	mInput := systray.AddMenuItem(L.Microphone, "")
	inputItems := make([]*systray.MenuItem, len(inputs))
	selectedInput := 0

	for i, d := range inputs {
		if d.Name == cfg.InputDevice {
			selectedInput = i
		}
	}
	for i, d := range inputs {
		inputItems[i] = mInput.AddSubMenuItemCheckbox(d.Name, "", i == selectedInput)
	}

	// ─── Выход ───
	mOutput := systray.AddMenuItem(L.Output, "")
	outputItems := make([]*systray.MenuItem, len(outputs))
	selectedOutput := 0

	found := false
	for i, d := range outputs {
		if d.Name == cfg.OutputDevice {
			selectedOutput = i
			found = true
		}
	}
	if !found {
		vbIdx := FindVBCable(outputs)
		if vbIdx >= 0 {
			selectedOutput = vbIdx
		}
	}
	for i, d := range outputs {
		label := d.Name
		if strings.Contains(strings.ToUpper(d.Name), "CABLE") {
			label = "✓ " + d.Name
		}
		outputItems[i] = mOutput.AddSubMenuItemCheckbox(label, "", i == selectedOutput)
	}

	systray.AddSeparator()

	// ─── Управление ───
	mStart := systray.AddMenuItem(L.Start, "")
	mStop := systray.AddMenuItem(L.Stop, "")
	mStop.Disable()

	systray.AddSeparator()

	// ─── RNNoise ───
	mDenoise := systray.AddMenuItemCheckbox(L.Denoise, "", cfg.DenoiseOn)
	engine.SetEnabled(cfg.DenoiseOn)

	// ─── Эффекты ───
	mEffects := systray.AddMenuItem(L.Effects, "")

	mAEC := mEffects.AddSubMenuItemCheckbox(L.AEC, "", cfg.AECOn)
	mNoiseGate := mEffects.AddSubMenuItemCheckbox(L.NoiseGate, "", cfg.NoiseGateOn)
	mVADGate := mEffects.AddSubMenuItemCheckbox(L.VADGate, "", cfg.VADGateOn)

	mVADSettings := mEffects.AddSubMenuItem(L.VADSettings, "")

	mVADThresh := mVADSettings.AddSubMenuItem(L.VADThreshold, "")
	makeSubMenu(mVADThresh, []menuOption{
		{"10%", 10}, {"25%", 25}, {"40%", 40},
		{"50% (default)", 50}, {"60%", 60}, {"75%", 75}, {"90%", 90},
	}, cfg.VADThreshold, func(v int) {
		cfg.VADThreshold = v
		engine.effects.VADGate.SetThreshold(float32(v) / 100.0)
		SaveConfig(cfg)
	})

	mVADGrace := mVADSettings.AddSubMenuItem(L.VADGracePeriod, "")
	makeSubMenu(mVADGrace, []menuOption{
		{"0ms", 0}, {"100ms", 100}, {"200ms", 200},
		{"300ms (default)", 300}, {"500ms", 500}, {"800ms", 800},
		{"1000ms", 1000}, {"1500ms", 1500},
	}, cfg.VADGracePeriod, func(v int) {
		cfg.VADGracePeriod = v
		engine.effects.VADGate.SetGracePeriod(v)
		SaveConfig(cfg)
	})

	mVADRetro := mVADSettings.AddSubMenuItem(L.VADRetroactive, "")
	makeSubMenu(mVADRetro, []menuOption{
		{"0ms (off)", 0}, {"50ms", 50}, {"100ms", 100},
		{"200ms (default)", 200}, {"300ms", 300}, {"500ms", 500},
	}, cfg.VADRetroactive, func(v int) {
		cfg.VADRetroactive = v
		engine.effects.VADGate.SetRetroactive(v)
		SaveConfig(cfg)
	})

	mHighPass := mEffects.AddSubMenuItemCheckbox(L.HighPass, "", cfg.HighPassOn)
	mDeEsser := mEffects.AddSubMenuItemCheckbox(L.DeEsser, "", cfg.DeEsserOn)
	mCompressor := mEffects.AddSubMenuItemCheckbox(L.CompressorL, "", cfg.CompressorOn)
	mAGC := mEffects.AddSubMenuItemCheckbox(L.AGCL, "", cfg.AGCOn)

	// ─── Пост-обработка (ОТДЕЛЬНОЕ МЕНЮ) ───
	mPostMenu := systray.AddMenuItem(L.PostProcess, "")
	mPostProc := mPostMenu.AddSubMenuItemCheckbox("✨ ON/OFF", "", cfg.PostProcOn)
	mComfortNoise := mPostMenu.AddSubMenuItemCheckbox(L.ComfortNoise, "", cfg.ComfortNoiseOn)
	mSoftTrans := mPostMenu.AddSubMenuItemCheckbox(L.SoftTransition, "", cfg.SoftTransitionOn)
	mKrisp := mPostMenu.AddSubMenuItemCheckbox(L.KrispMode, "", false)

	// Применяем конфиг
	engine.effects.PostProc.enabled = cfg.PostProcOn
	engine.effects.PostProc.ComfortNoise.enabled = cfg.ComfortNoiseOn
	engine.effects.PostProc.SoftTrans.enabled = cfg.SoftTransitionOn
	engine.effects.AEC.enabled = cfg.AECOn
	engine.effects.NoiseGate.enabled = cfg.NoiseGateOn
	engine.effects.VADGate.enabled = cfg.VADGateOn
	engine.effects.HighPass.enabled = cfg.HighPassOn
	engine.effects.DeEsser.enabled = cfg.DeEsserOn
	engine.effects.Compressor.enabled = cfg.CompressorOn
	engine.effects.AGC.enabled = cfg.AGCOn

	// ─── Громкость ───
	mGain := systray.AddMenuItem(L.Volume, "")
	gains := []struct {
		label string
		value float64
	}{
		{"50%", 0.5}, {"75%", 0.75}, {"100%", 1.0},
		{"125%", 1.25}, {"150%", 1.5}, {"200%", 2.0}, {"300%", 3.0},
	}
	gainItems := make([]*systray.MenuItem, len(gains))
	for i, g := range gains {
		gainItems[i] = mGain.AddSubMenuItemCheckbox(g.label, "", g.value == cfg.Gain)
	}
	engine.SetGain(cfg.Gain)

	systray.AddSeparator()

	// ─── Настройки ───
	mAutoRun := systray.AddMenuItemCheckbox(L.AutoStart, "", cfg.AutoRun)
	mAutoProcess := systray.AddMenuItemCheckbox(L.AutoProcess, "", cfg.AutoProcess)
	mAutoRestart := systray.AddMenuItemCheckbox(L.AutoRestart, "", cfg.AutoRestart)
	engine.SetAutoRestart(cfg.AutoRestart)

	systray.AddSeparator()

	mStatus := systray.AddMenuItem(fmt.Sprintf("%s: %s", L.Status, L.Stopped), "")
	mStatus.Disable()

	systray.AddSeparator()

	mQuit := systray.AddMenuItem(L.Quit, "")

	// ─── Callback статуса ───
	engine.SetStatusCallback(func(msg string) {
		mStatus.SetTitle(fmt.Sprintf("%s: %s", L.Status, msg))
		systray.SetTooltip("NoiseSuppressor — " + msg)
	})

	// ─── Автостарт ───
	if cfg.AutoProcess || cfg.WasRunning {
		cfg.WasRunning = false
		SaveConfig(cfg)
		go tryAutoStart(inputs, outputs, selectedInput, selectedOutput, mStart, mStop, mStatus)
	}

	// ─── Обработчики устройств ───
	for i := range inputItems {
		idx := i
		go func() {
			for range inputItems[idx].ClickedCh {
				selectedInput = idx
				for j := range inputItems {
					if j == idx {
						inputItems[j].Check()
					} else {
						inputItems[j].Uncheck()
					}
				}
				cfg.InputDevice = inputs[idx].Name
				SaveConfig(cfg)
			}
		}()
	}

	for i := range outputItems {
		idx := i
		go func() {
			for range outputItems[idx].ClickedCh {
				selectedOutput = idx
				for j := range outputItems {
					if j == idx {
						outputItems[j].Check()
					} else {
						outputItems[j].Uncheck()
					}
				}
				cfg.OutputDevice = outputs[idx].Name
				SaveConfig(cfg)
			}
		}()
	}

	for i := range gainItems {
		idx := i
		go func() {
			for range gainItems[idx].ClickedCh {
				engine.SetGain(gains[idx].value)
				for j := range gainItems {
					if j == idx {
						gainItems[j].Check()
					} else {
						gainItems[j].Uncheck()
					}
				}
				cfg.Gain = gains[idx].value
				SaveConfig(cfg)
			}
		}()
	}

	// ─── Язык ───
	go func() {
		for range mLangRU.ClickedCh {
			if cfg.Language != "ru" {
				cfg.Language = "ru"
				cfg.WasRunning = engine.IsRunning()
				SaveConfig(cfg)
				engine.Destroy()
				restartSelf()
			}
		}
	}()
	go func() {
		for range mLangEN.ClickedCh {
			if cfg.Language != "en" {
				cfg.Language = "en"
				cfg.WasRunning = engine.IsRunning()
				SaveConfig(cfg)
				engine.Destroy()
				restartSelf()
			}
		}
	}()

	// ─── Основной обработчик ───
	go func() {
		for {
			select {
			case <-mStart.ClickedCh:
				if selectedInput >= len(inputs) || selectedOutput >= len(outputs) {
					mStatus.SetTitle(fmt.Sprintf("%s: %s", L.Status, L.SelectDevices))
					continue
				}
				err := engine.Start(inputs[selectedInput].ID, outputs[selectedOutput].ID)
				if err != nil {
					mStatus.SetTitle(fmt.Sprintf("%s: ❌ %v", L.Status, err))
				} else {
					mStatus.SetTitle(fmt.Sprintf("%s: ✅ %s → %s", L.Status,
						inputs[selectedInput].Name, outputs[selectedOutput].Name))
					systray.SetTooltip(fmt.Sprintf("NoiseSuppressor — %s ✅", L.Working))
					mStart.Disable()
					mStop.Enable()
					cfg.InputDevice = inputs[selectedInput].Name
					cfg.OutputDevice = outputs[selectedOutput].Name
					SaveConfig(cfg)
				}

			case <-mStop.ClickedCh:
				engine.Stop()
				mStatus.SetTitle(fmt.Sprintf("%s: %s", L.Status, L.Stopped))
				systray.SetTooltip(fmt.Sprintf("NoiseSuppressor — %s", L.Stopped))
				mStart.Enable()
				mStop.Disable()

			case <-mDenoise.ClickedCh:
				if mDenoise.Checked() {
					mDenoise.Uncheck()
					engine.SetEnabled(false)
					cfg.DenoiseOn = false
				} else {
					mDenoise.Check()
					engine.SetEnabled(true)
					cfg.DenoiseOn = true
				}
				SaveConfig(cfg)

			case <-mAEC.ClickedCh:
				if mAEC.Checked() {
					mAEC.Uncheck()
					engine.effects.AEC.enabled = false
					engine.loopback.Stop()
					cfg.AECOn = false
				} else {
					mAEC.Check()
					engine.effects.AEC.enabled = true
					engine.effects.AEC.Reset()
					if engine.IsRunning() {
						engine.startLoopback()
					}
					cfg.AECOn = true
				}
				SaveConfig(cfg)

			case <-mNoiseGate.ClickedCh:
				if mNoiseGate.Checked() {
					mNoiseGate.Uncheck()
					engine.effects.NoiseGate.enabled = false
					cfg.NoiseGateOn = false
				} else {
					mNoiseGate.Check()
					engine.effects.NoiseGate.enabled = true
					cfg.NoiseGateOn = true
				}
				SaveConfig(cfg)

			case <-mVADGate.ClickedCh:
				if mVADGate.Checked() {
					mVADGate.Uncheck()
					engine.effects.VADGate.enabled = false
					cfg.VADGateOn = false
				} else {
					mVADGate.Check()
					engine.effects.VADGate.enabled = true
					cfg.VADGateOn = true
				}
				SaveConfig(cfg)

			case <-mHighPass.ClickedCh:
				if mHighPass.Checked() {
					mHighPass.Uncheck()
					engine.effects.HighPass.enabled = false
					cfg.HighPassOn = false
				} else {
					mHighPass.Check()
					engine.effects.HighPass.enabled = true
					cfg.HighPassOn = true
				}
				SaveConfig(cfg)

			case <-mDeEsser.ClickedCh:
				if mDeEsser.Checked() {
					mDeEsser.Uncheck()
					engine.effects.DeEsser.enabled = false
					cfg.DeEsserOn = false
				} else {
					mDeEsser.Check()
					engine.effects.DeEsser.enabled = true
					cfg.DeEsserOn = true
				}
				SaveConfig(cfg)

			case <-mCompressor.ClickedCh:
				if mCompressor.Checked() {
					mCompressor.Uncheck()
					engine.effects.Compressor.enabled = false
					cfg.CompressorOn = false
				} else {
					mCompressor.Check()
					engine.effects.Compressor.enabled = true
					cfg.CompressorOn = true
				}
				SaveConfig(cfg)

			case <-mAGC.ClickedCh:
				if mAGC.Checked() {
					mAGC.Uncheck()
					engine.effects.AGC.enabled = false
					cfg.AGCOn = false
				} else {
					mAGC.Check()
					engine.effects.AGC.enabled = true
					cfg.AGCOn = true
				}
				SaveConfig(cfg)

			case <-mPostProc.ClickedCh:
				if mPostProc.Checked() {
					mPostProc.Uncheck()
					engine.effects.PostProc.enabled = false
					cfg.PostProcOn = false
				} else {
					mPostProc.Check()
					engine.effects.PostProc.enabled = true
					cfg.PostProcOn = true
				}
				SaveConfig(cfg)

			case <-mComfortNoise.ClickedCh:
				if mComfortNoise.Checked() {
					mComfortNoise.Uncheck()
					engine.effects.PostProc.ComfortNoise.enabled = false
					cfg.ComfortNoiseOn = false
				} else {
					mComfortNoise.Check()
					engine.effects.PostProc.ComfortNoise.enabled = true
					cfg.ComfortNoiseOn = true
				}
				SaveConfig(cfg)

			case <-mSoftTrans.ClickedCh:
				if mSoftTrans.Checked() {
					mSoftTrans.Uncheck()
					engine.effects.PostProc.SoftTrans.enabled = false
					cfg.SoftTransitionOn = false
				} else {
					mSoftTrans.Check()
					engine.effects.PostProc.SoftTrans.enabled = true
					cfg.SoftTransitionOn = true
				}
				SaveConfig(cfg)

			case <-mKrisp.ClickedCh:
				if mKrisp.Checked() {
					mKrisp.Uncheck()
					engine.effects.PostProc.enabled = false
					engine.effects.PostProc.ComfortNoise.enabled = false
					engine.effects.PostProc.SoftTrans.enabled = false
					engine.effects.HighPass.enabled = false
					engine.effects.VADGate.enabled = false
					engine.effects.Compressor.enabled = false
					mPostProc.Uncheck()
					mComfortNoise.Uncheck()
					mSoftTrans.Uncheck()
					mHighPass.Uncheck()
					mVADGate.Uncheck()
					mCompressor.Uncheck()
					cfg.PostProcOn = false
					cfg.ComfortNoiseOn = false
					cfg.SoftTransitionOn = false
					cfg.HighPassOn = false
					cfg.VADGateOn = false
					cfg.CompressorOn = false
				} else {
					mKrisp.Check()
					engine.SetEnabled(true)
					engine.effects.PostProc.enabled = true
					engine.effects.PostProc.ComfortNoise.enabled = true
					engine.effects.PostProc.SoftTrans.enabled = true
					engine.effects.HighPass.enabled = true
					engine.effects.VADGate.enabled = true
					engine.effects.VADGate.SetThreshold(0.85)
					engine.effects.VADGate.SetGracePeriod(300)
					engine.effects.VADGate.SetRetroactive(200)
					engine.effects.Compressor.enabled = true
					mDenoise.Check()
					mPostProc.Check()
					mComfortNoise.Check()
					mSoftTrans.Check()
					mHighPass.Check()
					mVADGate.Check()
					mCompressor.Check()
					cfg.DenoiseOn = true
					cfg.PostProcOn = true
					cfg.ComfortNoiseOn = true
					cfg.SoftTransitionOn = true
					cfg.HighPassOn = true
					cfg.VADGateOn = true
					cfg.CompressorOn = true
					cfg.VADThreshold = 85
					cfg.VADGracePeriod = 300
					cfg.VADRetroactive = 200
				}
				SaveConfig(cfg)

			case <-mAutoRun.ClickedCh:
				if mAutoRun.Checked() {
					mAutoRun.Uncheck()
					SetAutoStart(false)
					cfg.AutoRun = false
				} else {
					mAutoRun.Check()
					SetAutoStart(true)
					cfg.AutoRun = true
				}
				SaveConfig(cfg)

			case <-mAutoProcess.ClickedCh:
				if mAutoProcess.Checked() {
					mAutoProcess.Uncheck()
					cfg.AutoProcess = false
				} else {
					mAutoProcess.Check()
					cfg.AutoProcess = true
				}
				SaveConfig(cfg)

			case <-mAutoRestart.ClickedCh:
				if mAutoRestart.Checked() {
					mAutoRestart.Uncheck()
					engine.SetAutoRestart(false)
					cfg.AutoRestart = false
				} else {
					mAutoRestart.Check()
					engine.SetAutoRestart(true)
					cfg.AutoRestart = true
				}
				SaveConfig(cfg)

			case <-mQuit.ClickedCh:
				systray.Quit()
			}
		}
	}()
}

func onExit() {
	if engine != nil {
		engine.Destroy()
	}
}