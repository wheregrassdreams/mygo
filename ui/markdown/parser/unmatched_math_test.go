package parser

import "testing"

// firstBlock returns the document's first top-level block.
func firstBlock(d *Document) *Block {
	for i := range d.Children(0) {
		return d.Block(i)
	}
	return nil
}

// TestAnUnmatchedBracketOpensNoMathBlock pins that `\[` with no `\]` after it
// is escaped text in a finished source, as CommonMark reads it, while a
// streaming source may keep the block open for the close still coming.
func TestAnUnmatchedBracketOpensNoMathBlock(t *testing.T) {
	const src = "\\[not math] and **text**\n"
	d := New(ExtMath)
	d.Set(src)
	if b := firstBlock(d); b.Kind != Paragraph {
		t.Fatalf("finished source: first block %v, want a paragraph", b.Kind)
	}
	s := New(ExtMath)
	s.SetStreaming(true)
	s.Set(src)
	if b := firstBlock(s); b.Kind != MathBlock {
		t.Fatalf("streaming source: first block %v, want math", b.Kind)
	}
}
