package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/transfer"
)

// TestDragQuery reads Context.Drag from the view before, during and after
// a drag, and for a press that never drags.
func TestDragQuery(t *testing.T) {
	var value any
	var ok bool
	tt := coreNewTester(func(c *context) {
		coreRow(c).Padding(10).Gap(20).Children(func() {
			coreBox(c).Size(80, 40).Label("Source").Drag("hello")
			coreBox(c).Size(80, 40).Label("Target")
		})
		// As a surface beside the source and the target reads it.
		value, ok = c.rt.public.Drag()
	}, 400, 200)
	// The source is at (10, 10, 80, 40), the target at (110, 10, 80, 40).
	if ok || value != nil {
		t.Fatalf("before any press: %v, %v", value, ok)
	}
	tt.Press(30, 30)
	if ok || value != nil {
		t.Fatalf("a press that has not moved: %v, %v", value, ok)
	}
	// Less than starts a drag.
	tt.Move(32, 31)
	if ok || value != nil {
		t.Fatalf("a press moved 2 DIPs: %v, %v", value, ok)
	}
	tt.Move(150, 30)
	if !ok || value != "hello" {
		t.Fatalf("a press moved 120 DIPs: %v, %v", value, ok)
	}
	// It stays a drag for the frames the press is down.
	tt.Frame()
	if !ok || value != "hello" {
		t.Fatalf("a frame while dragging: %v, %v", value, ok)
	}
	tt.Release(150, 30)
	if ok || value != nil {
		t.Fatalf("after the release: %v, %v", value, ok)
	}
	// A press held still is no drag, however many frames it lasts.
	tt.Press(30, 30)
	tt.Frame()
	tt.Frame()
	if ok || value != nil {
		t.Fatalf("a press held still: %v, %v", value, ok)
	}
	tt.Release(30, 30)
}

// TestDragCursor checks the cursor while a value drag is over a zone
// taking it, one refusing it, and after the release.
func TestDragCursor(t *testing.T) {
	tt := coreNewTester(func(c *context) {
		coreColumn(c).Padding(10).Gap(10).Children(func() {
			coreBox(c).Size(100, 30).Label("Source").Drag("hello").Cursor(CursorGrab)
			take := coreBox(c).Size(100, 30).Label("Take").Cursor(CursorCopy)
			coreDrop[string](take)
			coreDrop[int](coreBox(c).Size(100, 30).Label("Refuse"))
			own := coreBox(c).Size(100, 30).Label("Own").Cursor(CursorAlias)
			coreDrop[int](own)
		})
	}, 300, 300)
	// The boxes stack from (10, 10), 30 tall and 10 apart.
	if got := tt.Cursor(); got != CursorDefault {
		t.Fatalf("before any press the cursor is %v", got)
	}
	tt.Press(30, 25)
	tt.Move(31, 25)
	// A press that does not drag keeps its own cursor.
	if got := tt.Cursor(); got != CursorGrab {
		t.Fatalf("a press that does not drag shows %v, want %v", got, CursorGrab)
	}
	tt.Move(30, 65)
	if got := tt.Cursor(); got != CursorCopy {
		t.Fatalf("over a zone taking the value the cursor is %v, want %v", got, CursorCopy)
	}
	tt.Move(30, 105)
	if got := tt.Cursor(); got != CursorNotAllowed {
		t.Fatalf("over a zone refusing the value the cursor is %v, want %v", got, CursorNotAllowed)
	}
	// A refusing zone's own cursor wins over the not-allowed one.
	tt.Move(30, 145)
	if got := tt.Cursor(); got != CursorAlias {
		t.Fatalf("over a refusing zone setting a cursor the cursor is %v, want %v", got, CursorAlias)
	}
	// No zone under the pointer refuses it too.
	tt.Move(250, 250)
	if got := tt.Cursor(); got != CursorNotAllowed {
		t.Fatalf("over no zone the cursor is %v, want %v", got, CursorNotAllowed)
	}
	// Let go over the refusing zone, the pointer is back to its own.
	tt.Move(30, 105)
	tt.Release(30, 105)
	if got := tt.Cursor(); got != CursorDefault {
		t.Fatalf("after the release the cursor is %v, want %v", got, CursorDefault)
	}
}

// TestDragQueryNative checks that a drag the system carries counts too: one
// from this window, and a file dragged over it from another app.
func TestDragQueryNative(t *testing.T) {
	var value any
	var ok bool
	tt := coreNewTester(func(c *context) {
		coreBox(c).Size(100, 50).DragData(transfer.TextData("payload"))
		value, ok = c.rt.public.Drag()
	}, 200, 200)
	beginNativeDrag(tt)
	if !ok || value != nil {
		t.Fatalf("a native drag from the window: %v, %v", value, ok)
	}
	tt.h.finishDataDrag(transfer.Result{Operation: transfer.Copy})
	tt.Frame()
	if ok || value != nil {
		t.Fatalf("after the native drag finished: %v, %v", value, ok)
	}

	ok = false
	over := coreNewTester(func(c *context) {
		coreBox(c).Size(100, 100)
		_, ok = c.rt.public.Drag()
	}, 200, 200)
	d := &platform.DataDragEvent{Offer: transfer.Offer{Formats: []transfer.Format{transfer.Text}, Operations: transfer.Copy}}
	over.rt.event(platform.SurfaceEvent{Kind: platform.DataDragOver, X: 50, Y: 50, Drag: d})
	over.Frame()
	if !ok {
		t.Fatal("a file dragged over the window is no drag")
	}
	over.rt.event(platform.SurfaceEvent{Kind: platform.DataDragLeave})
	over.Frame()
	if ok {
		t.Fatal("the drag outlived the file dragged over the window")
	}
}
