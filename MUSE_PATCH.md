# Muse's MyGo fork

`github.com/wheregrassdreams/mygo` is upstream `github.com/egoist/mygo`
`v0.10.0` (`ebde9399`) plus the patches below, on branch `muse/v0.10.0`, tagged
`v0.10.0-muse.3`. Tags are published and never rewritten, so a patch leaves by
a revert commit, not by a rebase.

`v0.8.3-muse.7` (branch `muse/v0.8.3`, head `3c8fe6c4`) is kept as the
fallback: it is the v0.8.3 base the app pinned before this upgrade, and it is
what to go back to if v0.10.0 misbehaves. It is not moved or rewritten.

## Patches at `v0.10.0-muse.1`

The same five patches as `v0.8.3-muse.7`, rebased onto `v0.10.0`; the SHAs are
new because the base is.

| commit | patch | bucket |
| --- | --- | --- |
| `e2ef43fd` (`f4772136` test) | `GradedBlur`: grade an element's own pixels along a gradient mask | plugin/app-side |
| `6a73065e` | the wheel is offered to what lies under a sheet | PR-ready — not filed yet |
| `0634dfad` | a hover is not a drop target (`Context.HoverSuppressed`) | PR-ready — not filed yet |
| `aa196b60` | `Context.Drag()`; a refused drop shows `CursorNotAllowed` | PR-ready — not filed yet |
| `28ae2e1d` | linear gradient clip masks evaluated in the fragment shader | fork-bound: GPU shader masks |
| `696852ef` (`9272aba0`, `d7c0b5dd` tests) | rounded and `Stops` clip masks evaluated in the shader | fork-bound: GPU shader masks |

## Patches at `v0.10.0-muse.3`

The five patches listed above, and the graded blur, which now flattens an
element once and grades only its band.

### `GradedBlur`: one layer, the band blurred

`v0.10.0-muse.1` flattened the whole element into a canvas and blurred all of
it: its contents reached the renderer as one image, but the page paid for the
blur of its whole body. `v0.10.0-muse.2` (`9d09f370`) flattened only the band
its gradient shows in — the slab the mask's alpha is above zero in, grown by
the blur's reach, its inner edge snapped to a device pixel — and painted the
rest of the element as it is: it paid for the band's blur, but the element's
children were painted twice a frame, once directly and once into the band's
layer, and they reached the renderer as their own draws (3526 instances in
264 batches, against `muse.1`'s 27 in 8, on the collection home's harness).

