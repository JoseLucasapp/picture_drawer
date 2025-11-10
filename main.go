package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/joselucasapp/picture_drawer/mixer"
)

func main() {
	var (
		targetPath = flag.String("target", "", "target image (e.g., obama.jpg)")
		sourcePath = flag.String("source", "", "source image (e.g., dog.jpg)")
		outPath    = flag.String("out", "out.png", "final file (png/jpg)")
		width      = flag.Int("w", 768, "width")
		height     = flag.Int("h", 768, "height")
		metric     = flag.String("metric", "luma", "luma|hsv|rgb")
		gifPath    = flag.String("gif", "", "optional GIF path")
		frames     = flag.Int("frames", 40, "number of GIF frames")
		delayMs    = flag.Int("delay", 40, "GIF frame delay (ms)")
		jpgQuality = flag.Int("jpgq", 92, "JPEG quality")
		pointSize  = flag.Int("point", 1, "pixel block size (1..3)")
	)
	flag.Parse()

	if *targetPath == "" || *sourcePath == "" {
		log.Fatal("usage: picture_drawer -target A.jpg -source B.jpg [-out out.png] [-gif out.gif]")
	}

	start := time.Now()
	targetImg, err := mixer.OpenAndResize(*targetPath, *width, *height)
	must(err)
	sourceImg, err := mixer.OpenAndResize(*sourcePath, *width, *height)
	must(err)
	fmt.Printf("images ready in %v\n", time.Since(start))

	tp := mixer.ExtractPixels(targetImg, *metric)
	sp := mixer.ExtractPixels(sourceImg, *metric)
	mixer.SortByKeys(tp)
	mixer.SortByKeys(sp)

	outFinal, err := mixer.MorphAndSave(tp, sp, *width, *height, *frames, *pointSize, *delayMs, *gifPath)
	must(err)

	must(mixer.SaveImage(outFinal, *outPath, *jpgQuality))
	fmt.Println("final image:", *outPath)
	if *gifPath != "" {
		fmt.Println("gif:", *gifPath)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
