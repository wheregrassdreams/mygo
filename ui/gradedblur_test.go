package ui

import (
	"image"
	"math"
	"testing"
)

// gradedBlurPaper is the page the graded blur tests paint on.
var gradedBlurPaper = RGB(251, 251, 251)

// gradedBlurScene paints a page whose top edge is graded-blurred: rules at
// the top, under the band, and rows of text and blocks below it, where the
// rest of the element paints as it is.
func gradedBlurScene(g LinearGradient) func(c *Context) {
	return func(c *Context) {
		Column(c).Fill().Background(gradedBlurPaper).Children(func() {
			body := Column(c).Fill().GradedBlur(6, g)
			body.Children(func() {
				for i := 0; i < 6; i++ {
					Box(c).Height(2).FillWidth().Background(RGB(32, 32, 32))
					Box(c).Height(6).FillWidth().Background(gradedBlurPaper)
				}
				Text(c, "The page below the band keeps its own pixels.").FontSize(12)
				for i := 0; i < 8; i++ {
					Box(c).Height(10).FillWidth().Background(RGB(120, 120, 120))
					Box(c).Height(6).FillWidth().Background(gradedBlurPaper)
				}
			})
		})
	}
}

// gradedBlurFrame renders scene at w×h with the band on or off.
func gradedBlurFrame(t *testing.T, scene func(c *Context), w, h int, band bool) *image.RGBA {
	t.Helper()
	SetGradedBlurBand(band)
	t.Cleanup(func() { SetGradedBlurBand(true) })
	tt := NewTester(scene, w, h)
	tt.Frame()
	return tt.Image()
}

// diffPixels returns the largest channel difference between a and b, and
// how many pixels differ at all.
func diffPixels(a, b *image.RGBA) (maxDiff, differing int) {
	ra, rb := a.Rect, b.Rect
	if ra != rb {
		return 255, ra.Dx() * ra.Dy()
	}
	for y := ra.Min.Y; y < ra.Max.Y; y++ {
		for x := ra.Min.X; x < ra.Max.X; x++ {
			p, q := a.RGBAAt(x, y), b.RGBAAt(x, y)
			d := 0
			for _, c := range [][2]uint8{{p.R, q.R}, {p.G, q.G}, {p.B, q.B}, {p.A, q.A}} {
				d = max(d, int(abs32(float32(c[0])-float32(c[1]))))
			}
			if d > 0 {
				differing++
			}
			maxDiff = max(maxDiff, d)
		}
	}
	return maxDiff, differing
}

// TestGradedBlurBandKeepsThePixels is the band's promise: painting the
// band through its layer and the rest as it is shows the same page as
// flattening the whole element, which is what the band replaced, at both
// sizes a window takes.
func TestGradedBlurBandKeepsThePixels(t *testing.T) {
	g := LinearGradient{Angle: 180, From: RGB(0, 0, 0), To: Transparent, Start: 0, End: 0.3}
	for _, size := range []struct {
		name string
		w, h int
	}{
		{"small", 320, 240},
		{"large", 900, 680},
	} {
		t.Run(size.name, func(t *testing.T) {
			on := gradedBlurFrame(t, gradedBlurScene(g), size.w, size.h, true)
			off := gradedBlurFrame(t, gradedBlurScene(g), size.w, size.h, false)
			maxDiff, differing := diffPixels(on, off)
			if maxDiff != 0 {
				t.Fatalf("the band changed %d pixels of %d, by up to %d/255", differing, size.w*size.h, maxDiff)
			}
		})
	}
}

