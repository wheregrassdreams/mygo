package ui

import (
	"math"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
)

// A graded blur paints an element through its gradient mask: sharp where
// the mask is transparent, blurred where it is opaque. It flattens the
// element once, as much of it as shows, grown by the blur's reach, and
// grades that one layer: only the band the mask shows in is composited,
// blurred, and the rest of the box draws sharp from the same layer. So the
// element's content is painted once a frame and reaches the renderer as
// one image, while the blurs hold the band and the blur's reach around it
// rather than the whole element. When that layer is too large to hold what
// shows, it falls back to flattening the band alone and painting the rest
// as it is, as v0.10.0-muse.2 did.
//
// The settings below say whether the band is graded at all and how many
// blurs a graded blur blends. They are read while painting, so they may
// change between frames, and a window reading them from the environment
// gets the same page it had before the band when it asks for it.

const (
	// minGradedBlurLevels and maxGradedBlurLevels bound
	// SetGradedBlurLevels: the sharp content, then the blurred levels.
	minGradedBlurLevels, maxGradedBlurLevels = 2, 4
	// defaultGradedBlurLevels is what a graded blur blends unless set: the
	// sharp content, then its sigma at half and whole.
	defaultGradedBlurLevels = 3
)

// gradedBlurAngleTolerance is how far an angle may lie from an axis and
// still count as one, in degrees: a gradient set to 179.999 is an axis,
// and one a sliver off it is not, as the band it shows in would be a wedge
// the split cannot cut.
const gradedBlurAngleTolerance = 1e-3

var (
	gradedBlurLevels atomic.Int32
	gradedBlurBand   atomic.Bool
)

func init() {
	gradedBlurLevels.Store(defaultGradedBlurLevels)
	gradedBlurBand.Store(true)
	// MYGO_GRADED_BLUR_LEVELS is how many blurs a graded blur blends, 2 to
	// 4; MYGO_GRADED_BLUR_BAND is 0, false, off or no for the whole layer,
	// as it painted before the band.
	if v, ok := os.LookupEnv("MYGO_GRADED_BLUR_LEVELS"); ok {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			gradedBlurLevels.Store(int32(clampGradedBlurLevels(n)))
		}
	}
	if v, ok := os.LookupEnv("MYGO_GRADED_BLUR_BAND"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "0", "false", "off", "no":
			gradedBlurBand.Store(false)
		}
	}
}

// clampGradedBlurLevels returns n within the levels a graded blur takes.
func clampGradedBlurLevels(n int) int {
	return min(max(n, minGradedBlurLevels), maxGradedBlurLevels)
}

// SetGradedBlurLevels sets how many blurs a graded blur blends, the sharp
// content among them: 2 to 4, other values clamped. It is safe to call
// while painting, and the next frame paints with it.
func SetGradedBlurLevels(n int) { gradedBlurLevels.Store(int32(clampGradedBlurLevels(n))) }

// GradedBlurLevels returns how many blurs a graded blur blends, 2 to 4.
func GradedBlurLevels() int { return int(gradedBlurLevels.Load()) }

// SetGradedBlurBand has a graded blur flatten the element once and grade
// only the band its gradient shows in, drawing the rest sharp from that
// layer (true); or flatten the whole element through its layer and grade
// all of it (false), as it painted before the band (v0.10.0-muse.1). It is
// safe to call while painting, and the next frame paints with it.
func SetGradedBlurBand(on bool) { gradedBlurBand.Store(on) }

// GradedBlurBand reports whether a graded blur paints only the band its
// gradient shows in.
func GradedBlurBand() bool { return gradedBlurBand.Load() }

