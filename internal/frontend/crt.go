package frontend

import "pinballfantasies/internal/settings"

// crtKey is S: during play and pause it cycles and saves the CRT profile
// where the host can show one. In attract mode and high-score entry S keeps
// its original meaning.
func (m *Model) crtKey(k Key) bool {
	if k != S || !m.CRTAvailable || (m.Mode != Playing && m.Mode != Paused) {
		return false
	}
	m.Settings.CycleCRT()
	m.saveSettings()
	return true
}

// DisplayCRT is the profile the presenter should apply: the saved choice
// where the host has a GPU shader for it, otherwise off. The saved choice
// itself is kept for a later session on a capable host.
func (m *Model) DisplayCRT() settings.CRTMode {
	if !m.CRTAvailable {
		return settings.CRTOff
	}
	return m.Settings.CRT
}
