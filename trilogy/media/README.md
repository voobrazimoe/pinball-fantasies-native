# Original game media

`ReadDOSBanks` accepts a single game folder via `os.DirFS`. For Dreams
Deluxe point it at DREAMS1 and DREAMS2 separately. A standalone DOS
release has two more modules for the intro and selector. The reader
needs no DOS program, driver or CD audio.

`ReadAmigaBanks` accepts the bytes of either verified Dreams ADF or IPF (1992) or the first 2352-byte-sector BIN track of Fantasies CD32
(Europe). It checks the source fingerprint before using any offsets.
Dreams disk 1 holds the intro and selector. Disk 2 holds four table
blocks. The reader unpacks PP20 in memory and keeps only verified sample
regions. CD32 reads only the needed parts of the six ISO extents.
`ReadDreamsBanks` requires both Dreams disks and accepts the verified ADF
and IPF versions in either order. The IPF path validates record and
track checksums and reads the payload on the original custom game tracks.
Other revisions need their own verified layouts.

The bank readers return signed 8-bit PCM grouped by module stem.
`ReadDreamsModules` reads the original order lists, packed note events,
loop points and sample banks from the same pair. It emits six standard
four-channel MODs, so the Amiga songs can be played without using the
DOS music files.

`ReadDreamsPlayfields` reads the four 320×512 static playfields from
Dreams Disk 2. Each scanline interleaves six 40-byte bitplane rows.
The 32 big-endian RGB444 colors precede the bitmap. The sixth plane
selects the Extra Half Brite variant of each color. Both disk formats
yield the same indexed images and palettes. Animated overlays,
hardware sprites and table rules have their own representations.

## Comparing original media locally

Run `go test -count=1 -v ./media` from the trilogy module. Without private
media the synthetic tests still cover malformed records, overlapping
PP20 copies, case-insensitive names and cross-sector reads.

| Environment variable | Local input |
| --- | --- |
| PD_DOS, PD2_DOS | Separate unpacked standalone DOS folders |
| PD_GAME_DIR | Deluxe game root |
| PD_ADF1, PD_ADF2 | Dreams ADF file names in disk order |
| PD_IPF1, PD_IPF2 | Dreams IPF file names in disk order |
| PF_DOS | Fantasies DOS folder containing the six MOD files |
| PF_CD32_BIN | Fantasies CD32 first BIN track |

The comparisons check each complete instrument bank byte for byte.
The playfield test checks the full pixel index grid and palette for
each table. Nothing is written to the source directories.