// gradedBlurBandRects returns the slab of box a graded blur shows in, and
// the parts of the box around it, for a band-limited paint: g runs along
// one of the axes (0 up, 90 right, 180 down, 270 left), without stops, and
// its alpha is above zero in a proper part of the box. The band's inner
// edge snaps to a whole pixel of scale, so the two paints meet on one
// grid; the box's own edges stay where the element is.
//
// ok is false when the whole box shows the blur, when none of it does, or
// when g is not an axis: the element paints through its whole layer then.
func gradedBlurBandRects(g LinearGradient, box Rect, scale float32) (band Rect, outside [2]Rect, ok bool) {
	if len(g.Stops) > 0 || g.Oklab || box.W <= 0 || box.H <= 0 {
		return Rect{}, [2]Rect{}, false
	}
	// The gradient's line, as paint's gradient reads the angle: u runs from
	// 0 at the box's edge the line starts from to 1 at the other, From at
	// u=0 and To at u=1, solid before Start and after End.
	var vertical bool
	var startX, startY, endX, endY float32
	cx, cy := box.X+box.W/2, box.Y+box.H/2
	switch axisAngle(g.Angle) {
	case 0: // up: u=0 at the bottom edge
		vertical = true
		startX, startY, endX, endY = cx, box.Y+box.H, cx, box.Y
	case 180: // down: u=0 at the top edge
		vertical = true
		startX, startY, endX, endY = cx, box.Y, cx, box.Y+box.H
	case 90: // right: u=0 at the left edge
		startX, startY, endX, endY = box.X, cy, box.X+box.W, cy
	case 270: // left: u=0 at the right edge
		startX, startY, endX, endY = box.X+box.W, cy, box.X, cy
	default:
		return Rect{}, [2]Rect{}, false
	}
	a0, a1 := float32(g.From.A)/255, float32(g.To.A)/255
	start, end := g.Start, g.End
	if start == 0 && end == 0 {
		end = 1
	}
	alpha := func(u float32) float32 {
		if start == end {
			if u < start {
				return a0
			}
			return a1
		}
		t := (u - start) / (end - start)
		return a0 + (a1-a0)*min(max(t, 0), 1)
	}
	const eps = 1e-6
	// Alpha is monotone along u: where it is above zero is one slab, from
	// an edge of the box to a boundary within it.
	var lo, hi float32
	switch from, to := alpha(0), alpha(1); {
	case from <= eps && to <= eps:
		// Nothing is blurred: the element paints sharp, whole.
		return Rect{}, [2]Rect{}, false
	case from > eps && to > eps:
		// The whole box is blurred: there is nothing to cut away.
		return Rect{}, [2]Rect{}, false
	case from > eps:
		lo, hi = 0, gradedBlurCrossing(a0, a1, start, end)
	default:
		lo, hi = gradedBlurCrossing(a0, a1, start, end), 1
	}
	lo, hi = min(max(lo, 0), 1), min(max(hi, 0), 1)
	if hi-lo <= eps {
		return Rect{}, [2]Rect{}, false
	}
	// The band runs from the u=0 edge to the boundary, or from the boundary
	// to the u=1 edge, as the blur shows from one side of the box; only the
	// boundary is snapped.
	snap := func(v float32) float32 {
		if scale <= 0 {
			return v
		}
		return float32(math.Round(float64(v*scale))) / scale
	}
	if vertical {
		ya := startY + lo*(endY-startY)
		yb := startY + hi*(endY-startY)
		if lo > eps {
			ya = snap(ya)
		} else {
			yb = snap(yb)
		}
		y0, y1 := max(min(ya, yb), box.Y), min(max(ya, yb), box.Y+box.H)
		if y1 <= y0 {
			return Rect{}, [2]Rect{}, false
		}
		band = Rect{X: box.X, Y: y0, W: box.W, H: y1 - y0}
		return band, [2]Rect{
			{X: box.X, Y: box.Y, W: box.W, H: y0 - box.Y},
			{X: box.X, Y: y1, W: box.W, H: box.Y + box.H - y1},
		}, true
	}
	xa := startX + lo*(endX-startX)
	xb := startX + hi*(endX-startX)
	if lo > eps {
		xa = snap(xa)
	} else {
		xb = snap(xb)
	}
	x0, x1 := max(min(xa, xb), box.X), min(max(xa, xb), box.X+box.W)
	if x1 <= x0 {
		return Rect{}, [2]Rect{}, false
	}
	band = Rect{X: x0, Y: box.Y, W: x1 - x0, H: box.H}
	return band, [2]Rect{
		{X: box.X, Y: box.Y, W: x0 - box.X, H: box.H},
		{X: x1, Y: box.Y, W: box.X + box.W - x1, H: box.H},
	}, true
}

// gradedBlurCrossing returns where along u the gradient's alpha reaches
// zero, between its solid ends.
func gradedBlurCrossing(a0, a1, start, end float32) float32 {
	if a0 == a1 {
		return start
	}
	t := a0 / (a0 - a1)
	return start + min(max(t, 0), 1)*(end-start)
}

// axisAngle returns how angle, in degrees, lies on an axis: 0, 90, 180 or
// 270; and -1 when it does not.
func axisAngle(angle float32) int {
	a := math.Mod(float64(angle), 360)
	if a < 0 {
		a += 360
	}
	for _, axis := range []int{0, 90, 180, 270} {
		if math.Abs(a-float64(axis)) < gradedBlurAngleTolerance {
			return axis
		}
	}
	return -1
}

// gradedBandPaint is the band a graded blur paints: band is the slab of
// the element's box its gradient shows in, outside the parts of the box
// around it, and layer the band grown by the blur's reach, where the
// element's one layer holds it (paintEffectArea sets layer).
type gradedBandPaint struct {
	band    Rect
	outside [2]Rect
	layer   Rect
}

// gradedBand returns the band of e a graded blur paints, and the parts of
// its box around it, when it paints one: a blur with a gradient mask along
// an axis, of an element nothing fades, dims, caches, or shows a web view
// through, as the collection home's scroll edge is. It is false when the
// element has to paint whole through its layer instead, as every graded
// blur painted before the band.
func (p *Painter) gradedBand(e *node) (g gradedBandPaint, ok bool) {
	if !GradedBlurBand() || e.effect != nil || e.cache != nil || e.blur <= 0 || e.blurMask == nil ||
		e.effecting || e.webView != nil || e.fade() < 1 || p.opacity*e.fade() < 1 {
		return gradedBandPaint{}, false
	}
	if e.flags&flagDisabled != 0 && !e.undimmed && !p.Theme().DisableAutoDimming {
		return gradedBandPaint{}, false
	}
	band, outside, ok := gradedBlurBandRects(*e.blurMask, Rect{e.x, e.y, e.w, e.h}, p.scale)
	if !ok {
		return gradedBandPaint{}, false
	}
	return gradedBandPaint{band: band, outside: outside}, true
}
