package frontend

// headphonesKey is H: during play and pause it switches the softer stereo and
// saves the choice like the HEADPHONES option. Elsewhere it is a letter.
func (m *Model) headphonesKey(k Key) bool {
	if k != H || (m.Mode != Playing && m.Mode != Paused) {
		return false
	}
	m.Settings.Cycle(headphonesField)
	m.saveSettings()
	m.HeadphonesPicks++
	return true
}
