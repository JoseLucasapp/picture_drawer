package mixer

import (
	"fmt"
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/image/draw"

	"github.com/joselucasapp/picture_drawer/structs"
)

func OpenAndResize(path string, w, h int) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decoding %s: %w", path, err)
	}

	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Over, nil)
	return dst, nil
}

func ExtractPixels(img image.Image, metric string) []structs.Pix {
	b := img.Bounds()
	out := make([]structs.Pix, 0, b.Dx()*b.Dy())

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r16, g16, b16, a16 := img.At(x, y).RGBA()
			r := uint8(r16 >> 8)
			g := uint8(g16 >> 8)
			bl := uint8(b16 >> 8)
			a := uint8(a16 >> 8)

			var k1, k2, k3 float64
			switch strings.ToLower(metric) {
			case "hsv":
				h, s, v := rgbToHSV(r, g, bl)
				k1, k2, k3 = v, h, s
			case "rgb":
				k1, k2, k3 = float64(r), float64(g), float64(bl)
			case "lab":
				L, A, B := rgbToLAB(r, g, bl)
				k1, k2, k3 = L, A, B

			default:
				y := 0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(bl)
				h, s, _ := rgbToHSV(r, g, bl)
				k1, k2, k3 = y, h, s
			}

			out = append(out, structs.Pix{
				X: x, Y: y,
				Col: color.NRGBA{R: r, G: g, B: bl, A: a},
				K1:  k1, K2: k2, K3: k3,
			})
		}
	}
	return out
}

func SortByKeys(p []structs.Pix) {
	sort.SliceStable(p, func(i, j int) bool {
		if p[i].K1 != p[j].K1 {
			return p[i].K1 < p[j].K1
		}
		if p[i].K2 != p[j].K2 {
			return p[i].K2 < p[j].K2
		}
		return p[i].K3 < p[j].K3
	})
}

func MapSourceToTarget(sortedTarget, sortedSource []structs.Pix, w, h int) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	n := len(sortedTarget)
	if len(sortedSource) < n {
		n = len(sortedSource)
	}
	for i := 0; i < n; i++ {
		dst := sortedTarget[i]
		src := sortedSource[i]
		out.Set(dst.X, dst.Y, src.Col)
	}
	return out
}

func SaveImage(img image.Image, outPath string, jpgQuality int) error {
	ext := strings.ToLower(filepath.Ext(outPath))
	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("creating %s: %w", outPath, err)
	}
	defer f.Close()

	switch ext {
	case ".jpg", ".jpeg":
		return jpeg.Encode(f, img, &jpeg.Options{Quality: jpgQuality})
	default:
		return png.Encode(f, img)
	}
}
func BuildGIF(frames []*image.NRGBA, delayMs int, hold int) *gif.GIF {
	fmt.Println("Building GIF...")
	if len(frames) == 0 {
		fmt.Println("No frames provided to BuildGIF — skipping GIF generation.")
		return &gif.GIF{}
	}
	anim := &gif.GIF{}
	appendFrame := func(img *image.NRGBA) {
		pal := image.NewPaletted(img.Bounds(), palette.Plan9)
		draw.FloydSteinberg.Draw(pal, pal.Bounds(), img, image.Point{})
		anim.Image = append(anim.Image, pal)
		anim.Delay = append(anim.Delay, delayMs/10)
	}
	for i := 0; i < hold; i++ {
		appendFrame(frames[0])
	}
	for _, fr := range frames {
		appendFrame(fr)
	}
	for i := 0; i < hold; i++ {
		appendFrame(frames[len(frames)-1])
	}
	return anim
}

func SaveGIF(g *gif.GIF, outPath string) error {
	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("creating %s: %w", outPath, err)
	}
	defer f.Close()
	return gif.EncodeAll(f, g)
}

