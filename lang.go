package main

type Lang struct {
	Code string
	Name string

	Microphone     string
	Output         string
	Start          string
	Stop           string
	Denoise        string
	Effects        string
	AEC            string
	NoiseGate      string
	VADGate        string
	VADSettings    string
	VADThreshold   string
	VADGracePeriod string
	VADRetroactive string
	HighPass       string
	DeEsser        string
	CompressorL    string
	AGCL           string
	Volume         string
	AutoStart      string
	AutoProcess    string
	AutoRestart    string
	Status         string
	Quit           string
	SelectDevices  string
	Working        string
	Stopped        string
	Error          string
	ChooseLang     string
	PostProcess     string
	ComfortNoise    string
	SoftTransition  string
	KrispMode       string
}

var LangRU = &Lang{
	Code:           "ru",
	Name:           "Русский",
	Microphone:     "🎤 Микрофон",
	Output:         "🔊 Выход (VB-Cable)",
	Start:          "▶ Старт",
	Stop:           "⏹ Стоп",
	Denoise:        "🔇 Шумоподавление (RNNoise)",
	Effects:        "🎛️ Эффекты",
	AEC:            "📢 Эхоподавление (AEC)",
	NoiseGate:      "🚪 Noise Gate (тишина без голоса)",
	VADGate:        "🧠 VAD Gate (нейро-мьют)",
	VADSettings:    "⚙️ Настройки VAD",
	VADThreshold:   "🎚️ Порог VAD (чувствительность)",
	VADGracePeriod: "⏱️ Grace Period (удержание после голоса)",
	VADRetroactive: "⏪ Retroactive (буфер до голоса)",
	HighPass:       "📉 High-Pass фильтр (убрать гул)",
	DeEsser:        "🐍 De-Esser (убрать шипящие)",
	CompressorL:    "🔊 Компрессор (сгладить пики)",
	AGCL:           "📊 AGC (автогромкость)",
	Volume:         "🔉 Громкость",
	AutoStart:      "🚀 Автозапуск с Windows",
	AutoProcess:    "⚡ Автостарт обработки (запускать сразу)",
	AutoRestart:    "🔄 Автоперезапуск при смене устройств",
	Status:         "Статус",
	Quit:           "❌ Выход",
	SelectDevices:  "Выбери устройства!",
	Working:        "Работает",
	Stopped:        "Остановлено",
	Error:          "Ошибка",
	ChooseLang:     "🌐 Язык / Language",
	PostProcess:    "✨ Пост-обработка (сглаживание голоса)",
	ComfortNoise:   "🔈 Comfort Noise (фон вместо тишины)",
	SoftTransition: "🌊 Плавные переходы голос/тишина",
	KrispMode:      "💎 Krisp Mode (максимальное качество)",
}

var LangEN = &Lang{
	Code:           "en",
	Name:           "English",
	Microphone:     "🎤 Microphone",
	Output:         "🔊 Output (VB-Cable)",
	Start:          "▶ Start",
	Stop:           "⏹ Stop",
	Denoise:        "🔇 Noise Suppression (RNNoise)",
	Effects:        "🎛️ Effects",
	AEC:            "📢 Echo Cancellation (AEC)",
	NoiseGate:      "🚪 Noise Gate",
	VADGate:        "🧠 VAD Gate (neural mute)",
	VADSettings:    "⚙️ VAD Settings",
	VADThreshold:   "🎚️ VAD Threshold (sensitivity)",
	VADGracePeriod: "⏱️ Grace Period (hold after voice)",
	VADRetroactive: "⏪ Retroactive VAD (buffer before voice)",
	HighPass:       "📉 High-Pass Filter (remove hum)",
	DeEsser:        "🐍 De-Esser (remove sibilance)",
	CompressorL:    "🔊 Compressor (smooth peaks)",
	AGCL:           "📊 AGC (auto volume)",
	Volume:         "🔉 Volume",
	AutoStart:      "🚀 Start with Windows",
	AutoProcess:    "⚡ Auto-start processing (start immediately)",
	AutoRestart:    "🔄 Auto-restart on device change",
	Status:         "Status",
	Quit:           "❌ Quit",
	SelectDevices:  "Select devices!",
	Working:        "Working",
	Stopped:        "Stopped",
	Error:          "Error",
	ChooseLang:     "🌐 Language / Язык",
	PostProcess:    "✨ Post-processing (voice smoothing)",
	ComfortNoise:   "🔈 Comfort Noise (background instead of silence)",
	SoftTransition: "🌊 Soft transitions voice/silence",
	KrispMode:      "💎 Krisp Mode (maximum quality)",
}