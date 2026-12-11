package frontend

import (
	"fmt"
	"os"
)

// saveSettings keeps the game running when the state folder cannot be
// written (full disk, read-only folder): settings stay in memory.
func (m *Model) saveSettings() {
	if m.SettingsStore != nil {
		if e := m.SettingsStore.Save(m.Settings); e != nil {
			storageWarning("settings", e)
		}
	}
}

// storageWarning reports a failed state write without ending the session.
// Windows redirects stderr into native.log.
func storageWarning(what string, e error) {
	fmt.Fprintf(os.Stderr, "could not save %s: %v\n", what, e)
}
