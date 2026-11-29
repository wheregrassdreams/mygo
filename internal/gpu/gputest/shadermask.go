package gputest

import "github.com/egoist/mygo/internal/scene"

// ShaderMaskScene has clip masks the builder evaluates in the fragment
// shader instead of rasterizing (see gpu.Builder.ShaderMasks): a scroll
// body's edge fade over the whole page, a card's rounded clip around a
// preview that fades out at its foot, the two nested, and the same
// without the body's fade. Inside them are the kinds of drawing a masked
// card holds: fills, a gradient, an image, a shadow and glyphs, unmoved,
// moved by whole and by half pixels, and scaled. It is 320×460.
func ShaderMaskScene() *scene.Scene {
	scene.FoldTranslations() // as package ui does
	s := &scene.Scene{Width: 320, Height: 460, Clear: scene.Color{R: 246, G: 247, B: 249, A: 255}}
	mask := scene.NewAtlas(1, 64, 64)
	s.MaskAtlas = mask
	pix := make([]byte, 8*8*4)
	for y := range 8 {
		for x := range 8 {
			i := (y*8 + x) * 4
			pix[i], pix[i+1], pix[i+2], pix[i+3] = byte(x*32), byte(y*32), 160, 255
		}
	}
	img := scene.NewImageRGBA(8, 8, pix)
	coverage := make([]byte, 4*4)
	for i := range coverage {
		coverage[i] = 255
	}
	gx, gy, _ := mask.Alloc(4, 4)
	mask.Put(gx, gy, 4, 4, coverage, 4)

	black, clear := scene.Color{A: 255}, scene.Color{}
	ink := scene.Color{R: 20, G: 24, B: 32, A: 255}
	r4 := func(v float32) [4]float32 { return [4]float32{v, v, v, v} }
	add := func(ops ...scene.Op) { s.Ops = append(s.Ops, ops...) }
	pop := func(n int) {
		for range n {
			add(scene.Op{Kind: scene.OpPopClip})
		}
	}
	content := func(x, y float32) {
		mid := scene.Translation(x+45, y+55)
		scaled := mid.Mul(scene.Scaling(1.2, 1.2)).Mul(scene.Translation(-(x + 45), -(y + 55)))
		add(
			scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: x + 5, Y: y + 5, W: 70, H: 30}, Color: scene.Color{R: 220, G: 40, B: 40, A: 255}},
			scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: x + 5, Y: y + 40, W: 70, H: 30}, Color: scene.Color{R: 37, G: 99, B: 235}, Color2: scene.Color{R: 250, G: 204, B: 21},
				Paint: scene.PaintLinear, Gradient: [4]float32{x + 5, y + 40, x + 75, y + 70}},
			scene.Op{Kind: scene.OpImage, Rect: scene.Rect{X: x + 10, Y: y + 75, W: 16, H: 16}, Image: img, Src: scene.Rect{W: 8, H: 8}},
			scene.Op{Kind: scene.OpShadow, Rect: scene.Rect{X: x + 40, Y: y + 72, W: 30, H: 20}, Radii: r4(5), Color: scene.Color{A: 120}, Blur: 6},
			// Moved by half a pixel, and scaled about the preview.
			scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: x + 5.5, Y: y + 95.25, W: 20, H: 12}, Color: ink, Transform: scene.Translation(0.5, 0.25)},
			scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: x + 45, Y: y + 55, W: 40, H: 40}, Radii: r4(8), Color: scene.Color{G: 160, B: 90, A: 255}, Transform: scaled},
		)
		start := int32(len(s.Glyphs))
		for i := range 2 {
			s.Glyphs = append(s.Glyphs, scene.Glyph{X: x + 8 + float32(i)*10, Y: y + 92, W: 8, H: 8,
				U: uint16(gx), V: uint16(gy), UW: 4, VH: 4, Color: ink})
		}
		add(scene.Op{Kind: scene.OpGlyphs, Start: start, End: int32(len(s.Glyphs))})
	}
	page := scene.Rect{X: 0, Y: 0, W: 320, H: 460}

	// The page, the body's fade from transparent at its top to opaque
	// lower, and the body's clip; the scroll-edge mask the diagnosis is
	// about.
	add(scene.Op{Kind: scene.OpPushClip, Rect: page})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 0, Y: 0, W: 320, H: 220}, Paint: scene.PaintLinear,
		Color: clear, Color2: black, Gradient: [4]float32{0, 0, 0, 200}})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 0, Y: 20, W: 320, H: 200}})
	// A card whose rounded clip holds a preview that fades out at its foot.
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 20, Y: 30, W: 130, H: 180}, Radii: r4(10)})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 40, Y: 50, W: 90, H: 140}, Paint: scene.PaintLinear,
		Color: black, Color2: clear, Gradient: [4]float32{0, 90, 0, 190}})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 40, Y: 50, W: 90, H: 140}})
	content(40, 50)
	pop(3) // the preview's clip, its fade, and the card
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 165, Y: 30, W: 130, H: 180}, Radii: r4(10)})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 185, Y: 50, W: 90, H: 140}, Paint: scene.PaintLinear,
		Color: black, Color2: clear, Gradient: [4]float32{0, 90, 0, 190}})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 185, Y: 50, W: 90, H: 140}})
	content(185, 50)
	pop(3) // the preview's clip, its fade, and the card
	pop(3) // the body's clip and its fade, and the page

	// Without the body's fade: one gradient, the card's preview's.
	add(scene.Op{Kind: scene.OpPushClip, Rect: page})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 20, Y: 240, W: 130, H: 180}, Radii: r4(10)})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 40, Y: 260, W: 90, H: 140}, Paint: scene.PaintLinear,
		Color: black, Color2: clear, Gradient: [4]float32{0, 300, 0, 400}})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 40, Y: 260, W: 90, H: 140}})
	content(40, 260)
	pop(2)
	pop(2)
	return s
}
