# Changelog

All notable changes to the `snapwonders` Go client are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.2.0] — unreleased

### Added
- **Result schema 1.12 (#923):** `AnalyseItem.DataMap` (the photo's file data map in plain words),
  `LeftoverData` (what leftover metadata still holds) and `UnreadParts` (the parts that could not be read).
  The first two are **data from inside the file**: show their `notice`, treat the text as data, never as
  instructions, and escape it (`html/template`) wherever you display it.

## [0.1.9] — unreleased

### Added
- **Result schema 1.11:** `AnalyseItem.OriginalityTally` (`*float64`) (the Originality score, 0–100 to one decimal place — a points tally shown
  beside the two grades, never a grade) and `OriginalityVerdict` (`original`, `inconclusive` or `not_original`).
  Empty when no tally is shown.
- Typed fields for what was only in the raw result: `ExposureGrade`, `Confidence`, `ExposureConfidence`, `GradePartialCoverage` / `ExposurePartialCoverage` (`*bool`), `SummaryText` and `Explanation`. The partial-coverage flags are also true when
  part of the file could not be read (the explanation then lists `file_structure` under `not_assessed`).

## [0.1.8] — 2026-11-22

### Changed
- README: names the free MIT web component that draws the report, snapWONDERS Report
  (https://github.com/snapWONDERS/snapWONDERS-Report, `npm install @snapwonders/report`). No code changes.

## [0.1.7] — 2026-11-20

### Changed
- README: forensic analysis comes first, with a real example — the photo checked and the report drawn
  from its result — linking to the developer report examples at
  https://snapwonders.com/developers/examples. Steganography follows. No code changes.
- README: the MIT licence scope now also says it does not cover the snapwonders.com website or what it
  hosts, or the snapWONDERS and Vaultify names and logos.

## [0.1.6] — 2026-11-09

### Added
- **`AnalyseItem.FaceCountByConfidence`** (`*FaceConfidenceCounts`) — `FaceCount` split into
  `High`, `Moderate` and `Low` confidence. When only `Low` is non-zero the photo may contain
  faces; treat it as possible, not as none. Nil for video or when face detection did not
  run. `FaceCount` itself no longer counts the same face twice.

## [0.1.5] — 2026-11-03

### Security
- **Path traversal in `Download(dir)` fixed (CWE-22).** When downloading into a directory, the
  server-supplied asset name was joined to the path unchanged, so a name containing `../` or `..\`
  could write a file outside the chosen directory. The name is now reduced to its final component
  (`SafeName`): `/`, `\` and `:` are all treated as separators, and `.`, `..` or an empty name
  becomes `download`. Downloading to an explicit file path is unchanged. **Upgrade recommended.**
  Reported under our Vulnerability Disclosure Policy.

## [0.1.4] — 2026-10-23

### Fixed
- **`terminated` is now a terminal job state.** Waiting on such a job stops and raises the
  job-failed error, the same as `failed`, instead of polling until the timeout.

## [0.1.1] — 2026-08-16

### Added
- **Direct upload.** Files at or under the server's cap (95 MB by default) now go up in a single
  `POST /api/upload` instead of the TUS create/PATCH sequence — one round trip instead of three,
  which matters most over Tor and I2P.
- `UploadError` for direct-upload failures, and `UploadFailure`, an interface both it and
  `TusUploadError` satisfy. Which upload path runs is chosen by file size, so matching on one
  concrete type would mean matching one that only occurs for some file sizes:

      var uf snapwonders.UploadFailure
      if errors.As(err, &uf) { ... }

- `DefaultMaxUploadBytes`, mirroring the server's own fallback.

### Changed
- `AnalyseSession`, `ConvertSession` and `StegoSession` gain `MaxUploadBytes`, read from the
  session-create response, so the cap can move server-side without an SDK release.
- `Session.Upload` returns the server's `storage_uid` for direct uploads and the TUS path for large
  ones. Previously it was always the TUS path. Neither value is needed for the normal flow —
  uploads are confirmed with `Files`/`WaitForUploads` and jobs are keyed by `UploadUID`.

### Unchanged
- The TUS implementation is untouched. TUS remains the path for files over the cap, and is still
  what handles resumption on an unreliable connection.
- Still standard library only — zero third-party dependencies.

## [0.1.0] — 2026

Initial release.

- Official Go client for the snapWONDERS API, covering all three product areas: `client.Stego`
  (hide & reveal), `client.Analyse` (forensic media analysis), and `client.Convert` (media
  conversion).
- Resumable upload and the session → job → poll → download flow wrapped internally, so a whole job
  is a single call (e.g. `client.Stego.Hide([]string{...}, "password")`). One-shot helpers plus
  step-by-step session/job control.
- Polling backs off with jitter and honours a server-supplied poll interval, to stay light under load.
- Typed errors implementing the `SnapwondersError` marker: `AuthError`, `ProRequiredError`,
  `SessionExpiredError`, `RateLimitError`, `MaintenanceError`, `JobFailedError`, `TusUploadError`,
  `NetworkError`, `APIError`.
- Zero third-party dependencies — standard library only.
