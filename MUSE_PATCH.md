# Muse's MyGo fork

`github.com/wheregrassdreams/mygo` is upstream `github.com/egoist/mygo`
`v0.10.0` (`ebde9399`) plus the patches below, on branch `muse/v0.10.0`, tagged
`v0.10.0-muse.1`. Tags are published and never rewritten, so a patch leaves by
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

## Patches on `perf/graded-blur-band` (not tagged)

`GradedBlur` used to flatten the whole element into a canvas and blur all of
it. On this branch it flattens only the band its gradient shows in, grown by
the blur's reach, and paints the rest of the element as it is, so that a page
taller than the window pays the blur of its edge rather than of its whole
body: the two paints split the element's box on whole pixels, and no pixel is
drawn twice. A gradient off an axis, one with stops, and an element that a
fade, opacity, a `Cache` or a web view takes keep the whole-element path, as
does `MYGO_GRADED_BLUR_BAND=0`.

Two switches ride with it, read from the environment once at start and
settable while painting: `MYGO_GRADED_BLUR_BAND` (`0`, `false`, `off` or `no`
paints the whole element, as before), and `MYGO_GRADED_BLUR_LEVELS` (how many
blurs a graded blur blends, the sharp content among them, 2 to 4, 3 by
default). `ui.SetGradedBlurBand`/`ui.GradedBlurBand` and
`ui.SetGradedBlurLevels`/`ui.GradedBlurLevels` are the same two at runtime.

| commit | patch | bucket |
| --- | --- | --- |
| `perf/graded-blur-band` | `GradedBlur`: paint its band, and paint the rest as it is, with the band and the levels' switches | plugin/app-side |

It leaves for the app to keep, as the graded blur itself does: the band is
how the blur should paint, and the switches are for measuring it and for
falling back until the app no longer needs them.

Nine commits, 23 files, 1203 added / 34 removed lines of hand-written code
outside the three generated libraries. `f7daacdf` (`cmd/edgeplay`, the window
for judging the graded blur) is local tooling and is not carried on this
branch; it does not go upstream either.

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
