package media

import (
	"fmt"
	"io/fs"
	"strings"
)

// ReadDOSBanks reads a single game's directory. Standalone Dreams and
// Dreams 2 include both front-end modules. Their Deluxe table directories
// contain just LEVEL1..4. Fantasies uses INTRO, MOD2 and TABLE1..4.
// The two Dreams games share file names, so keep their results separate.
func ReadDOSBanks(dir fs.FS) (Banks, error) {
	entries, err := fs.ReadDir(dir, ".")
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, entry := range entries {
		name := strings.ToUpper(entry.Name())
		if !strings.HasSuffix(name, ".MOD") || entry.IsDir() {
			continue
		}
		role := strings.TrimSuffix(name, ".MOD")
		if names[role] != "" {
			return nil, fmt.Errorf("ambiguous %s.MOD", role)
		}
		names[role] = entry.Name()
	}
	var roles []string
	switch {
	case names["LEVEL1"] != "" && names["TABLE1"] != "":
		return nil, fmt.Errorf("mixed Dreams and Fantasies directories")
	case names["LEVEL1"] != "":
		roles = []string{"LEVEL1", "LEVEL2", "LEVEL3", "LEVEL4"}
		if names["INTRO"] != "" || names["SELECT"] != "" {
			roles = append(roles, "INTRO", "SELECT")
		}
	case names["TABLE1"] != "":
		roles = []string{"INTRO", "MOD2", "TABLE1", "TABLE2", "TABLE3", "TABLE4"}
	default:
		return nil, fmt.Errorf("no table modules found")
	}
	banks := make(Banks, len(roles))
	for _, role := range roles {
		name := names[role]
		if name == "" {
			return nil, fmt.Errorf("missing %s.MOD", role)
		}
		data, err := fs.ReadFile(dir, name)
		if err != nil {
			return nil, err
		}
		bank, err := ReadMODBank(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		banks[role] = bank
	}
	return banks, nil
}
