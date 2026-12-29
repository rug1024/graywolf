# Current project scope (2026-12-29): server only

Android is retired: do not maintain, build, sign or deliver APKs.
Before any work read the current decision record in full:
https://github.com/rug1024/graywolf/blob/rollback-map-networks-2026-12-29/docs/project-state.md
Generic build requests are server only. This branch is archival; older
Android instructions below are historical. Do not reactivate either Android workflow.

# Current map rollback decision (2026-12-29)

Read `docs/map-network-rollback.md` and `docs/mod-baseline.md` before edits.
The user withdrew map channel assignment, reception-network filters and
MeshCom integration. These decisions supersede all earlier acceptance notes.
Keep real radio channels and message/ACK routing, prepared Android density,
Signal themes and the verified e2860008 Android signing backup. No new release
build is authorized merely by preparing this rollback.

# Current Android signing baseline (2026-12-26, ARM64 r2)

Before edits or build delivery, read `docs/mod-baseline.md` for the current
cross-feature decisions and the distinction between delivered, prepared and
hardware-verified work. Older entries below can be superseded; never restore
retired presentation merely because it appears in the historical record.

The final section below supersedes the older certificate and temporary-home
instructions. The durable private backup has been saved and restored from
Library; its public certificate SHA-256 is
`e28600085bf0067f60e18f73594dca06a60b3902213cde56da9be8812ccc64c0`.

# Android update artifacts for graywolf-mod

When delivering an Android APK from this fork as an update to the user's installed Graywolf app:

- Use the existing Android signing certificate. Its SHA-256 fingerprint is:
  `5e8aef2ea71a52a84e723974317c6af39549fb9167d6ff8639cb23d7eae299eb`.
