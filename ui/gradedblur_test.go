package ui

import (
	"fmt"
	"image"
	"math"
	"testing"

	"github.com/egoist/mygo/internal/scene"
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

// canvasScenes returns the scenes of the canvases a frame drew, whose ops
// are what its layer and its graded blur composite painted.
func canvasScenes(s *scene.Scene) []*scene.Scene {
	out := make([]*scene.Scene, 0, len(s.Canvases))
	for _, c := range s.Canvases {
		if c != nil && c.Scene != nil {
			out = append(out, c.Scene)
		}
	}
	return out
}

// TestGradedBlurPaintsItsContentOnce pins that the element's content is
// painted once a frame, whichever way the band paints: the element
// flattens into one layer and the band and the rest draw from it, rather
// than the rest painting the element again as it is. A box straddles the
// band's inner edge, so a paint that runs the children twice meets it
// twice.
func TestGradedBlurPaintsItsContentOnce(t *testing.T) {
	g := LinearGradient{Angle: 180, From: RGB(0, 0, 0), To: Transparent, Start: 0, End: 0.3}
	prev := GradedBlurBand()
	t.Cleanup(func() { SetGradedBlurBand(prev) })
	for _, band := range []bool{true, false} {
		t.Run(fmt.Sprintf("band=%v", band), func(t *testing.T) {
			SetGradedBlurBand(band)
			painted := 0
			page := func(c *Context) {
				Column(c).Fill().Background(gradedBlurPaper).Children(func() {
					body := Column(c).Height(240).FillWidth().GradedBlur(6, g)
					body.Children(func() {
						// The band is the top 30% of the body, 72 DIPs: the
						// box runs from 60 to 84, in the band's reach and
						// out of it.
						Box(c).Height(60).FillWidth()
						Box(c).Height(24).FillWidth().Background(RGB(32, 32, 32)).
							Draw(func(p *Painter, r Rect) { painted++ })
					})
				})
			}
			tt := NewTester(page, 200, 300)
			tt.Frame()
			painted = 0
			tt.Frame()
			if painted != 1 {
				t.Fatalf("the child painted %d times in a frame, want once", painted)
			}
		})
	}
}

// TestGradedBlurBandIsTheOnlyBlurredRegion pins where the blur reads and
// draws: every image drawn blurred is the band grown by the blur's reach,
// never the element's layer, and the element's children are not painted
// into the frame again, so the rest of the box draws sharp from the layer.
func TestGradedBlurBandIsTheOnlyBlurredRegion(t *testing.T) {
	g := LinearGradient{Angle: 180, From: RGB(0, 0, 0), To: Transparent, Start: 0, End: 0.3}
	const w, h, blur = 320, 400, 6
	prev := GradedBlurBand()
	SetGradedBlurBand(true)
	t.Cleanup(func() { SetGradedBlurBand(prev) })
	tt := NewTester(gradedBlurScene(g), w, h)
	tt.Frame()
	scale := tt.h.scale
	band, _, ok := gradedBlurBandRects(g, Rect{X: 0, Y: 0, W: w, H: h}, scale)
	if !ok {
		t.Fatal("no band")
	}
	const reach = 3 * blur
	bandLayer := Rect{band.X - reach, band.Y - reach, band.W + 2*reach, band.H + 2*reach}
	_, _, bw, bh := pixelArea(bandLayer, scale)
	var blurred, blurredArea int
	for _, s := range append([]*scene.Scene{&tt.rt.scene}, canvasScenes(&tt.rt.scene)...) {
		for i := range s.Ops {
			op := &s.Ops[i]
			if op.Kind != scene.OpImage || op.Blur <= 0 {
				continue
			}
			blurred++
			if op.Rect.W > float32(bw) || op.Rect.H > float32(bh) {
				t.Fatalf("a blurred image covers %.0f×%.0f, want at most %d×%d: the band and the blur's reach",
					op.Rect.W, op.Rect.H, bw, bh)
			}
			blurredArea += int(op.Rect.W * op.Rect.H)
		}
	}
	if blurred == 0 {
		t.Fatal("nothing was blurred")
	}
	if want := bw * bh * (GradedBlurLevels() - 1); blurredArea > want {
		t.Fatalf("the levels blur %d pixels, want at most %d: the band's layer per level", blurredArea, want)
	}
	// The children's rules are in the element's layer, not painted into
	// the frame again.
	rules := func(s *scene.Scene) (n int) {
		for i := range s.Ops {
			if op := &s.Ops[i]; op.Kind == scene.OpFill && op.Color == RGB(32, 32, 32).scene() {
				n++
			}
		}
		return n
	}
	if n := rules(&tt.rt.scene); n != 0 {
		t.Fatalf("the frame paints %d of the element's rules itself, want none: the rest draws from its layer", n)
	}
	inLayer := 0
	for _, s := range canvasScenes(&tt.rt.scene) {
		inLayer += rules(s)
	}
	if inLayer == 0 {
		t.Fatal("no layer holds the element's rules")
	}
	// The frame reaches the renderer with about the ops of the
	// whole-element path, not one per child: the children are in the
	// layer. An element painted again as it is (v0.10.0-muse.2's band)
	// would put each of them among the frame's own draws.
	draws := func(band bool) int {
		prev := GradedBlurBand()
		SetGradedBlurBand(band)
		t.Cleanup(func() { SetGradedBlurBand(prev) })
		tt := NewTester(gradedBlurScene(g), w, h)
		tt.Frame()
		n := 0
		for i := range tt.rt.scene.Ops {
			switch op := &tt.rt.scene.Ops[i]; op.Kind {
			case scene.OpFill, scene.OpImage, scene.OpGlyphs, scene.OpShadow, scene.OpHole:
				n++
			}
		}
		return n
	}
	bandDraws, wholeDraws := draws(true), draws(false)
	if bandDraws > wholeDraws+2 {
		t.Fatalf("the band draws %d ops into the frame, want at most %d: the whole element's, and the band's image",
			bandDraws, wholeDraws+2)
	}
}

// TestGradedBlurBandKeepsThePixelsAtScale is the band's promise at the
// density a window draws at: one flattened layer, with the band composited
// from it and the rest drawn sharp from it, shows the same page as
// grading the whole element, within the tolerance the app's own test takes
// (max 2/255, under one percent of the pixels). The band's blur is read
// from the band's layer rather than the element's, whose down-sampling
// starts elsewhere, as v0.10.0-muse.2 did: the page here has more edges in
// its band than the app's, so it shows more of them.
func TestGradedBlurBandKeepsThePixelsAtScale(t *testing.T) {
	g := LinearGradient{Angle: 180, From: RGB(0, 0, 0), To: Transparent, Start: 0, End: 0.3}
	const w, h = 460, 340
	frame := func(band bool) *image.RGBA {
		prev := GradedBlurBand()
		SetGradedBlurBand(band)
		t.Cleanup(func() { SetGradedBlurBand(prev) })
		tt := NewTester(gradedBlurScene(g), w, h)
		tt.SetScale(2)
		tt.Frame()
		return tt.Image()
	}
	on, off := frame(true), frame(false)
	maxDiff, differing := diffPixels(on, off)
	t.Logf("band on/off at 2x: %d of %d pixels differ (%.3f%%), max %d/255",
		differing, w*h*4, 100*float64(differing)/float64(w*h*4), maxDiff)
	if maxDiff > 2 || differing > w*h*4/100 {
		t.Fatalf("the band changed %d pixels (%.3f%%), by up to %d/255, want at most 2/255 and 1%%",
			differing, 100*float64(differing)/float64(w*h*4), maxDiff)
	}
}

// TestGradedBlurBandDirections is the band on each axis: a gradient that
// shows at the top, the right, the left or the bottom of the element
// grades the same pixels whether the band is composited from the
// element's one layer or the whole element is flattened and graded.
func TestGradedBlurBandDirections(t *testing.T) {
	for _, tc := range []struct {
		name string
		g    LinearGradient
	}{
		{"top", LinearGradient{Angle: 180, From: RGB(0, 0, 0), To: Transparent, Start: 0, End: 0.3}},
		{"bottom", LinearGradient{Angle: 0, From: RGB(0, 0, 0), To: Transparent, Start: 0, End: 0.3}},
		{"right", LinearGradient{Angle: 90, From: RGB(0, 0, 0), To: Transparent, Start: 0, End: 0.3}},
		{"left", LinearGradient{Angle: 270, From: RGB(0, 0, 0), To: Transparent, Start: 0, End: 0.3}},
		{"inside", LinearGradient{Angle: 180, From: Transparent, To: RGB(0, 0, 0), Start: 0.4, End: 0.9}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			on := gradedBlurFrame(t, gradedBlurScene(tc.g), 320, 240, true)
			off := gradedBlurFrame(t, gradedBlurScene(tc.g), 320, 240, false)
			if maxDiff, differing := diffPixels(on, off); maxDiff > 2 || differing > 320*240/100 {
				t.Fatalf("the band changed %d pixels, by up to %d/255", differing, maxDiff)
			}
		})
	}
}
