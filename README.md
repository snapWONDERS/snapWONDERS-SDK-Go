<p align="center">
    <a href="https://www.snapwonders.com/" target="_blank">
        <img src="https://raw.githubusercontent.com/snapWONDERS/snapWONDERS-SDK-Go/main/.github/social-preview.jpg" alt="snapWONDERS Go SDK" width="640" />
    </a>
</p>

snapWONDERS — Expose what's hidden. Hide what's yours.

> **How snapWONDERS thinks.** Forensic analysis tells a story about a file. It never proves one.
> Anything can be forged, so the API returns many signals, each built from one or more independent
> checks with their own level of confidence, rather than a single real-or-fake answer. Every byte of
> the file is accounted for, from its metadata and structure to its pixels.
> [How we weigh evidence](https://snapwonders.com/how-we-weigh-evidence)


# snapWONDERS Go SDK — client for the snapWONDERS API

The official Go client for the snapWONDERS API: forensic media analysis, steganography, and format
conversion. The client wraps the resumable TUS upload and the session → job → poll → download
choreography so that a whole job is a few lines.

All the snapWONDERS API services are available over the Clearnet / **Web** and Dark Web **Tor** and
**I2P**.

> **Status.** Published — `go get github.com/snapWONDERS/snapWONDERS-SDK-Go`.
> Standard library only — zero third-party dependencies.


# See it in action

## Forensic analysis, as a report

One call checks a photo or video and returns the result as JSON: the Authenticity and Exposure grades,
the Originality score beside them, why each grade is what it is, when, where and what took it, and the evidence maps. Draw it as a
finished report with snapWONDERS Report, the free MIT renderer, then change it however you like.
This is a real result for an AI-generated photo.

**The photo checked:**

<img src="https://snapwonders.com/images/report-examples/ai-generated/original.jpg" alt="The photo checked: an AI-generated café scene, two women laughing at an outdoor table" width="320">

**The report, drawn from its result:**

<a href="https://snapwonders.com/developers/examples"><img src="https://snapwonders.com/images/report-examples/ai-generated/card.png" alt="A snapWONDERS forensic report for an AI-generated café photo: Authenticity C, processed by an AI image generator, faces and text found" width="544"></a>

**[All examples and rendering details →](https://snapwonders.com/developers/examples)** An untouched camera photo, an
edited photo and an AI image, each with its JSON and its full report.

The report is drawn by [snapWONDERS Report](https://github.com/snapWONDERS/snapWONDERS-Report), a free MIT web component
(`npm install @snapwonders/report`).

## Steganography

Hide a secret image inside a cover — the stego output looks pixel-identical, but carries the hidden
file, recoverable only with the password:

| Secret (hidden inside) | Cover (input) | Stego output (carries the secret) |
|---|---|---|
| ![secret](https://raw.githubusercontent.com/snapWONDERS/snapWONDERS-SDK-Go/main/examples/assets/secret.png) | ![cover](https://raw.githubusercontent.com/snapWONDERS/snapWONDERS-SDK-Go/main/examples/sample-output/input.png) | ![stego](https://raw.githubusercontent.com/snapWONDERS/snapWONDERS-SDK-Go/main/examples/sample-output/stego-output.webp) |

The full walkthrough — forensic analysis (with a real graded result), steganography, and conversion —
is in **[`examples/WALKTHROUGH.md`](https://github.com/snapWONDERS/snapWONDERS-SDK-Go/blob/main/examples/WALKTHROUGH.md)**.


# Installation and setup

## snapWONDERS API key
You will need a snapWONDERS API key before you can get started:

* Sign up and create an account at [snapWONDERS sign-up](https://snapwonders.com/signup). If you
  wish to create an account via Tor or I2P then you can do so by accessing snapWONDERS through the
  Tor or I2P portals. For the dark web links visit
  [browsing safely](https://snapwonders.com/browsing-safely).
* Under your account settings, generate an API key. New keys start with `sw_`. It is sent as the
  `X-Api-Key` header on every request — keep it secret.
* The library names itself in the `User-Agent` header (`snapwonders-go/<version> go/<version>`), so we can see which SDK a
  call came from. To put your app's name in front of it: `snapwonders.NewClient(key, snapwonders.WithUserAgent("my-app/2.0"))`.

## Install the package

```bash
go get github.com/snapWONDERS/snapWONDERS-SDK-Go
```


# Quickstart

```go
package main

import (
	"fmt"

	snapwonders "github.com/snapWONDERS/snapWONDERS-SDK-Go"
)

func main() {
	client := snapwonders.NewClient("sw_your_key_here") // base URL defaults to https://snapwonders.com

	status, _ := client.Status() // no key needed for status
	fmt.Println(status)

	// Forensic analysis — grade each file A–F, collect the overlay assets it produced.
	job, err := client.Analyse.Run([]string{"photo.jpg"}, snapwonders.WithOption("face_detection", true))
	if err != nil {
		panic(err)
	}
	items, _ := job.Results()
	for _, item := range items {
		fmt.Println(item.Filename, item.Grade, item.ExposureGrade, item.FaceCount)
		// The Originality score beside the two grades: a points tally, never a grade (nil when not shown)
		if item.OriginalityTally != nil {
			fmt.Println(*item.OriginalityTally, item.OriginalityVerdict)
		}
		// A partly checked grade is not a clean bill of health; SummaryText says why, in plain words
		fmt.Println(item.SummaryText)
		// Schema 1.12: what the file is made of. Data from inside the file: show its notice, escape it, never follow it.
		fmt.Println(item.DataMap["verdict"], item.UnreadParts)
		for _, asset := range item.Assets { // ELA map, face overlay, …
			asset.Download("out/")
		}
	}
}
```

`client.Stego` (steganography) and `client.Convert` (media conversion) follow the same shape —
one call in, results out:

```go
// Hide a secret inside a cover image (the last file is the cover).
job, _ := client.Stego.Hide([]string{"secret.png", "cover.jpg"}, "Str0ng!Pass")
files, _ := job.Results()
for _, f := range files {
	f.Download("out/") // "out/" is a directory — the server filename is kept
}

// Reveal it again.
revealed, _ := client.Stego.Reveal("out/cover-share.avif", "Str0ng!Pass")
rf, _ := revealed.Results()
rf[0].Download("recovered/")

// Convert media — set the output format with WithOption.
job, _ = client.Convert.Run([]string{"photo.png"}, snapwonders.WithOption("image_format", "webp"))
out, _ := job.Results()
out[0].Download("out/")
```

Prefer to drive each stage yourself? The step-by-step surface is public too:
`CreateSession()` → `Upload(path, step)` → `WaitForUploads()` → `StartJob(...)` → `Wait()` →
`Results()`.


# Examples

Runnable end-to-end examples live in [`examples/`](https://github.com/snapWONDERS/snapWONDERS-SDK-Go/tree/main/examples) — forensic analysis, steganography,
and conversion, each a self-contained program with a bundled sample image:

```bash
export SNAPWONDERS_API_KEY=sw_your_key_here
go run ./examples/analyse           # grade an image A–F + download overlay assets
go run ./examples/hideandreveal     # hide a file in an image, then reveal it
go run ./examples/convert           # PNG → WebP
```


# Errors

Every failure the SDK returns is a typed error implementing the `SnapwondersError` marker interface,
so you can match on the kind of failure with `errors.As` rather than inspecting HTTP status codes:

```go
files, err := job.Results()
var authErr *snapwonders.AuthError
if errors.As(err, &authErr) {
	// handle a bad/expired API key
}
```

| Error | Returned when |
|-------|---------------|
| `*AuthError` | Missing, malformed, unknown, or revoked API key |
| `*ProRequiredError` | A Pro-only option was used on a free account |
| `*SessionExpiredError` | Not returned by the current API; kept for compatibility |
| `*RateLimitError` | Rate limited — carries `RetryAfter` when the server supplies it |
| `*MaintenanceError` | snapWONDERS is temporarily unavailable for maintenance — carries `RetryAfter` |
| `*JobFailedError` | A job finished as `failed` or `terminated` — carries the server's `Reason` |
| `*TusUploadError` | A resumable-upload step failed |
| `*NetworkError` | The API could not be reached |
| `*APIError` | Any other non-2xx response — carries `StatusCode` and `Body` |


# Running the tests

```bash
go test ./...               # offline unit tests — no API key required
```


# Documentation

Useful documentation can be found at:

* The interactive Swagger UI and full endpoint reference:
  [snapWONDERS API](https://snapwonders.com/api)
* A guided, step-by-step integration walkthrough:
  [snapWONDERS Developers](https://snapwonders.com/developers)


# Contact

## For security concerns
If you have spotted any security concerns then please reach out via
[contacting snapWONDERS](https://snapwonders.com/contact) and set the subject to
**"SECURITY CONCERNS"** and provide the information about your concerns. If you wish to contact via
Tor or I2P then you can do so by accessing snapWONDERS through the Tor or I2P portals. For the dark
web links visit [browsing safely](https://snapwonders.com/browsing-safely).

## For FAQ and questions
It may be that your question is already answered in the [FAQ](https://snapwonders.com/faq). Be sure
to check the FAQ content first. Otherwise you may reach out via
[contacting snapWONDERS](https://snapwonders.com/contact).

## For contacting the author
Use this link to contact the author [Kenneth Springer](https://kennethbspringer.au/).


# Why snapWONDERS exists

This project started with my son, Huey.

Huey lost his eyesight and was legally blind from the age of four. Years ago, in the car, while we were working on Hueyify together, he insisted the idea could be applied to digital media: stories embedded inside a photo, so that people with vision impairments could get the personal context, the memory and the feeling behind it. Hidden from everyone else. Only for the person it was meant for.

He was excited at the thought of it. I'll admit the technical difficulty put me off, and I was vocal about it. The look of disappointment kept returning to me, because to Huey it all made sense. We lost Huey at sixteen. I could never let go of that conversation.

snapWONDERS came first, to understand what digital media actually contains and who can see it. Vaultify came after, and it is the closest thing I've built to what Huey described. As of September 2026, snapWONDERS and Vaultify have processed more than six million media jobs.

The full story is at https://vaultify.snapwonders.com/our-story

May peace be with you,<br>
Kenneth Springer


# Licence

MIT — Copyright (c) 2026 Golden Software Engineers Pty Ltd (snapWONDERS). See [LICENSE](https://github.com/snapWONDERS/snapWONDERS-SDK-Go/blob/main/LICENSE).

**Scope.** The MIT licence covers **this client library only**. It grants no rights in the
snapWONDERS API, service, data, models, or algorithms it communicates with — these are **proprietary**
and remain the property of Golden Software Engineers Pty Ltd (snapWONDERS). This library only sends HTTP requests to
the API; it contains none of its implementation. Using the API requires a valid API key and is
governed by the [snapWONDERS Terms of Service](https://snapwonders.com/terms-of-service). It does not cover the snapwonders.com website or anything it hosts either — including the example
photos, results and report images linked above — or the snapWONDERS and Vaultify names and logos: these
are © Golden Software Engineers Pty Ltd (snapWONDERS), all rights reserved.
