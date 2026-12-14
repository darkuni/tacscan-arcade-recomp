// Package assets loads the Sega Tac/Scan (1982) ROM set at run time.
// The ROMs are not part of this repository; supply your own dump.
//
// Files are matched by CRC32, not by name, so MAME names or anything else work.
package assets

import (
	"archive/zip"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ROMs holds every image the boards need, placed in their address spaces.
type ROMs struct {
	Main       [0xc000]byte // main Z80 $0000-$bfff
	SpeechCPU  [0x800]byte  // (no speech board on Tac/Scan: left empty)
	SpeechPROM [0x20]byte   //
	SpeechData [0x4000]byte //
	PROMs      [0x420]byte  // $000: vector sine table (s-c.xyt-u39), $400: CPU board addressing
}

type part struct {
	mame string
	crc  uint32
	size int
	put  func(r *ROMs, b []byte)
}

// MAME "tacscan" (no speech board).
var layout = []part{
	{"1711a.cpu-u25", 0x0da13158, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x0:], b) }},
	{"1670c.prom-u1", 0x98de6fd5, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x800:], b) }},
	{"1671a.prom-u2", 0xdc400074, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x1000:], b) }},
	{"1672a.prom-u3", 0x2caf6f7e, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x1800:], b) }},
	{"1673a.prom-u4", 0x1495ce3d, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x2000:], b) }},
	{"1674a.prom-u5", 0xab7fc5d9, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x2800:], b) }},
	{"1675a.prom-u6", 0xcf5e5016, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x3000:], b) }},
	{"1676a.prom-u7", 0xb61a3ab3, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x3800:], b) }},
	{"1677a.prom-u8", 0xbc0273b1, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x4000:], b) }},
	{"1678b.prom-u9", 0x7894da98, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x4800:], b) }},
	{"1679a.prom-u10", 0xdb865654, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x5000:], b) }},
	{"1680a.prom-u11", 0x2c2454de, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x5800:], b) }},
	{"1681a.prom-u12", 0x77028885, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x6000:], b) }},
	{"1682a.prom-u13", 0xbabe5cf1, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x6800:], b) }},
	{"1683a.prom-u14", 0x1b98b618, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x7000:], b) }},
	{"1684a.prom-u15", 0xcb3ded3b, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x7800:], b) }},
	{"1685a.prom-u16", 0x43016a79, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x8000:], b) }},
	{"1686a.prom-u17", 0xa4397772, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x8800:], b) }},
	{"1687a.prom-u18", 0x002f3bc4, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x9000:], b) }},
	{"1688a.prom-u19", 0x0326d87a, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0x9800:], b) }},
	{"1709a.prom-u20", 0xf35ed1ec, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0xa000:], b) }},
	{"1710a.prom-u21", 0x6203be22, 0x800, func(r *ROMs, b []byte) { copy(r.Main[0xa800:], b) }},
	{"s-c.xyt-u39", 0x56484d19, 0x400, func(r *ROMs, b []byte) { copy(r.PROMs[0x0:], b) }},
	{"pr-82.cpu-u15", 0xc609b79e, 0x20, func(r *ROMs, b []byte) { copy(r.PROMs[0x400:], b) }},
}

// MissingError lists the ROM images that were not found.
type MissingError struct {
	Missing []string
	Sources []string
}

func (e *MissingError) Error() string {
	return fmt.Sprintf("missing ROM files: %s", strings.Join(e.Missing, ", "))
}

func collect(path string, blobs *[][]byte) error {
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if st.IsDir() {
		ents, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, e := range ents {
			p := filepath.Join(path, e.Name())
			if e.IsDir() {
				continue
			}
			if strings.HasSuffix(strings.ToLower(e.Name()), ".zip") {
				_ = collect(p, blobs)
				continue
			}
			if b, err := os.ReadFile(p); err == nil && len(b) <= 0x10000 {
				*blobs = append(*blobs, b)
			}
		}
		return nil
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || f.UncompressedSize64 > 0x10000 {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err == nil {
			*blobs = append(*blobs, b)
		}
	}
	return nil
}

// Load reads the ROM set from the given zips and folders.
func Load(paths ...string) (*ROMs, error) {
	var blobs [][]byte
	var srcs []string
	for _, p := range paths {
		if err := collect(p, &blobs); err == nil {
			srcs = append(srcs, p)
		}
	}
	byCRC := map[uint32][]byte{}
	for _, b := range blobs {
		byCRC[crc32.ChecksumIEEE(b)] = b
	}
	r := &ROMs{}
	var missing []string
	for _, pt := range layout {
		b, ok := byCRC[pt.crc]
		if !ok || len(b) != pt.size {
			missing = append(missing, pt.mame)
			continue
		}
		pt.put(r, b)
	}
	if len(missing) > 0 {
		return nil, &MissingError{Missing: missing, Sources: srcs}
	}
	return r, nil
}
