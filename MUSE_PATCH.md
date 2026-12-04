# Muse's MyGo fork

`github.com/wheregrassdreams/mygo` is upstream `github.com/egoist/mygo`
`v0.11.1` (`a6b14439`) plus the patches below, on branch `muse/v0.11.1`,
tagged `v0.11.1-muse.3`. Tags are published and never rewritten, so a patch
leaves by a revert commit, not by a rebase.

`v0.10.0-muse.3` (upstream `v0.10.0`) and `v0.8.3-muse.7` (upstream `v0.8.3`)
are the fallbacks: the tags the app pinned before this upgrade, and what to go
back to if `v0.11.1` misbehaves. Neither is moved or rewritten.

## Patches at `v0.11.1-muse.3`

| patch | bucket |
| --- | --- |
| `GradedBlur`: grade an element's own pixels along a gradient mask, flattening the element once and blurring only the band its gradient shows in | plugin/app-side |
| the wheel is offered to what lies under a sheet | PR-ready — not filed yet |
| a hover is not a drop target (`Context.HoverSuppressed`) | PR-ready — not filed yet |
| `Context.Drag()`; a refused drop shows `CursorNotAllowed` | PR-ready — not filed yet |
| an unmatched `\[` in a finished source is escaped text, not a math block (`v0.11.1-muse.2`) | PR-ready — not filed yet |
| `SetSingleLine`: parse one opaque line (a huge image's data URL) without searching the source for its end (`v0.11.1-muse.3`) | PR-ready — not filed yet |

The graded blur keeps the switches of `v0.10.0-muse.3`: `MYGO_GRADED_BLUR_BAND`
(`0`, `false`, `off` or `no` paints the whole element) and
`MYGO_GRADED_BLUR_LEVELS` (2 to 4, 3 by default), with
`ui.SetGradedBlurBand`/`ui.GradedBlurBand` and
`ui.SetGradedBlurLevels`/`ui.GradedBlurLevels` as the runtime forms.

## Deferred in this tag

The GPU shader clip masks (linear gradients and rounded / `Stops` masks
evaluated in the fragment shader, `v0.10.0-muse.1`'s last two patches) did not
come to `v0.11.1`. They need generated Metal libraries, `xcrun metal` is not
available on the machine that built this tag, and `v0.11.1`'s `shader.metal`
changed, so the generated `internal/gpu/metal/shaderlib.go` and
`plugins/glass/shaders_darwin.go` of `v0.10` could not be carried over.
Clip masks still evaluate on the CPU (`internal/raster/clipmask.go`): same
pixels, more CPU on a Metal scroll frame, exactly the `v0.10.0-muse.1`-without-
these-patches behaviour. Porting them back needs a machine with Xcode:
re-apply the two commits from `v0.10.0-muse.3` (`28ae2e1d`, `696852ef` and their
two pixel tests) and regenerate with `go generate ./internal/gpu/metal` and
`go generate ./plugins/glass`.

## Removed

- `72f523c8` "ui: let a wheel's up and down scroll a strip across" — reverted
  in `v0.8.3-muse.7` and not carried here. Muse scrolls its strip in
  `native/nativeui/workbench/features/tabs/view.go` (`scrollStrip`), which
  does two things the core patch did not: a trackpad's vertical delta stays
  with the page when it is precise and has no dx, and a strip with nowhere to
  go (`MaxX <= 0`) leaves the event alone.

## Keeping it honest

Each bucket is a promise about how the patch leaves: a plugin/app-side patch
is replaced by app code and then reverted; a PR-ready patch leaves when its
upstream PR lands; the GPU shader masks stay deferred until a machine with
Xcode regenerates them. Update this file in the same commit as any change to
the list.
