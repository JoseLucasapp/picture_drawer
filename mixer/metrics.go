package mixer

import "math"

func rgbToHSV(r8, g8, b8 uint8) (h, s, v float64) {
	r := float64(r8) / 255.0
	g := float64(g8) / 255.0
	b := float64(b8) / 255.0

	max := math.Max(r, math.Max(g, b))
	min := math.Min(r, math.Min(g, b))
	v = max

	d := max - min
	if max == 0 {
		s = 0
	} else {
		s = d / max
	}

	if d == 0 {
		h = 0
	} else {
		switch max {
		case r:
			h = math.Mod((g-b)/d, 6)
		case g:
			h = (b-r)/d + 2
		default:
			h = (r-g)/d + 4
		}
		h *= 60
		if h < 0 {
			h += 360
		}
	}
	return h / 360.0, s, v
}

func rgbToLAB(r8, g8, b8 uint8) (L, a, b float64) {
	sr := func(u uint8) float64 {
		c := float64(u) / 255.0
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	r := sr(r8)
	g := sr(g8)
	bl := sr(b8)

	X := 0.4124564*r + 0.3575761*g + 0.1804375*bl
	Y := 0.2126729*r + 0.7151522*g + 0.0721750*bl
	Z := 0.0193339*r + 0.1191920*g + 0.9503041*bl

	Xn, Yn, Zn := 0.95047, 1.00000, 1.08883
	x, y, z := X/Xn, Y/Yn, Z/Zn

	f := func(t float64) float64 {
		if t > 0.008856 {
			return math.Cbrt(t)
		}
		return (7.787 * t) + (16.0 / 116.0)
	}
	fx, fy, fz := f(x), f(y), f(z)

	L = 116.0*fy - 16.0
	a = 500.0 * (fx - fy)
	b = 200.0 * (fy - fz)
	return
}
