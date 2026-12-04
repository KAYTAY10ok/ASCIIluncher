package render

// Ramp orders characters from light to dense. The launcher fills shapes
// with it the way the reference artwork does: dense letters where the
// surface is bright, light punctuation where it falls into shadow.
const Ramp = ".:-=+*codxO0Q8%#@"

// RampChar maps a shade in [0,1] to a ramp character.
func RampChar(shade float64) byte {
	if shade < 0 {
		shade = 0
	}
	if shade > 1 {
		shade = 1
	}
	i := int(shade*float64(len(Ramp)-1) + 0.5)
	return Ramp[i]
}

// Sub-cell sampling layout: every cell is sampled on a 2 x 4 grid (cells
// are about twice as tall as wide). Index = row*2 + col.
const (
	SubX = 2
	SubY = 4
	Subs = SubX * SubY
)

// edge characters for the 16 quadrant patterns, bit order TL TR BL BR
// (bit 3 .. bit 0). Interior (1111) and empty (0000) are handled apart.
var edgeChars = [16]byte{
	0b0000: 0,
	0b1000: '\'',
	0b0100: '`',
	0b0010: ',',
	0b0001: '.',
	0b1100: '"',
	0b0011: '_',
	0b1010: 0, // left / right halves and three-quarter cells use the
	0b0101: 0, // density ramp (slightly lighter): letters such as [ ] P q
	0b1001: '\\',
	0b0110: '/',
	0b1110: 0, // read as noise along curved outlines
	0b1101: 0,
	0b1011: 0,
	0b0111: 0,
	0b1111: 0,
}

// PickChar chooses the character for a cell from the coverage of its 2x4
// sub-samples and the mean shade of the covered part. It returns 0 for an
// empty cell. Fully covered cells use the density ramp; partially covered
// ones use a character whose ink sits where the shape is, so silhouettes
// keep crisp, readable outlines.
func PickChar(cov *[Subs]float64, shade float64) byte {
	total := 0.0
	for _, c := range cov {
		total += c
	}
	total /= Subs
	if total < 0.14 {
		return 0
	}
	if total > 0.82 {
		return RampChar(shade)
	}
	q := [4]float64{
		(cov[0] + cov[2]) / 2, // TL: rows 0-1, col 0
		(cov[1] + cov[3]) / 2, // TR
		(cov[4] + cov[6]) / 2, // BL: rows 2-3, col 0
		(cov[5] + cov[7]) / 2, // BR
	}
	bits := 0
	for i, v := range q {
		if v > 0.5 {
			bits |= 1 << (3 - i)
		}
	}
	switch bits {
	case 0b0000:
		if total > 0.3 {
			return ':'
		}
		return '.'
	}
	if ch := edgeChars[bits]; ch != 0 {
		return ch
	}
	return RampChar(shade * (0.45 + 0.5*total))
}