func GenerateMorphFrames(sortedTarget, sortedSource []structs.Pix, w, h, steps, splatRadius int, fadeFactor float64, jitter int) []*image.NRGBA {
	if steps < 2 {
		steps = 2
	}
	if splatRadius < 1 {
		splatRadius = 1
	}
	if fadeFactor < 0 {
		fadeFactor = 0
	}
	if fadeFactor > 1 {
		fadeFactor = 1
	}
	if jitter < 0 {
		jitter = 0
	}

	n := len(sortedTarget)
	if len(sortedSource) < n {
		n = len(sortedSource)
	}

	frames := make([]*image.NRGBA, 0, steps)
	bounds := image.Rect(0, 0, w, h)

	gauss := func(dx, dy, r float64) float64 {
		if r <= 1 {
			return (1 - math.Abs(dx)) * (1 - math.Abs(dy))
		}
		sigma := float64(r) * 0.5
		return math.Exp(-(dx*dx + dy*dy) / (2 * sigma * sigma))
	}

	for f := 0; f < steps; f++ {
		lin := float64(f) / float64(steps-1)
		t := 0.5 - 0.5*math.Cos(math.Pi*lin)
		frame := image.NewNRGBA(bounds)

		underAlpha := float64(1.0-lin) * fadeFactor

		for i := 0; i < n; i++ {
			sx, sy := sortedSource[i].X, sortedSource[i].Y
			tx, ty := sortedTarget[i].X, sortedTarget[i].Y

			x := (1.0-t)*float64(sx) + t*float64(tx)
			y := (1.0-t)*float64(sy) + t*float64(ty)

			if jitter > 0 && f < steps-1 {
				x += float64((i*13+f*7)%(2*jitter+1) - jitter)
				y += float64((i*17+f*5)%(2*jitter+1) - jitter)
			}

			col := sortedSource[i].Col

			if underAlpha > 0 && 0 <= sx && sx < w && 0 <= sy && sy < h {
				bg := frame.NRGBAAt(sx, sy)
				bl := color.NRGBA{
					R: uint8(float64(col.R)*underAlpha + float64(bg.R)*(1-underAlpha)),
					G: uint8(float64(col.G)*underAlpha + float64(bg.G)*(1-underAlpha)),
					B: uint8(float64(col.B)*underAlpha + float64(bg.B)*(1-underAlpha)),
					A: 255,
				}
				frame.SetNRGBA(sx, sy, bl)
			}

			r := float64(splatRadius)
			minx := int(math.Floor(x - r))
			maxx := int(math.Ceil(x + r))
			miny := int(math.Floor(y - r))
			maxy := int(math.Ceil(y + r))

			for yy := miny; yy <= maxy; yy++ {
				if yy < 0 || yy >= h {
					continue
				}
				for xx := minx; xx <= maxx; xx++ {
					if xx < 0 || xx >= w {
						continue
					}
					wgt := gauss(float64(xx)-x, float64(yy)-y, r)
					if wgt <= 0 {
						continue
					}
					bg := frame.NRGBAAt(xx, yy)
					blend := func(fg, bg uint8, a float64) uint8 {
						return uint8(math.Round(a*float64(fg) + (1-a)*float64(bg)))
					}
					alpha := math.Min(1, wgt)
					frame.SetNRGBA(xx, yy, color.NRGBA{
						R: blend(col.R, bg.R, alpha),
						G: blend(col.G, bg.G, alpha),
						B: blend(col.B, bg.B, alpha),
						A: 255,
					})
				}
			}
		}
		frames = append(frames, frame)
	}
	return frames
}

func MorphAndSave(sortedTarget, sortedSource []structs.Pix, w, h int, steps, splatRadius, delayMs int, gifPath string) (*image.NRGBA, error) {
	frames := GenerateMorphFrames(sortedTarget, sortedSource, w, h, steps, splatRadius, 0.85, 1)
	if len(frames) == 0 {
		return image.NewNRGBA(image.Rect(0, 0, w, h)), nil
	}
	if gifPath != "" {
		anim := BuildGIF(frames, delayMs, 15)
		if len(anim.Image) > 0 {
			if err := SaveGIF(anim, gifPath); err != nil {
				return nil, err
			}
		}
	}
	last := frames[len(frames)-1]
	return last, nil
}
