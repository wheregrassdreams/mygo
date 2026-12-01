# Muse's MyGo fork

`github.com/wheregrassdreams/mygo` is upstream `github.com/egoist/mygo` v0.8.3
(`5add3817`) plus the patches below. Tags are `v0.8.3-muse.N`; they are
published and never rewritten, so a patch leaves by a revert commit, not by a
rebase.

## Patches at `v0.8.3-muse.7`

| commit | patch | bucket |
| --- | --- | --- |
| `48b9a91f` (`97f18c4a` test, `f7daacdf` tool) | `GradedBlur`: grade an element's own pixels along a gradient mask | plugin/app-side |
| `a306ba61` | the wheel is offered to what lies under a sheet | PR-ready — not filed yet |
| `4731718e` | a hover is not a drop target (`Context.HoverSuppressed`) | PR-ready — not filed yet |
| `99646b57` | `Context.Drag()`; a refused drop shows `CursorNotAllowed` | PR-ready — not filed yet |
| `26bdc78c` | linear gradient clip masks evaluated in the fragment shader | fork-bound: GPU shader masks |
| `c5d207f8` (`9a98c9a2`, `c778c594` tests) | rounded and `Stops` clip masks evaluated in the shader | fork-bound: GPU shader masks |

`f7daacdf` (`cmd/edgeplay`, the window for judging the graded blur) is local
tooling and is not going upstream.

## Removed

- `72f523c8` "ui: let a wheel's up and down scroll a strip across" — reverted
  in `v0.8.3-muse.7`. Muse scrolls its strip in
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