// TestGradedBlurBandStillBlurs: the band still loses its focus, and the
// page below it is untouched, as the rule it replaced painted.
func TestGradedBlurBandStillBlurs(t *testing.T) {
	g := LinearGradient{Angle: 180, From: RGB(0, 0, 0), To: Transparent, Start: 0, End: 0.3}
	const w, h = 320, 240
	blurred := gradedBlurFrame(t, gradedBlurScene(g), w, h, true)
	sharp := gradedBlurFrame(t, func(c *Context) {
		Column(c).Fill().Background(gradedBlurPaper).Children(func() {
			body := Column(c).Fill()
			body.Children(func() {
				for i := 0; i < 6; i++ {
					Box(c).Height(2).FillWidth().Background(RGB(32, 32, 32))
					Box(c).Height(6).FillWidth().Background(gradedBlurPaper)
				}
				Text(c, "The page below the band keeps its own pixels.").FontSize(12)
				for i := 0; i < 8; i++ {
					Box(c).Height(10).FillWidth().Background(RGB(120, 120, 120))
					Box(c).Height(6).FillWidth().Background(gradedBlurPaper)
				}
			})
		})
	}, w, h, true)
	// The band is the top 30% of the page: the rules there spread their ink
	// into the paper beside them, while below it both paint the same.
	band := int(0.3 * h)
	changed := 0
	for y := 0; y < band; y++ {
		for x := 0; x < w; x++ {
			if blurred.RGBAAt(x, y) != sharp.RGBAAt(x, y) {
				changed++
			}
		}
	}
	if changed < band*w/20 {
		t.Fatalf("the band changed %d of its %d pixels: the blur is gone", changed, band*w)
	}
	for y := band + 1; y < h; y++ {
		for x := 0; x < w; x++ {
			if p, q := blurred.RGBAAt(x, y), sharp.RGBAAt(x, y); p != q {
				t.Fatalf("below the band at (%d, %d) is %v, want %v", x, y, p, q)
			}
		}
	}
}

// TestGradedBlurBandRects pins the geometry: the band is the slab where the
// gradient's alpha is above zero, from the box's own edge, and the rest of
// the box is what the element paints as it is.
func TestGradedBlurBandRects(t *testing.T) {
	box := Rect{X: 10, Y: 20, W: 200, H: 300}
	opaque := RGB(0, 0, 0)
	clear := Transparent
	for _, tc := range []struct {
		name string
		g    LinearGradient
		band Rect
		rest Rect // the part of the box outside the band
	}{
		{
			"down to a third",
			LinearGradient{Angle: 180, From: opaque, To: clear, Start: 0, End: 1.0 / 3},
			Rect{X: 10, Y: 20, W: 200, H: 100},
			Rect{X: 10, Y: 120, W: 200, H: 200},
		},
		{
			"up from a quarter",
			LinearGradient{Angle: 0, From: opaque, To: clear, Start: 0, End: 0.25},
			Rect{X: 10, Y: 245, W: 200, H: 75},
			Rect{X: 10, Y: 20, W: 200, H: 225},
		},
		{
			"right from a fifth",
			LinearGradient{Angle: 90, From: opaque, To: clear, Start: 0, End: 0.2},
			Rect{X: 10, Y: 20, W: 40, H: 300},
			Rect{X: 50, Y: 20, W: 160, H: 300},
		},
		{
			"left from a fifth",
			LinearGradient{Angle: 270, From: opaque, To: clear, Start: 0, End: 0.2},
			Rect{X: 170, Y: 20, W: 40, H: 300},
			Rect{X: 10, Y: 20, W: 160, H: 300},
		},
		{
			"down from the other side",
			LinearGradient{Angle: 180, From: clear, To: opaque, Start: 0.25, End: 0.75},
			Rect{X: 10, Y: 95, W: 200, H: 225},
			Rect{X: 10, Y: 20, W: 200, H: 75},
		},
		{
			"a start and an end reversed",
			LinearGradient{Angle: 180, From: clear, To: opaque, Start: 0.75, End: 0.25},
			Rect{X: 10, Y: 20, W: 200, H: 225},
			Rect{X: 10, Y: 245, W: 200, H: 75},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			band, outside, ok := gradedBlurBandRects(tc.g, box, 1)
			if !ok {
				t.Fatal("no band, want one")
			}
			if band != tc.band {
				t.Fatalf("band = %+v, want %+v", band, tc.band)
			}
			var rest [2]Rect
			n := 0
			for _, r := range outside {
				if r.W > 0 && r.H > 0 {
					rest[n] = r
					n++
				}
			}
			if n != 1 || rest[0] != tc.rest {
				t.Fatalf("outside the band = %+v, want %+v", rest[:n], tc.rest)
			}
		})
	}
}

