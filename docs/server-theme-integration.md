# Server integration, 29 November 2026

This server branch replaces the private presentation with upstream PRs #685
and #686 and includes the standalone PTT playback-completion fix #689.

## Parked presentation

The complete previous implementation is retained at local branch
`parked/ui-before-pr685-2026-11-29` (commit `09906a2e`). The original
`graywolf-mod` checkout is also retained. No legacy theme CSS or duplicate
Inter font asset is included in the new server bundle.

The following private presentation is parked: Signal, Signal Night, Neon
Signal, the shared global Inter overrides, the compact combined DETAILS
column, fixed log-column widths and custom Dashboard density. Use the archive
to recover these intentionally, rather than merging the entire old UI back.

Saved `signal` preferences resolve to Signal Light; `signal-night` and
`neon-signal` resolve to Signal Dark. Both the early boot script and the theme
store handle the transition. The saved database value is retained until the
operator explicitly selects a theme. Other shipped themes remain available.

## Pinned sources

| PR | Head |
| --- | --- |
| #685, Signal themes | `e2edbc0359ce009d83b229d53def6c73d63e8d61` |
| #686, packet-log resizing and navigation | `02550a3f7d3a94629bc01375cecab9086ecc2939` |
| #689, PTT playback completion | `dc37e3b059bbc56299bcfd30163845d7263863cf` |

The branch starts at `09906a2e`, before the pending BLE history import, and
already includes upstream main `bde16a17`. No Android APK or tracker firmware
is part of this delivery scope.

## Integration details

- Use the upstream theme and separate packet-log columns. Preserve full
  channel names, local timestamp formatting, Ch:/Dist: headings and integer
  log distances.
- Keep badges whole and allow wrapping between tags in every theme. The
  Signal theme also supplies responsive widths and mobile packet cards.
- Preserve RF-to-IS master status and per-channel routing eligibility, failed
  refresh handling, message RF paths and reply/receive channel behavior.
- Use the canonical `https://tile.openstreetmap.org/{z}/{x}/{y}.png` endpoint.
  This alone does not establish that Firefox's observed block is fixed;
  actual request headers and browser settings remain a device-side check.
- Carry over #689's bounded playback wait and failure handling unchanged.
  Physical AIOC/PTT timing still needs operator validation.

## Delivery

The source changes are prepared independently of a release build. A Pi
delivery must contain both matching ARM64 executables, checksums and the
plain-text installation instructions required by AGENTS.md. No APK is needed.

## Local validation

- 604 web tests passed, including replacement of saved private theme IDs,
  packet-flow presentation, packet-log resizing and retained routing helpers.
- API TypeScript checks and the production frontend build passed.
- Go tests passed for ax25termws, igate, messages, configstore and webapi/dto.
- Eleven distinct focused Rust tests passed: three playback-clock tests,
  seven TX-worker tests and the stereo callback/sample-format presentation test.
  Modem source is byte-identical to the pinned standalone #689 tree.
- No automated visual acceptance: the browser could not start because this
  execution environment denies its local socket. The attempted temporary
  frontend inspection files were removed. No physical Pi/AIOC test was run.
- No server release build, deployment or push was performed for this change.
