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
yield the same indexed images and palettes.

`ReadDreamsMedia` decodes both disks in one pass and returns the modules
plus four table bundles. It includes the original ball and flipper
bitplanes, EHB lamp groups, collision and occlusion layers, and ramp
switch rectangles. It does not run game code.

| Region | Amiga layout |
| --- | --- |
| Floor | 532 rows, each with three consecutive 40-byte planes |
| Ramps | 512 rows in the same format. Ignition has no ramp layer |
| Ball occlusion | 516 rows of 40 bytes each. A second 516-row region covers the ramp layer on the three ramp tables |
| Ball sprite | 15 rows of four big-endian 16-bit plane words, in attached-sprite order |
| Serve point | Initialized sprite origin in playfield coordinates |
| Flipper frames | Nine groups of 43 rows, 64 bytes per row. Each row has two 32-byte planes. In each plane the four 8-byte slots are left even, left odd, right even and right odd |
| Lamp mask | One MSB-first mask plane at the recorded origin, with `Width/8` bytes per row. A set bit clears the EHB bit when lit and sets it when unlit |

The collision rows encode three-bit kinds with the least significant
plane first. The importer retains the row counts and source coordinates,
including the inclusive ramp rectangles. The records do not contain
the per-cell angles expected by the DOS collision loader.

The zone records preserve floor and ramp trigger rectangles, their
source event kinds, and target groups with individual target rectangles.
The `ball` and `sprite` probes use inclusive bounds. The `contact-3` and
`contact-7` probes exclude the right and bottom coordinates. Descriptor
IDs are assigned in first-use order. Lamp links are zero-based indices
into the lamp groups, so the two disk formats produce identical links.
Lock and hold records also expose their original ball center and signed
velocities. Kind-20 ball zones that link to collision writes carry the
selected replacement bytes, starting offset and width in the zone's
collision layer. Each successive replacement row advances by 40 bytes
through its interleaved planes. The importer does not run the associated
commands. The target records of kinds 1 and 8 also carry the collision
replacement used when resetting the target group.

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