// TestGradedBlurBandFallsBack: a gradient the split cannot cut, or one that
// blurs the whole box, paints as it always did, pixel for pixel.
func TestGradedBlurBandFallsBack(t *testing.T) {
	opaque := RGB(0, 0, 0)
	const w, h = 200, 160
	for _, tc := range []struct {
		name string
		g    LinearGradient
	}{
		{"a diagonal", LinearGradient{Angle: 45, From: opaque, To: Transparent, Start: 0, End: 0.3}},
		{"stops", LinearGradient{Angle: 180, Stops: []GradientStop{{opaque, 0}, {Transparent, 0.3}}}},
		{"the whole box", LinearGradient{Angle: 180, From: opaque, To: RGB(0, 0, 0), Start: 0, End: 1}},
		{"no alpha", LinearGradient{Angle: 180, From: Transparent, To: Transparent}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			on := gradedBlurFrame(t, gradedBlurScene(tc.g), w, h, true)
			off := gradedBlurFrame(t, gradedBlurScene(tc.g), w, h, false)
			if maxDiff, differing := diffPixels(on, off); maxDiff != 0 {
				t.Fatalf("the band changed %d pixels, by up to %d/255, where it does not apply", differing, maxDiff)
			}
		})
	}
}

// TestGradedBlurLevels paints 2, 3 and 4 levels of the same sigma: each
// shows a page, and the band is blurred at every one.
func TestGradedBlurLevels(t *testing.T) {
	g := LinearGradient{Angle: 180, From: RGB(0, 0, 0), To: Transparent, Start: 0, End: 0.3}
	prev := GradedBlurLevels()
	t.Cleanup(func() { SetGradedBlurLevels(prev) })
	sharp := gradedBlurFrame(t, func(c *Context) {
		Column(c).Fill().Background(gradedBlurPaper).Children(func() {
			body := Column(c).Fill()
			body.Children(func() {
				for i := 0; i < 6; i++ {
					Box(c).Height(2).FillWidth().Background(RGB(32, 32, 32))
					Box(c).Height(6).FillWidth().Background(gradedBlurPaper)
				}
			})
		})
	}, 200, 160, true)
	for _, levels := range []int{2, 3, 4} {
		SetGradedBlurLevels(levels)
		if got := GradedBlurLevels(); got != levels {
			t.Fatalf("GradedBlurLevels = %d after setting %d", got, levels)
		}
		img := gradedBlurFrame(t, gradedBlurScene(g), 200, 160, true)
		// A level paints the band: some of it differs from the sharp page.
		changed := 0
		for y := 0; y < 48; y++ {
			for x := 0; x < 200; x++ {
				if img.RGBAAt(x, y) != sharp.RGBAAt(x, y) {
					changed++
				}
			}
		}
		if changed == 0 {
			t.Fatalf("levels=%d painted the band sharp", levels)
		}
	}
}

// TestGradedBlurSettings: the levels take 2 to 4, clamped, and the band
// reads back what it is set to.
func TestGradedBlurSettings(t *testing.T) {
	prevLevels, prevBand := GradedBlurLevels(), GradedBlurBand()
	t.Cleanup(func() { SetGradedBlurLevels(prevLevels); SetGradedBlurBand(prevBand) })
	for _, tc := range []struct{ set, want int }{
		{1, minGradedBlurLevels}, {0, minGradedBlurLevels}, {-3, minGradedBlurLevels},
		{2, 2}, {3, 3}, {4, 4},
		{5, maxGradedBlurLevels}, {99, maxGradedBlurLevels},
	} {
		SetGradedBlurLevels(tc.set)
		if got := GradedBlurLevels(); got != tc.want {
			t.Fatalf("SetGradedBlurLevels(%d) = %d, want %d", tc.set, got, tc.want)
		}
	}
	for _, on := range []bool{false, true, false} {
		SetGradedBlurBand(on)
		if got := GradedBlurBand(); got != on {
			t.Fatalf("SetGradedBlurBand(%v) = %v", on, got)
		}
	}
}