`v0.10.0-muse.3` keeps both. The element flattens **once**, into one layer of
what shows of it (clipped to the window, grown by the blur's reach), and that
layer is graded: the band is composited from the layer — the content, then
the blurred levels masked to the gradient — and cut to the band, and the rest
of the box draws sharp from the same layer, not by painting the content
again. So the element's own content is painted once a frame and reaches the
renderer as one image, while only the band loses its focus.

When what shows of the element cannot fit in one layer — an effect's layer is
at most 8192 pixels a side, so a window taller than 4096 DIPs at 2× — it
falls back to `v0.10.0-muse.2`'s band-only paint: the band's layer, and the
rest painted as it is. That is the only path that paints content twice;
`TestGradedBlurBandFitsTheLayer` pins it.

Unchanged: an off-axis or stopped gradient, a fade, opacity, a `Cache` or a
web view falls back to the whole-element path (as at `muse.1`), as does
`MYGO_GRADED_BLUR_BAND=0`. `MYGO_GRADED_BLUR_LEVELS` (2 to 4, 3 by default)
is still how many blur levels a graded blur blends, so the level count can be
matched across tags; `ui.SetGradedBlurBand`/`ui.GradedBlurBand` and
`ui.SetGradedBlurLevels`/`ui.GradedBlurLevels` are the same two at runtime.

Measured on the collection home (30 cards, 900×680, scale 2, one CPU, a
whole-window software raster, 40 samples after 5 warm frames, CPU time p50,
median of six interleaved runs at scroll 10): `v0.10.0-muse.1` 244 ms,
`v0.10.0-muse.2` 163 ms, `v0.10.0-muse.3` 78 ms; the no-graded-blur control is
19 ms. At scroll 60 they are 253, 172 and 90 ms. In the same harness the
frame's draw ops go from 211 at `muse.2` back to 22 at `muse.3` (`muse.1` 17),
and the renderer's instances/batches from 3526/264 (`muse.2`) back to 28/9
(`muse.1` 27/8). The home's pixels are identical between `muse.1` and
`muse.3` at scroll 10; band on/off at 900×680 and 1600×1000, scroll 1/60/200,
differs in 0 of 612,000 and 0 of 1,600,000 pixels (`muse.2` differed in
0.16–0.24%, max 2/255).

| commit | patch | bucket |
| --- | --- | --- |
| `fcbce748` | `GradedBlur`: flatten the element once, and grade only its band | plugin/app-side |
| `9d09f370` | `GradedBlur`: paint its band, and paint the rest as it is (kept as the tag before this, and the fallback) | plugin/app-side |

It leaves for the app to keep, as the graded blur itself does: the band is
how the blur should paint, and the switches are for measuring it and for
falling back until the app no longer needs them.

Twelve commits from `v0.10.0`, 25 files, 2322 added / 53 removed lines of
hand-written code outside the three generated libraries; this tag's own
change is four files, 381 added / 83 removed. `f7daacdf` (`cmd/edgeplay`,
the window for judging the graded blur) is local tooling and is not carried
on this branch; it does not go upstream either.

## Two caveats about this tag

1. **The generated libraries were not made by `xcrun metal`.** `xcrun metal` is
   not available on this machine, so `internal/gpu/metal/shaderlib.go` and
   `plugins/glass/shaders_darwin.go` were produced through the renderer's own
   Metal compile path (`newLibraryWithSource`, the same compiler iOS uses at
   runtime) instead of `go generate ./internal/gpu/metal`, which shells out to
   Xcode's tools. The bytes are a valid Metal library and the recorded
   `shaderLibrarySum` matches this `shader.metal`, so everything loads and the
   pixel-identity tests pass — but a machine with Xcode that runs `go generate`
   will overwrite both files with a different encoding of the same shader.
   Doing that is expected and fine; regenerating is not a change to the patches.
2. **iOS still ships v0.10.0's ahead-of-time library.**
   `internal/gpu/metal/shaderlib_ios_gen.go` was not regenerated (it needs
   Xcode's `iphoneos`/`iphonesimulator` SDKs, not just the macOS one), so it
   carries `v0.10.0`'s two libraries and the sum `4aa49106…`. Since
   `compiledLibrary()` compares `shaderLibrarySum` with the source's SHA-256 and
   this `shader.metal` no longer matches, iOS ignores the embedded library and
   compiles `shader.metal` at startup — correct pixels, about 0.1 s on the first
   draw. Regenerate it on a machine with Xcode to get the ahead-of-time library
   back; until then the app is right but iOS starts cold.

## Removed

- `72f523c8` "ui: let a wheel's up and down scroll a strip across" — reverted
  in `v0.8.3-muse.7` and not carried here. Muse scrolls its strip in
  `native/nativeui/workbench/features/tabs/view.go` (`scrollStrip`), which
  does two things the core patch did not: a trackpad's vertical delta stays
  with the page when it is precise and has no dx, and a strip with nowhere to
  go (`MaxX <= 0`) leaves the event alone. The app's
  `TestTheWheelScrollsTheStripAndNotThePage` passes against upstream v0.10.0
  without the patch.

## Keeping it honest

Each bucket is a promise about how the patch leaves: a plugin/app-side patch
is replaced by app code and then reverted; a PR-ready patch leaves when its
upstream PR lands; a fork-bound patch stays until upstream evaluates clip
masks in its shaders (GLSL/HLSL as well as Metal). Update this file in the
same commit as any change to the list.
