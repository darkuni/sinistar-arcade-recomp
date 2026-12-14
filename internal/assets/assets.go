// Package assets loads the Sinistar ROM set (MAME "sinistar", revision 3)
// from a zip file or a folder. Nothing of Williams' is bundled with the
// program.
package assets

import (
	"archive/zip"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ROMs holds every region the board needs.
type ROMs struct {
	Main  []byte // 0x10000: $0000-$8fff and $e000-$ffff hold program
	Sound []byte // 0x10000: $b000-$ffff speech and sound program
}

type part struct {
	name   string
	region *[]byte
	offset int
	size   int
	crc    uint32
	alt    []string
}

// MissingError lists the ROM files that could not be found.
type MissingError struct{ Missing []string }

func (e *MissingError) Error() string {
	return "missing ROM files: " + strings.Join(e.Missing, ", ")
}

func (r *ROMs) parts() []part {
	return []part{
		{"sinistar.01", &r.Main, 0x0000, 0x1000, 0xf6f3a22c, []string{"sinistar_rom_1-b_16-3004-53.1d"}},
		{"sinistar.02", &r.Main, 0x1000, 0x1000, 0xcab3185c, []string{"sinistar_rom_2-b_16-3004-54.1c"}},
		{"sinistar.03", &r.Main, 0x2000, 0x1000, 0x1ce1b3cc, []string{"sinistar_rom_3-b_16-3004-55.1a"}},
		{"sinistar.04", &r.Main, 0x3000, 0x1000, 0x6da632ba, []string{"sinistar_rom_4-b_16-3004-56.2d"}},
		{"sinistar.05", &r.Main, 0x4000, 0x1000, 0xb662e8fc, []string{"sinistar_rom_5-b_16-3004-57.2c"}},
		{"sinistar.06", &r.Main, 0x5000, 0x1000, 0x2306183d, []string{"sinistar_rom_6-b_16-3004-58.2a"}},
		{"sinistar.07", &r.Main, 0x6000, 0x1000, 0xe5dd918e, []string{"sinistar_rom_7-b_16-3004-59.3d"}},
		{"sinistar.08", &r.Main, 0x7000, 0x1000, 0x4785a787, []string{"sinistar_rom_8-b_16-3004-60.3c"}},
		{"sinistar.09", &r.Main, 0x8000, 0x1000, 0x50cb63ad, []string{"sinistar_rom_9-b_16-3004-61.3a"}},
		{"sinistar.10", &r.Main, 0xe000, 0x1000, 0x3d670417, []string{"sinistar_rom_10-b_16-3004-62.4c"}},
		{"sinistar.11", &r.Main, 0xf000, 0x1000, 0x3162bc50, []string{"sinistar_rom_11-b_16-3004-63.4a"}},
		{"speech.ic7", &r.Sound, 0xb000, 0x1000, 0xe1019568, []string{"3004_speech_ic7_r1_16-3004-52.ic7"}},
		{"speech.ic5", &r.Sound, 0xc000, 0x1000, 0xcf3b5ffd, []string{"3004_speech_ic5_r1_16-3004-50.ic5"}},
		{"speech.ic6", &r.Sound, 0xd000, 0x1000, 0xff8d2645, []string{"3004_speech_ic6_r1_16-3004-51.ic6"}},
		{"speech.ic4", &r.Sound, 0xe000, 0x1000, 0x4b56a626, []string{"3004_speech_ic4_r1_16-3004-49.ic4"}},
		{"sinistar.snd", &r.Sound, 0xf000, 0x1000, 0xb82f4ddb, []string{"video_sound_rom_9_std.808.ic12"}},
	}
}

// Load reads the ROM set from one or more zip files or folders. Files are
// matched by CRC first (so renamed dumps work) and by name second.
func Load(paths ...string) (*ROMs, error) {
	files := map[string][]byte{}
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		if st.IsDir() {
			ents, _ := os.ReadDir(p)
			for _, e := range ents {
				if e.IsDir() {
					continue
				}
				if d, err := os.ReadFile(filepath.Join(p, e.Name())); err == nil && len(d) <= 0x10000 {
					files[strings.ToLower(e.Name())] = d
				}
			}
			continue
		}
		zr, err := zip.OpenReader(p)
		if err != nil {
			continue
		}
		for _, f := range zr.File {
			if f.UncompressedSize64 > 0x10000 {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				continue
			}
			d, err := io.ReadAll(rc)
			rc.Close()
			if err == nil {
				files[strings.ToLower(filepath.Base(f.Name))] = d
			}
		}
		zr.Close()
	}
	byCRC := map[uint32][]byte{}
	for _, d := range files {
		byCRC[crc32.ChecksumIEEE(d)] = d
	}
	r := &ROMs{
		Main: make([]byte, 0x10000), Sound: make([]byte, 0x10000),
	}
	var missing []string
	for _, p := range r.parts() {
		d, ok := byCRC[p.crc]
		if !ok {
			for _, n := range append([]string{p.name}, p.alt...) {
				if x, ok2 := files[n]; ok2 && len(x) == p.size {
					d, ok = x, true
					break
				}
			}
		}
		if !ok || len(d) != p.size {
			missing = append(missing, p.name)
			continue
		}
		copy((*p.region)[p.offset:], d)
	}
	if len(missing) > 0 {
		return nil, &MissingError{missing}
	}
	return r, nil
}
