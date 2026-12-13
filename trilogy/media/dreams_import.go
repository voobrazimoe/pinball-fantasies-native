package media

import "fmt"

// ReadDreamsMedia returns the six playable modules and four tables' media
// resources from a verified disk pair in either order. The table order is
// Ignition, Steel Wheel, Beat Box, Nightmare.
func ReadDreamsMedia(a, b []byte) (map[string][]byte, [4]DreamsTableMedia, error) {
	var tables [4]DreamsTableMedia
	modules, err := readDreamsMedia(a, b, &tables)
	if err != nil {
		return nil, [4]DreamsTableMedia{}, err
	}
	return modules, tables, nil
}

func readDreamsMedia(a, b []byte, tables *[4]DreamsTableMedia) (map[string][]byte, error) {
	first, second, err := identifyDreamsPair(a, b)
	if err != nil {
		return nil, err
	}
	modules := make(map[string][]byte, 6)
	for i, disk := range [2]dreamsDisk{first, second} {
		data, err := disk.payload([2][]byte{a, b}[i])
		if err != nil {
			return nil, err
		}
		for j, r := range disk.regions {
			src := data
			if r.block != 0 {
				src, err = unpackDreams(data, r.block)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", r.role, err)
				}
			}
			end := r.offset + r.size
			if end > len(src) || fingerprint(src[r.offset:end]) != r.sha {
				return nil, fmt.Errorf("%s sample bank mismatch", r.role)
			}
			start := disk.moduleStarts[j]
			mod, err := decodeDreamsModule(r.role, src[start:end], r.offset-start)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", r.role, err)
			}
			modules[r.role] = mod
			if tables != nil && disk.number == 2 {
				table, err := decodeDreamsTableMedia(src, disk.ipf, j)
				if err != nil {
					return nil, fmt.Errorf("%s table media: %w", r.role, err)
				}
				tables[j] = table
			}
		}
	}
	return modules, nil
}
