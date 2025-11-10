package structs

import "image/color"

type Pix struct {
	X, Y int
	Col  color.NRGBA
	K1   float64
	K2   float64
	K3   float64
}