- Before linking an APK, verify its signature with `apksigner verify --verbose --print-certs` and compare that fingerprint exactly. A successful compile alone is insufficient.
- The regular `graywolf-debug-apk` build artifact is an intermediate artifact. Do not present it as a compatible update without verifying its certificate.
- The original debug keystore is retained in the Actions cache `graywolf-debug-keystore-v1` under PR #2's cache scope. Identically named caches in other PR scopes can contain different keys.
- The workflow `.github/workflows/android-legacy-update-sign.yml` on `ble-kiss-tbeam` (PR #2) re-signs a pinned, successfully tested graywolf-mod build with the original key and checks the certificate before uploading `*-compatible-update`.
- Never generate a replacement key when the original cache cannot be restored. Stop delivery and explain the blocker instead.
- Never recommend uninstalling the existing app to work around a signature mismatch; preserve its settings and message history.
- Keep private key material out of repository files, logs, and downloadable artifacts.

# Build cadence

Collect proposed changes first. Only start Pi or Android builds when the user explicitly requests a build. Pushing graywolf-mod updates triggers builds automatically, so hold those pushes until a build is authorized. Read-only investigation and preparing changes remain allowed.

# Installation instructions with build deliveries

Every future build delivery must include a plain-text installation guide as a downloadable `.txt` file. Include the exact artifact names and the Raspberry Pi commands for checksum verification, stopping the service, backing up binaries and data into separate `bin/` and `data/` directories, installing both executables, restarting, and checking the version/service. The installed paths are `/usr/bin/graywolf`, `/usr/bin/graywolf-modem`, and `/var/lib/graywolf`; the service is `graywolf.service`. Include Android update steps when an APK is delivered, preserving the installed app and its settings. Do not trigger a build just to add or update the installation guide. For the 2026-10-25 delivery the user explicitly requested the commands in chat only.

# APRS log corrections included in the next authorized build (2026-10-29)

- Move DETAILS back to the right; the user explicitly withdrew the proposal to move it farther left.
- Shorten `Channel:` to `Ch:` and `Distance:` to `Dist:`.
- Round displayed distances to whole kilometres, without decimal places.
- Keep the compact row spacing and the full-width raw packet line.
- Inter is used across the mod UI and palettes; the user authorized a new Pi/Android build on 2026-10-29, including upstream PR #612 and the collected changes.

# Server presentation replacement (2026-11-29)

- The user superseded the private theme/global Inter and log-layout choices
  above with upstream PRs #685 and #686. Park the previous implementation;
  do not ship its old theme CSS alongside the replacement themes.
- Keep full, unclipped log tags, the OSM canonical tile endpoint and PR #689.
- Current scope is the Raspberry Pi server only. Android and tracker BLE
  history are deferred. See `docs/server-theme-integration.md` for pinned
  revisions, archive branch and integration details.
- Confirmed on 2026-12-21: the private Signal, Signal Night and Neon Signal
  themes are retired, not queued for further development. Keep Signal
  Light/Dark from samwathegreat's upstream PR #685 as supplied, including
  its fonts and map typography. That PR remains open; it is not in Chris
  Snell's main branch. Keep old theme-ID aliases only for saved preferences.
  Historical typography notes above do not authorize restoring private CSS.

# Confirmed server customizations and cleanup (2026-11-29)

- Restore upstream's enabled-by-default IS-to-RF filter model. Do not
  re-enable existing explicitly disabled filter rows.
- RF-to-IS source exclusions block uploads only; directly heard excluded
  stations still enter the heard-direct tracker for independent IS-to-RF
  delivery. Keep the separate DAPNET/POCSAG policy unchanged.
- The user reviewed and retained all other audited customizations: personal
  defaults (OSM, metric, euro.aprs2.net, update checks off), radar Off and
  suppressed polling, OSM service isolation, unit-aware map scale, local log
  formatting/newest-first, uppercase callsign entry, build revision display,
  messaging/channel/path fixes, qAR/qAO logic, and disabled-beacon fixes.
- The custom compass artwork has been reverted. These follow-up corrections
  require a future explicitly authorized build; build 47ad27f4 is unchanged.

# Repeat auto-ACK spacing prepared (2026-12-20)

- The user accepted considering SE7ENT4 / KM7BJY's on-air findings on PR #641
  and queued upstream PR #713 for the next Raspberry Pi server build.
  Reference: https://github.com/chrissnell/graywolf/pull/713
- Commit `f9de1577` adapts #713 to the existing #641 RF paths and incoming
  channel routing. Spacing is keyed by RF channel, peer and message ID;
  APRS-IS has a separate key. Failed submissions release the reservation.
  Regression tests cover the 30-second boundary, separate RF channels,
  configured paths and failed-submit retries. Do not integrate #713 again.
- Source preparation is not a delivered build or an on-air validation.
  Run the affected Go regression packages before the next release.
- Keep the supplied Signal/map typography unchanged as requested. These
  instructions do not authorize starting a build or posting a GitHub comment.

# Server update checks prepared (2026-12-20)

- Commit `9840d3ed` reduces the enabled update check's periodic cadence from
  ten minutes to 24 hours, addressing the traffic reported in issue #717.
  Disabled checks still perform no HTTP request. Startup and explicit
  configuration reload can still initiate a check when enabled.
- Keep the existing disabled-by-default operator preference. This changes
  update-check traffic, not APRS-IS DNS resolution or unrelated services.

# Fork maintenance (2026-12-21)

- The active Raspberry Pi source branch is `server-2026-11-29`.
  `graywolf-mod` and `ble-kiss-tbeam` retain earlier Android/BLE work; do not
  delete those branches or branches attached to open upstream PRs as cleanup.
- Preserve the manually dispatchable ARM64 workflow on the fork's default
  `main` branch when synchronizing upstream history. Do not push this cleanup
  to `graywolf-mod`, whose push trigger would start an unauthorized build.
- See `docs/fork-status.md` for the upstream snapshot, retained differences,
  retired presentation and validation still required before a release.

# Map reception-network filters accepted (2026-12-23)

- Implemented on the Raspberry Pi server branch after build `6b8fcfca`.
  The user explicitly requested the next server build on 23 December.
  Network/channel assignment is browser-local in the map layer menu;
  never infer it from channel names, callsigns or KISS transport alone.
- Add an "Empfangsnetze" group above Stations in Map Layers, with independent
  APRS VHF, LoRa APRS and MeshCom checkboxes. All three default to enabled;
  any combination is allowed, and no selection hides received stations.
- Remember the selection per browser. Intersect it with the existing layer,
  time-range, Direct RX and RF Only controls. Weather markers and trails
  follow the selected networks; My Position and Fixed Points stay independent.
- Assign reception networks explicitly to the relevant channel/KISS ingress.
  Do not identify MeshCom solely from a callsign or SSID, or assume every
  LoRa packet belongs to MeshCom.
- Preserve multiple reception networks for the same callsign. Select position
  and trail data from enabled networks rather than overwriting provenance
  with the latest packet's channel.
- Add a small MC marker badge and full MeshCom/network information in the
  popup. Keep the existing APRS symbols and supplied theme typography.
- Preserve the current all-traffic map view with the default selection.
  Unclassified APRS-IS traffic must not be falsely labeled VHF or LoRa.

# Reception-filter correction prepared after build 93bcd63b

- The user reported that the three individual radio views do not add up to
  the all-three view. Build 93bcd63b treated all three checked as an
  implicit bypass for APRS-IS and unassigned ingress; this is misleading.
- Prepared correction adds explicit APRS-IS and Nicht zugeordnet checkboxes.
  Filtered station membership is always the union of enabled sources.
  No hidden source is enabled by selecting the third radio network.
- Preserve full-view aggregate RF-reachability reconciliation, per-origin
  trails, MC badges and source-specific positions/weather in subsets.
- Fresh browsers enable all five sources. Migrate legacy subset preferences
  without silently turning on the two extra sources.
- Keep the expanded desktop layer card within the map height and scroll
  its body so the extra source checkboxes cannot hide lower controls.
- The empty LoRa screenshot does not establish a routing bug or wrong
  mapping. Verify the operator's actual channel assignments and reception
  interval before drawing that conclusion. No new release build is
  authorized by this bug report.

# Fourth station selector: LoRa iGates (prepared, not built)

- The user explicitly requested a fourth checkbox selecting LoRa iGate
  stations. Keep APRS VHF, LoRa APRS and MeshCom as the first three; the
  fourth is LoRa iGates (`netLoraIgates`). APRS-IS and Nicht zugeordnet
  remain visible under Weitere Quellen.
- This is an additive station-type selector, independent of ingress. With
  only this selector enabled, recognized gateways received over APRS-IS
  are visible without also including ordinary trackers or all IS traffic.
- Use the sender's own TOCALL through extraction, memory, history and the
  stations API. Preserve per-origin identity and unwrap third-party traffic
  before taking its TOCALL; a relay's identity must not classify its tracker.
- `aprs.IsLoRaIGate` accepts known LoRa iGate-class software or a clear
  leading self-description such as LoRa APRS iGate. Known trackers, mere
  mentions in paths/URLs and ambiguous digi/tracker firmware without a
  self-description are excluded. This is advertised identity, not proof
  of an active Internet connection. Older history gains TOCALL on later
  beacons; never invent it from an SSID or generic LoRa text.
- Persist only the identifier in additive history column `tocall`; compute
  `is_lora_igate` for map DTOs. Send explicit false in deltas so a former
  gateway classification can clear. Keep the existing theme and symbols.
- Preserve old subset preferences when adding this checkbox. Existing
  source filters and time/Direct RX/RF Only/layer filters still apply as
  documented. Do not start a build for this request.

# APRS log search correction (2026-12-24, prepared after 643c60ea)

- Latest delivered ARM64 server artifact is 643c60ea. The user reported a
  station shown as direct LoRa RX on channel 4 but absent from APRS Logs.
- The supplied CSV contains only 100 globally newest records, covering
  less than three minutes. The screenshot's station is four minutes old.
  This is consistent with the display limit; it does not prove that the
  actual raw reception is still retained. Map history and the packet ring
  have separate lifetimes, and a restart clears the in-memory packet log.
- The app configures packetlog with capacity 5000 and age 120 minutes.
  Logs.svelte previously fetched the global newest 100 before filtering
  search/direction locally, so the map's station-log link could return an
  empty view even while the matching RF record remained in the server ring.
- Prepared fix passes text `q` and direction to GET /api/packets.
  packetlog.Query applies them before Limit. Keep ordinary free-text
  source/destination/display matching and the existing buffer retention.
- Search/direction/limit changes fetch with a short debounce even with
  polling disabled; avoid overlapping same-query polls and stale responses
  replacing the current selection. CSV exports the matched response.
- Regressions cover a channel-4 KISS position reaching both map cache and
  packet log, and retrieval behind more than 100 newer Internet packets.
  No release build is authorized by this report.


# Android refresh authorized (2026-12-26)

- The user explicitly requested a new Android APK after the map/source changes.
  Prepare it on `android-2026-12-26`, merging `graywolf-mod` c0aafcc1 with
  server source 981c74fe. Do not start a Raspberry Pi build for this request.
- Retain the Android BLE tracker-history implementation from graywolf-mod;
  use the supplied Signal themes and current map/log source code from the
  server branch. Do not revive the private themes or change tracker firmware.
- The 8 November Android failure is reproducible in the Linux bridge test:
  `blehistory_android.go` remains excluded by its filename after removing
  its build tag. Rename Android-suffixed files only in the disposable host
  test copy, so `syncBLEHistory` and its callers compile together.
- On 26 December, GitHub's all-workflow cache inventory contained only two
  server dependency caches. The original debug-keystore cache was absent;
  the repository also had no Actions secrets. No matching local or Library
  keystore backup was found. The known certificate fingerprint alone is
  not the private signing key. Do not claim that remembering it restores
  signing capability.
- The Android workflow must fail before compilation when the original key
  is missing or its public certificate differs. Never generate a new key
  or offer the resulting APK as an update. Restore the original key from
  an existing backup before attempting the compatible APK build.
- A new APK is not proven to fix the reported KISS symptoms: the radio
  network map selection does not change KISS framing. Await the operator's
  symptom details and verify the actual Raspi-to-Android link on hardware.


# Fresh Android installation authorized (2026-12-26, supersedes old-key block)

- The user explicitly accepted uninstalling the old app for this refresh.
  A new signing key is therefore authorized for this fresh installation.
  The earlier prohibition on replacing the lost original key no longer
  blocks this requested build; never describe this APK as an update over
  the older 5e8aef2e certificate installation.
- The new baseline public certificate SHA-256 is
  `ba4cec58885da3baf961345c01f3898c70a508b186b90407b37fa026ac5e7e8a`.
  Future updates must retain this new key and verify the actual APK with
  apksigner before delivery. Do not generate another key on cache miss.
- CI builds an unsigned release intermediate and packages the SDK's public
  apksigner.jar for local verification. The final private signing key must
  never enter the repository, workflow logs or public Actions artifacts.
  Its local owner-only directory is
  `/home/agent/.config/graywolf-signing/2026-12-26/`.
- Arrange an approved durable private backup before claiming long-term
  signing-key retention. A workspace directory alone is not that backup.
- Deliver the signed APK with checksum and plain INSTALL.txt. Explain the
  one-time uninstall/data reset and re-entry of KISS/channel settings.
  No Pi or tracker firmware build is authorized by this Android request.

# Durable Android signing backup verified (2026-12-26, ARM64 r2)

- The user authorized saving the private signing key and separate password
  in private saved files. The temporary home-directory key with certificate
  ba4cec58 was absent after the environment restarted. The user confirmed
  that the first 47-MB APK had not been installed, so the fresh-installation
  artifact was replaced before installation.
- The final baseline certificate SHA-256 is
  `e28600085bf0067f60e18f73594dca06a60b3902213cde56da9be8812ccc64c0`.
  It supersedes both earlier certificate baselines in this file. Keep this
  same private key for future updates; never replace it on a cache miss.
- Durable private backup: `/graywolf/Android-Signierung-2026-12-26` in the
  user's saved files. Restore `graywolf-mod-android-signing-2026-12-26.p12`
  and `graywolf-mod-android-signing-password-2026-12-26.txt`; alias is
  `graywolf-mod`. `README-Signatursicherung.txt` records the fixed Library
  IDs, versions, verification and recovery procedure. No secret values or
  private key bytes belong in Git, logs or public Actions artifacts.
- All three saved key/password/certificate files were restored into a fresh
  private directory and compared byte for byte. The restored key signed the
  final APK; apksigner verified the exact certificate above. A temporary
  workspace path or an Actions cache is not the durable backup.
- Final APK: `graywolf-mod-bd3d7f5-android-arm64-r2.apk`, 28,513,752 bytes,
  SHA-256 `27a32dcb29adc7a86f4243feb4e5cd823c37bb432763181563a7a03aa1af1080`.
  Source remains bd3d7f5. Only the two x86_64 libraries were removed from the
  tested unsigned CI artifact; retained entries are byte-identical and ZIP
  alignment and the final APK signature were verified. No recompilation,
  Pi build or tracker firmware change was performed for this replacement.
- Prefer ARM64-only APKs for the user's phone. Before linking any future
  APK, restore this backup, verify the signing certificate and include the
  plain installation guide. If the backup cannot be accessed, stop delivery
  instead of silently generating another signing key.

# Compact Android presentation restored (2026-12-26, prepared after ARM64 r2)

- The user reaffirmed the existing compact-layout requirement after the
  delivered Android dashboard wasted space above navigation, below its
  heading and inside channel cards. Treat this as a correction to the
  delivered Android presentation, not a new theme or typography redesign.
- Bootstrap marks the actual native bridge platform before mounting.
  Android's native WebView margins already exclude the system bars, so the
  web layout must not reserve another top safe-area strip. Ordinary mobile
  browsers retain their safe-area handling and 56px navigation.
- Android phone navigation is 48px high and retains 44px touch targets.
  Main content, full-bleed routes and the update banner share its height
  variable. Keep the landscape rail and native status/navigation-bar safety.
- Android phone page headings use 18px text, a 2px subtitle gap and 10px
  separation from the content. Explicitly clear the generic h2 underline,
  padding and bottom margin so those defaults cannot reopen the large gap.
- Android channel cards use 10px padding and 7px row gaps, with tighter
  status chips, line heights, counters and routing rows. Retain every status
  field, theme font and palette; leave desktop/server presentation intact.
- Validation: 628 existing web tests passed; all five changed Svelte
  components compile without warnings. Device layout validation remains
  pending. No APK, Raspberry Pi build or tracker build was started for this
  correction. Include it in the next explicitly authorized Android build.
