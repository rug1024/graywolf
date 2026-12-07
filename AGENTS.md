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

# Repeat auto-ACK spacing queued (2026-12-07)

- The user accepted considering SE7ENT4 / KM7BJY's on-air findings on PR #641
  and queued upstream PR #713 for the next Raspberry Pi server build.
  Reference: https://github.com/chrissnell/graywolf/pull/713
- This is queued work, not an already integrated or tested change. Preserve
  configured RF ACK paths (including RFONLY/NOGATE) and reply-channel routing
  when resolving the shared SendAutoAck changes with PR #641.
- Review the RF-channel scope before integrating: #713 currently keys spacing
  by transport, peer and message ID, without distinguishing RF channels.
  Validate same-message copies on VHF and LoRa, the 30-second boundary and
  failed-submit retries alongside the existing message regression tests.
- Keep the supplied Signal/map typography unchanged as requested. This queue
  entry does not authorize starting a build or posting a GitHub comment.
