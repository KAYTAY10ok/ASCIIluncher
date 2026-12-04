package install

import (
	"bytes"
	"encoding/binary"
	"image/png"

	"github.com/KAYTAY10ok/ASCIIluncher/internal/art"
)

// makeICO wraps a logo into a .ico (PNG-compressed 256x256 and 48x48
// entries, supported since Windows Vista) for shortcuts that need an icon.
func makeICO(pngData []byte) []byte {
	src, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		return nil
	}
	sizes := []int{256, 48, 32}
	var imgs [][]byte
	for _, s := range sizes {
		var b bytes.Buffer
		png.Encode(&b, art.Resize(src, s, s))
		imgs = append(imgs, b.Bytes())
	}
	var out bytes.Buffer
	binary.Write(&out, binary.LittleEndian, [3]uint16{0, 1, uint16(len(sizes))})
	offset := 6 + 16*len(sizes)
	for i, s := range sizes {
		dim := byte(s)
		if s >= 256 {
			dim = 0
		}
		out.Write([]byte{dim, dim, 0, 0})
		binary.Write(&out, binary.LittleEndian, uint16(1))  // planes
		binary.Write(&out, binary.LittleEndian, uint16(32)) // bpp
		binary.Write(&out, binary.LittleEndian, uint32(len(imgs[i])))
		binary.Write(&out, binary.LittleEndian, uint32(offset))
		offset += len(imgs[i])
	}
	for _, b := range imgs {
		out.Write(b)
	}
	return out.Bytes()
}