// TestGradedBlurBandSnapsToOneGrid: the boundary between the band and the
// rest lands on a whole pixel of the window's scale, so that the two paints
// meet without a seam or an overlap.
func TestGradedBlurBandSnapsToOneGrid(t *testing.T) {
	box := Rect{X: 0, Y: 0, W: 100, H: 101}
	g := LinearGradient{Angle: 180, From: RGB(0, 0, 0), To: Transparent, Start: 0, End: 0.333}
	for _, scale := range []float32{1, 2, 1.5} {
		band, outside, ok := gradedBlurBandRects(g, box, scale)
		if !ok {
			t.Fatalf("scale %v: no band", scale)
		}
		want := float32(math.Round(float64(0.333*101*float64(scale)))) / scale
		if math.Abs(float64(band.Y+band.H-want)) > 1e-5 {
			t.Fatalf("scale %v: the boundary is at %v, want %v", scale, band.Y+band.H, want)
		}
		if outside[0].H+band.H+outside[1].H != box.H {
			t.Fatalf("scale %v: %v + %v + %v is not the box's height %v",
				scale, outside[0].H, band.H, outside[1].H, box.H)
		}
	}
}

// TestGradedBlurBandFitsTheLayer: a page taller than an effect's bitmap
// paints its band, which fits, through the layer, where flattening the
// whole page would have given up and painted it sharp. It is what tells the
// band is really painted, and not only that the pixels match.
func TestGradedBlurBandFitsTheLayer(t *testing.T) {
	if testing.Short() {
		t.Skip("a page taller than an effect's bitmap")
	}
	g := LinearGradient{Angle: 180, From: RGB(0, 0, 0), To: Transparent, Start: 0, End: 0.3}
	const w, h = 200, maxEffectLayer + 200
	scene := func(blur bool) func(c *Context) {
		return func(c *Context) {
			Column(c).Fill().Background(gradedBlurPaper).Children(func() {
				body := Column(c).Height(float32(h)).MinHeight(0)
				if blur {
					body = body.GradedBlur(6, g)
				}
				body.Children(func() {
					for i := 0; i < 6; i++ {
						Box(c).Height(2).FillWidth().Background(RGB(32, 32, 32))
						Box(c).Height(6).FillWidth().Background(gradedBlurPaper)
					}
				})
			})
		}
	}
	tt := NewTester(scene(true), w, h)
	tt.Frame()
	blurred := tt.Image()
	SetGradedBlurBand(false)
	t.Cleanup(func() { SetGradedBlurBand(true) })
	tt = NewTester(scene(true), w, h)
	tt.Frame()
	flat := tt.Image()
	// Through the band, the rules at the top spread their ink; flattened,
	// the page is too large to render apart, so it paints sharp and they do
	// not.
	spread := 0
	for x := 0; x < w; x++ {
		// The paper between the first two rules: darker under the blur.
		if blurred.RGBAAt(x, 5).R < flat.RGBAAt(x, 5).R-4 {
			spread++
		}
	}
	if spread < w/4 {
		t.Fatalf("the band spread its ink on %d of %d columns: it painted sharp", spread, w)
	}
}

// TestGradedBlurBandKeepsThePainterClip: a band-limited graded blur leaves
// the painter's clip where it found it, so that what paints after it, as a
// sibling below, is not cut away by the part the band left to the element.
// The element carries no mask of its own, whose clip would have restored it.
func TestGradedBlurBandKeepsThePainterClip(t *testing.T) {
	g := LinearGradient{Angle: 180, From: RGB(0, 0, 0), To: Transparent, Start: 0, End: 0.4}
	marked := RGB(220, 40, 40)
	scene := func(c *Context) {
		Column(c).Fill().Background(gradedBlurPaper).Children(func() {
			body := Box(c).Height(100).FillWidth().GradedBlur(6, g)
			body.Children(func() {
				Box(c).Height(4).FillWidth().Background(RGB(32, 32, 32))
			})
			Box(c).Height(50).FillWidth()
			Box(c).Height(40).FillWidth().Background(marked)
		})
	}
	SetGradedBlurBand(true)
	t.Cleanup(func() { SetGradedBlurBand(true) })
	tt := NewTester(scene, 120, 200)
	tt.Frame()
	if got := tt.Image().RGBAAt(60, 160); got.R != marked.R || got.G != marked.G || got.B != marked.B {
		t.Fatalf("the sibling below the band paints %v, want %v: the band left its clip behind", got, marked)
	}
}
