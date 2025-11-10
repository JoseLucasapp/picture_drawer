# picture_drawer

Turn **image B** into **image A** by *reordering B’s pixels* so that A’s structure appears using only B’s colors.  
Think: “a dog picture gets shuffled and draws Obama’s face.”

This repository provides:
- A `structs.Pix` type to hold pixel data and sort keys
- A `mixer` package to:
  - open & resize images
  - extract pixels + compute sort keys
  - sort and map pixels (source → target)
  - save PNG/JPEG
  - optionally build a transition GIF

## How it works (TL;DR)
1. Resize target (A) and source (B) to the same size.
2. Compute a sorting key per pixel (`luma` / `hsv` / `rgb`).
3. Sort **source pixels** by that key.
4. Sort **target positions** by the same key.
5. Assign the i-th source pixel to the i-th target position.
6. Save the result (and optionally a GIF of the transition).

## Project Structure

- `structs/pix.go` — exported `Pix` struct (X, Y, Col, K1-K3).
- `mixer/mixer.go` — core image logic (open/resize, extract/sort/map, save, GIF).
- `mixer/metrics.go` — color utilities (`rgbToHSV`).

## Running

run.sh

## Requirements

- Go 1.21+
- `golang.org/x/image` for scaling & dithering

Install deps:

```bash
go mod tidy