package converter

import "fmt"

type PresetID string

const (
	PresetSpeech24 PresetID = "speech24"
	PresetSpeech32 PresetID = "speech32"
	PresetMusic96  PresetID = "music96"
)

type Preset struct {
	ID          PresetID
	Label       string
	Bitrate     string
	Application string
}

var presets = map[PresetID]Preset{
	PresetSpeech24: {
		ID:          PresetSpeech24,
		Label:       "Speech 24k",
		Bitrate:     "24k",
		Application: "voip",
	},
	PresetSpeech32: {
		ID:          PresetSpeech32,
		Label:       "Speech 32k",
		Bitrate:     "32k",
		Application: "voip",
	},
	PresetMusic96: {
		ID:          PresetMusic96,
		Label:       "Music 96k",
		Bitrate:     "96k",
		Application: "audio",
	},
}

func AllPresets() []Preset {
	return []Preset{
		presets[PresetSpeech24],
		presets[PresetSpeech32],
		presets[PresetMusic96],
	}
}

func GetPreset(id PresetID) (Preset, error) {
	preset, ok := presets[id]
	if !ok {
		return Preset{}, fmt.Errorf("unknown preset: %s", id)
	}
	return preset, nil
}

func ParsePresetID(raw string) (PresetID, error) {
	switch PresetID(raw) {
	case PresetSpeech24, PresetSpeech32, PresetMusic96:
		return PresetID(raw), nil
	default:
		return "", fmt.Errorf("unknown preset: %s", raw)
	}
}
