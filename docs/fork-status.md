# Fork status, 21 December 2026

29 December: map channel assignment/reception-network filters are withdrawn.
MeshCom integration is discontinued. See [map-network-rollback.md](map-network-rollback.md).
The rollback and compact Android correction are prepared, not yet released.

**Current operating baseline:** see [mod-baseline.md](mod-baseline.md), updated
26 December. The dated sections below retain the maintenance history; older
delivery/signing statements do not describe the current Android release.
Android bd3d7f5 ARM64 r2 has been delivered and its e2860008 signing-key backup
has been saved and verified. Compact Android layout corrections are prepared,
not yet built. The confirmed installed Raspberry Pi build remains 643c60ea.

## Upstream snapshot

Repository: https://github.com/chrissnell/graywolf

- Main is still `bde16a1752ef96e8907aea9dc18c698e3e96a9d7`, dated
  31 October 2026 (precipitation-type radar palette, PR #666).
- There is no branch named `dev`. The available branches are individual
  feature/fix branches, not a second shared development baseline.
- No newer PR has been opened since #713 on 7 December. PR #702 was
  updated on 18 December and remains open; this is not a merge into main.

Recent issues to watch:

| Issue | Topic | Relevance to this fork |
| --- | --- | --- |
| [#718](https://github.com/chrissnell/graywolf/issues/718) | Missing callsigns/stations in Vivaldi/Chrome | A reply on 18 December suggests per-browser map filters and time range; no confirmed application fix yet. |
| [#717](https://github.com/chrissnell/graywolf/issues/717) | DNS requests every ten minutes | Enabled release checks have that cadence upstream; this fork prepares a daily cadence in `9840d3ed`. Disabled checks remain disabled. |
| [#716](https://github.com/chrissnell/graywolf/issues/716) | Android app stops while opening | Android scope; no server change selected. |
| [#715](https://github.com/chrissnell/graywolf/issues/715) | PHG beacon in comments | Open request; no additional change selected. |
| [#714](https://github.com/chrissnell/graywolf/issues/714) | AIOC capture POLLERR bursts and rebuilds | Relevant to the Pi/AIOC setup; no verified fix selected. |
| [#711](https://github.com/chrissnell/graywolf/issues/711), [#712](https://github.com/chrissnell/graywolf/issues/712) | Repeat ACK spacing and missing RF ACK path | Addressed in the prepared combination of #713 with the existing #641 path/channel handling. |

The December PR batch is still open and is not included merely because it
exists. Relevant server proposals include #695 (mixed KISS/audio counters),
#699 (RF-only/tactical message UI), #701 (map reset/radius), #702 (APRS OTA),
#703 (database backup/restore), #704 (Mic-E status/device information),
#705 (bulletins), #708 (notifications) and #710 (cross-device sync).
Other December proposals are #692 (download documentation), #693 (night
text contrast), #694 (Windows installer CI), #696 (Android KISS picker),
#697 (Android keyboard), #698 (Android shutdown), #700 (Windows metadata),
#706 (Android battery usage) and #707 (in-app updates). These need separate
review and selection; no automatic adoption or review comment is authorized.

## Active branches and synchronization

- `server-2026-11-29` is the active Raspberry Pi preparation branch.
  The cleanup merges current upstream ancestry, preserving the existing
  application tree: the latest radar palette was already copied into it.
- Fork `main` tracks upstream while retaining its small manual ARM64
  workflow addition so the Actions Run workflow control remains available.
- `graywolf-mod` and `ble-kiss-tbeam` retain older Android/BLE/history work.
  They are not updated by this server cleanup and must not be deleted.
- Keep all branches attached to open upstream pull requests. The six
  contributions #633, #641 and #656-#659 remain open and unmerged.

## Presentation policy

Use the supplied Signal Light/Dark implementation from samwathegreat's
upstream PR #685, pinned at `e2edbc0359ce009d83b229d53def6c73d63e8d61`.
It is a contributor PR, not code already accepted into Chris Snell's main.
The theme CSS, manifest and font binaries match that pinned source.

The private Signal, Signal Night and Neon Signal themes and global Inter
overrides are retired. Their implementation remains recoverable from Git
history at `58d45c961a4bb9c769f0feab649bef59fe09f955`; it is not shipped
by the active server branch. Keep only the compatibility mapping of saved
IDs to Signal Light/Dark, in the early boot script and theme registry.
It prevents old preferences from breaking and is not a second theme system.

Keep PR #686's resizing/navigation and the full-badge wrapping correction.
Map/compass typography follows the supplied code. Do not start a new
private palette, font override or map-label redesign.

## Retained behavior and prepared changes

The cleanup retains the previously approved RF-to-IS switch/status, source
exclusions, repeated digipeater markers, outgoing CR/LF treatment, RF message
paths, receive/reply-channel behavior, qAR/qAO policy and DAPNET filtering.
It also retains metric/OSM defaults, canonical tile URL, radar Off and
suppressed polling, map-service isolation, unit-aware scale, local log
formatting/newest-first, uppercase callsign entry, build revision display,
disabled-beacon fixes, restored filter defaults and the original compass.
No operator configuration or database is changed by repository cleanup.

Prepared after the last delivered build:

- `03b04a56`: restore the MapLibre compass artwork.
- `9e89dc92`: restore default IS-to-RF filter behavior without enabling
  explicitly disabled rows; retain heard-direct tracking for excluded RF
  sources independently of their RF-to-IS upload policy.
- `f9de1577`: adapt #713 to #641 paths and per-RF-channel ACK spacing;
  separate APRS-IS spacing and release reservations after failed submissions.
- `9840d3ed`: enabled release checks poll every 24 hours. Startup/reload can
  still initiate a check; this is not a blanket DNS cache or network block.

The recorded last delivered server build is `47ad27f4`. Prepared commits
do not establish what is currently installed on the user's Raspberry Pi.

## Validation and release boundary

The 21 December cleanup changes documentation and Git ancestry only;
application source and supplied theme assets retain their existing content.
All 604 web tests passed after installing the locked web dependencies;
`git diff --check` passed. The Signal CSS, manifest and font binaries were
compared with the pinned #685 Git tree and match. The existing font-license
text differs only in trailing whitespace. No new Go or Rust code is part
of this cleanup, and their suites were not rerun in this session.

No Pi/Android release build, tag, deployment or installation is authorized
by this maintenance request. Check the affected Go regressions for messages,
actions, app wiring and update checks before the next authorized build, then
perform the relevant Pi/AIOC and VHF/LoRa checks on hardware.

## Server build prepared, 23 December 2026

The user requested an ARM64 server build with the accepted map reception
network filters. The previous delivered server artifact was `6b8fcfca`;
the older delivery status above describes the earlier maintenance snapshot.
The map now has independent APRS VHF, LoRa APRS and MeshCom checkboxes,
browser-local explicit channel assignment, an MC marker badge and popup
source details. Source-specific positions, weather and trails survive
restart; legacy history retains only the provenance it actually recorded.
Supplied Signal themes and radio/message behavior remain selected as before.

Validation: 612 web tests, affected Go cache/history/API tests, core
APRS/app/iGate/governor/message/action/update-check regressions, generated
OpenAPI/client consistency and a production web build. The ARM64 workflow
now includes cache/history tests and packages a server-only INSTALL.txt
with channel assignment instructions. This does not establish on-air or
physical Raspberry Pi validation. The workflow run and executable checks
must succeed before delivering the new artifact.

## Filter correction queued after delivery of 93bcd63b

The delivered ARM64 build was successful, but the operator's screenshots
showed an unintuitive source filter: checking all three radio networks
also exposed APRS-IS and unassigned ingress. The prepared correction makes
those two sources independently visible in the menu and removes the
three-radio bypass. Saved partial views migrate without enabling extra
sources; all five sources default on in a fresh browser. Regressions cover
all 32 combinations, the union of individually selected sources and
exclusion of Internet positions/weather from radio-only selections. No
new server artifact has been built for this correction.

## Fourth selector requested: LoRa iGates

Prepared a fourth main checkbox for recognizable LoRa iGate stations,
independent of how their packets arrived. Ordinary Internet traffic and
unassigned sources stay explicitly selectable under Weitere Quellen.
The implementation retains the sender TOCALL in memory and history,
classifies its advertised identity at the API boundary, and excludes
trackers, objects, relay-path mentions and ambiguous roles. A clear
leading self-description supports legacy/generic beacons. Classification
is not a live Internet-connectivity check and cannot identify every
gateway that omits its role. All 621 web tests passed, including all 64
source/type combinations; affected Go packages and generated API checks
are checked separately. No new server build has been started.

## APRS Logs search prepared, 24 December 2026

After delivery of 643c60ea, a station visible as direct LoRa RX was absent
from a 100-row export. The export covers less than three minutes, while
the map showed the station as four minutes old. Confirmed code defect:
search and direction were evaluated after the global newest-100 response.
The prepared fix moves filtering ahead of the server-side result limit,
keeps explicit filter changes usable while polling is paused and prevents
stale requests from replacing newer selections. Existing retention and
on-air behavior remain unchanged. The supplied export alone cannot prove
whether the actual older packet remains in the memory-only ring.

Validation includes 628 web tests, generated API/client checks, Go packet
log/API/app regressions and packetlog race tests. A KISS reception on a
non-default channel is asserted in both station cache and log. No release
build has been started for this change.


## Android refresh prepared, 26 December 2026

The operator confirmed the server is 643c60ea. Its reported sparse map
was explained by the saved Direct RX filter; disabling it restored many
more stations. No server code change or new Pi build was needed.

The operator then explicitly requested an Android update. The preparation
branch `android-2026-12-26` merges the retained Android/BLE/history work
from graywolf-mod c0aafcc1 with server source 981c74fe, including current
source selections, supplied Signal themes and the packet-log search fix.
Resolve PacketLogViewer using the current server version, whose full-badge
wrapping already covers the older Android layout correction.

The failed 8 November bridge test is reproduced and corrected in the
host-copy script: Go filename selection also excludes *_android.go on
Linux, even after removing a build tag. The real Android source filenames
and build constraints remain unchanged.

APK delivery is blocked by the original signing key, not by a known
certificate mismatch: GitHub's cache inventory has no debug keystore,
no Actions secrets exist, and no existing local or Library backup was
found. The Android workflow now fails on a missing cache and verifies the
original public-certificate SHA-256 before any compilation. It must not
generate a replacement. No Android APK has been built or delivered for
this refresh, and no claim of physical KISS validation is made.

Validation of the merged source: 628 frontend tests and the app, KISS,
messages, stationcache, historydb, webapi, igate and packetlog Go packages
passed. The platform bridge now compiles with BLE history retained. Its
full local race run encounters two Unix-socket tests denied by this host;
the explicit focused run excludes only TestReconnectAfterEOF and
TestReconnectReHandshakes. CI's default script invocation still runs the
complete package. Android/NDK/Kotlin compilation has not been performed
for this blocked delivery. The workflow also checks the actual APK with
apksigner after compilation, in addition to its key preflight.


### Fresh-install exception accepted

The operator subsequently accepted uninstalling the old app. A new private
signing key is authorized for this fresh install; the old-key block above
is historical. Its new public-certificate SHA-256 is
ba4cec58885da3baf961345c01f3898c70a508b186b90407b37fa026ac5e7e8a.
The workflow builds an unsigned release intermediate for final private
local signing, and does not create an ephemeral CI signing baseline.
No private key is put into source, logs or public Actions artifacts.
A durable private key backup remains to be arranged with the operator.
