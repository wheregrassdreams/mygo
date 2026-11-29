package gputest

import "github.com/egoist/mygo/internal/scene"

// ShaderMaskScene has clip masks the builder evaluates in the fragment
// shader instead of rasterizing (see gpu.Builder.ShaderMasks): a scroll
// body's edge fade over the whole page, a card's rounded clip around a
// preview that fades out at its foot, the two nested, and the same
// without the body's fade. Below them are the cases a rounded clip's
// corners reaching the scissor add: a rounded clip alone, one with two
// linear gradients, the empty state's ghost grid masked by a gradient of
// stops, and a rounded clip with stops. Inside them are the kinds of
// drawing a masked card holds: fills, gradients, an image, a shadow and
// glyphs, unmoved, moved by whole and by half pixels, and scaled. It is
// 320×1380.
func ShaderMaskScene() *scene.Scene {
	scene.FoldTranslations() // as package ui does
	s := &scene.Scene{Width: 320, Height: 1380, Clear: scene.Color{R: 246, G: 247, B: 249, A: 255}}
	// The empty state's ghost grid fades in and out along the gradient.
	s.Stops = append(s.Stops,
		scene.Stop{Color: scene.Color{}, At: 0},
		scene.Stop{Color: scene.Color{A: 255}, At: 0.18},
		scene.Stop{Color: scene.Color{A: 255}, At: 0.68},
		scene.Stop{Color: scene.Color{}, At: 1})
	ghostStops := [2]int32{0, 4}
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

	// A card alone, its rounded clip's corners reaching the scissor: the
	// mask is the rounded rectangle's coverage, with no gradient. Two of
	// its corners are square, so the mask mixes both coverage paths, and a
	// fill reaches past its edge to be cut at the rounded ones.
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 0, Y: 470, W: 320, H: 200}})
	add(scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 0, Y: 470, W: 320, H: 200}, Color: scene.Color{R: 232, G: 236, B: 242, A: 255}})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 20, Y: 480, W: 140, H: 170}, Radii: [4]float32{18, 0, 18, 0}})
	add(scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 14, Y: 474, W: 160, H: 184}, Color: scene.Color{R: 255, G: 255, B: 255, A: 255}})
	add(scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 40, Y: 500, W: 60, H: 50}, Color: scene.Color{R: 46, G: 164, B: 120, A: 255},
		Transform: scene.Translation(70, 525).Mul(scene.Rotation(20)).Mul(scene.Translation(-70, -525))})
	pop(2)

	// A rounded card under the body's fade and a fade of its own, both
	// linear gradients of two colors: their alphas multiply the rounded
	// coverage in the clips' order. The fill before the inner fade has the
	// rounded clip and the body's fade only.
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 0, Y: 690, W: 320, H: 220}})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 0, Y: 690, W: 320, H: 220}, Paint: scene.PaintLinear,
		Color: clear, Color2: black, Gradient: [4]float32{0, 690, 0, 910}})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 20, Y: 710, W: 140, H: 180}, Radii: r4(16)})
	add(scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 20, Y: 710, W: 140, H: 180}, Color: scene.Color{R: 250, G: 204, B: 21, A: 255}})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 20, Y: 710, W: 140, H: 180}, Paint: scene.PaintLinear,
		Color: black, Color2: clear, Gradient: [4]float32{0, 710, 0, 890}})
	add(scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 10, Y: 700, W: 160, H: 200}, Color: scene.Color{R: 37, G: 99, B: 235, A: 255}})
	add(scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 40, Y: 750, W: 60, H: 60}, Color: scene.Color{R: 220, G: 40, B: 40, A: 255},
		Transform: scene.Translation(70, 780).Mul(scene.Rotation(-25)).Mul(scene.Translation(-70, -780))})
	pop(4)

	// The empty state: the ghost grid fades in and out at its top and foot,
	// its mask a gradient of stops over four cards' silhouettes.
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 0, Y: 930, W: 320, H: 200}})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 20, Y: 930, W: 280, H: 200}})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 20, Y: 930, W: 280, H: 200}, Paint: scene.PaintLinearStops,
		Gradient: [4]float32{0, 930, 0, 1130}, Stops: ghostStops})
	for _, g := range []scene.Rect{
		{X: 20, Y: 940, W: 130, H: 80},
		{X: 170, Y: 940, W: 130, H: 60},
		{X: 20, Y: 1030, W: 130, H: 70},
		{X: 170, Y: 1010, W: 130, H: 90},
	} {
		add(scene.Op{Kind: scene.OpFill, Rect: g, Radii: r4(10), Color: scene.Color{R: 210, G: 214, B: 220, A: 120}})
	}
	add(scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 60, Y: 1060, W: 40, H: 30}, Radii: r4(6), Color: scene.Color{R: 180, G: 186, B: 196, A: 140},
		Transform: scene.Translation(80, 1075).Mul(scene.Rotation(15)).Mul(scene.Translation(-80, -1075))})
	pop(3)

	// A rounded card whose mask is its coverage times a gradient of stops,
	// in the other order: the rounded clip first, the stops after it.
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 0, Y: 1150, W: 320, H: 200}})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 20, Y: 1160, W: 140, H: 180}, Radii: r4(20)})
	add(scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 20, Y: 1160, W: 140, H: 180}, Paint: scene.PaintLinearStops,
		Gradient: [4]float32{0, 1160, 0, 1340}, Stops: ghostStops})
	add(scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 10, Y: 1150, W: 160, H: 200}, Color: scene.Color{R: 120, G: 200, B: 160, A: 255}})
	add(scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 50, Y: 1210, W: 60, H: 60}, Color: scene.Color{R: 30, G: 40, B: 90, A: 255},
		Transform: scene.Translation(80, 1240).Mul(scene.Rotation(10)).Mul(scene.Translation(-80, -1240))})
	pop(3)
	return s
}
