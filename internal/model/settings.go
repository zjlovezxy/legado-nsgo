package model

import "encoding/json"

// JSON encodes app settings for storage in the settings table.
func (s AppSettings) JSON() (string, error) {
	b, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ParseAppSettings decodes stored app settings, falling back to defaults for
// fields missing in older payloads.
func ParseAppSettings(raw string) (AppSettings, error) {
	s := DefaultAppSettings()
	if raw == "" {
		return s, nil
	}
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return DefaultAppSettings(), err
	}
	if s.WebPort == 0 {
		s.WebPort = 1122
	}
	return s, nil
}

// JSON encodes the reading configuration.
func (c ReadConfig) JSON() (string, error) {
	b, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ParseReadConfig decodes a stored reading configuration over the defaults.
func ParseReadConfig(raw string) (ReadConfig, error) {
	c := DefaultReadConfig()
	if raw == "" {
		return c, nil
	}
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return DefaultReadConfig(), err
	}
	return c, nil
}

// Progress is the reading percentage in [0,1].
func (b *Book) Progress() float64 {
	if b.TotalChapterNum <= 0 {
		return 0
	}
	p := float64(b.DurChapterIndex+1) / float64(b.TotalChapterNum)
	if p > 1 {
		p = 1
	}
	if p < 0 {
		return 0
	}
	return p
}
