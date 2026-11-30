package ui

import "testing"

// TestHoverGoesQuietWhileADragIsInFlight: a drag is a move, not a hover.
// While a value is in the hand, neither what it came from nor what it passes
// over shows a hover, and the hover comes back when the hand lets go.
func TestHoverGoesQuietWhileADragIsInFlight(t *testing.T) {
	var hover [3]bool
	tt := coreNewTester(func(c *context) {
		coreColumn(c).Padding(20).Gap(10).Children(func() {
			src := coreBox(c).Size(100, 40).Label("source").Drag("value")
			middle := coreBox(c).Size(100, 40).Label("middle")
			target := coreBox(c).Size(100, 40).Label("target")
			_, _ = coreDragOver[string](target)
			hover = [3]bool{src.Hovered(), middle.Hovered(), target.Hovered()}
		})
	}, 300, 300)
	tt.Frame()
	src, _ := tt.Find("source")
	target, _ := tt.Find("target")
	tt.Move(src.X+10, src.Y+10)
	tt.Frame()
	if !hover[0] {
		t.Fatalf("the source at rest: hover %v", hover)
	}
	tt.Press(src.X+10, src.Y+10)
	tt.Move(target.X+10, target.Y+10)
	if tt.rt.drag == nil {
		t.Fatal("the press did not start a drag")
	}
	tt.Frame()
	if hover != [3]bool{} {
		t.Fatalf("hover during the drag %v, want none", hover)
	}
	tt.Release(target.X+10, target.Y+10)
	tt.Frame()
	tt.Move(target.X+10, target.Y+10)
	tt.Frame()
	if !hover[2] || hover[0] || hover[1] {
		t.Fatalf("hover after the drag %v, want the target alone", hover)
	}
}

// TestADragLeavesThePointerItselfAlone: the gate is on the hover, not on the
// pointer. What marks where a drag would land keeps its box and its DragOver,
// for the drop target's highlight and the line that shows where it lands.
func TestADragLeavesThePointerItselfAlone(t *testing.T) {
	var quiet, hovered, over, dragOver bool
	tt := coreNewTester(func(c *context) {
		coreColumn(c).Padding(20).Gap(10).Children(func() {
			coreBox(c).Size(100, 40).Label("source").Drag("value")
			target := coreBox(c).Size(100, 40).Label("target")
			_, dragOver = coreDragOver[string](target)
			_, _, over = target.PointerPosition()
			hovered = target.Hovered()
			quiet = c.rt.hoverSuppressed()
		})
	}, 300, 300)
	tt.Frame()
	src, _ := tt.Find("source")
	target, _ := tt.Find("target")
	tt.Press(src.X+10, src.Y+10)
	tt.Move(target.X+10, target.Y+10)
	tt.Frame()
	if !quiet || !over || !dragOver {
		t.Fatalf("during the drag: quiet %v, over %v, dragOver %v", quiet, over, dragOver)
	}
	if hovered {
		t.Fatal("the target under the pointer hovers while a drag is in flight")
	}
	tt.Release(target.X+10, target.Y+10)
	tt.Frame()
	if quiet {
		t.Fatal("the window still reads a drag after the release")
	}
}
