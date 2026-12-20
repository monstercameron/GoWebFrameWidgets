# Framework compatibility checks

The framework compatibility lane protects the supported pair of GoWebFrameWidgets and GoWebFrameWerks. The ordinary CI lane remains pinned to the framework version in `go.mod`.

`.github/workflows/framework-compat.yml` runs the latest published Widgets module and the Widgets development branch against each stable framework release. It polls stable Git tags at or above the pinned framework version on a schedule, skips tags with a recorded run, and accepts a manually selected framework tag for replay or backfill. A failed run is recorded too; replay it explicitly after investigating the cause.

Each lane creates a temporary module file and records `go list -m` output before testing, so the selected framework tag is visible in the job log and the repository's `go.mod` stays untouched. Both lanes select the requested module without a replacement and verify the freshly installed CLI version. A positive build checks that a real widget returns a framework node. A negative build requires the specific type error from a consumer expecting a framework event. Other failures fail the lane. Both lanes run native tests, a Wasm build, `fw vet`, `fw doclint`, production build and the SSR/hydration browser smoke suite. The published lane selects the highest stable Widgets tag, including tags without a GitHub Release, and exercises that module; the development lane exercises the workflow's default branch checkout.

The workflow has read-only repository permissions. It does not post issues, comments, or messages. Failures appear in the Actions summary and retain the full command output in the job log. No credentials are passed into downloaded framework source or other test code.

## Release and replay

Use **Actions → Framework compatibility → Run workflow** and enter a stable framework tag such as `v1.8.1`. Manual runs bypass the deduplication marker. The scheduled run is the backfill: it queues up to 20 unrecorded combinations of tag and lane per run, newest first. Read-only artifact markers are retained for GitHub's public-repository limit of 90 days; expired markers can cause an old tag to be backfilled again.

A matching GitHub Release is optional. Manual replay can also target an older stable framework tag.
