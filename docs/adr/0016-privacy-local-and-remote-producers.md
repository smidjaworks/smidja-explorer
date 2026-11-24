# 0016: Producers are local or remote, and remote is off by default

Status: Proposed (2026-11-22)

## Context

Describing text and PDF files means reading their content, which the owner flagged as a possible data leak; with a local model it is safe. The current plan already has one feature that uploads content (reverse image lookup), and the captioner endpoint is a URL that could point anywhere.

## Decision

- **Every producer declares its locality.** Local means content stays on this machine. Remote means content, or something derived from it, is sent elsewhere.
- **Locality is derived, not chosen.** A captioner endpoint on a loopback address is local; any other host is remote.
- **A policy check runs before every job.** It takes the producer, its locality and the file, and allows or denies.
- **Defaults:** local producers are allowed for everything. Remote producers are off globally. Switching them on is not enough by itself: each remote producer needs a rule naming it, optionally limited to a folder, and a rule covers images only unless it lists documents or text explicitly.
- **The UI shows it.** A visible marker whenever a remote producer is enabled, and a per-file log of what was sent where.
- **Downloads are not producers.** Fetching a model, the GPU pack or gallery-dl sends nothing about the library, so the policy does not apply to it and it works with remote producers off.

What each remote producer sends:

| Producer | Sends |
|---|---|
| gallery-dl download or enrich | A post URL, with the owner's cookies for that site |
| Captioner or resolver on a non-local endpoint | The image or text |

Pasting a URL into the capture screen is the owner asking for that request, so capture needs no rule. Background enrichment does.

## Alternatives considered

- **No remote producers at all**: simplest and safest, but loses the option of a GPU box on the local network. (It also lost reverse lookup, which [0032](0032-no-reverse-lookup.md) has since dropped.)
- **Trust the user to configure it correctly**: one mistyped endpoint sends documents off the machine.

## Consequences

- Safe behaviour does not depend on remembering a setting.
- A model server on another machine on the local network counts as remote and must be allowed explicitly.
- The databases hold extracted text, captions and summaries, so they are as sensitive as the files they describe. The data folder should not sit in a synced or shared location if the originals would not.
- One more check on every job, and a small amount of UI.

## Amended 2026-11-24

Reverse lookup by image and by MD5 no longer exist ([0032](0032-no-reverse-lookup.md)), so nothing in the plan uploads an image any more. gallery-dl is allowed by its own switch in settings, off by default, in place of a rule. The one producer a rule still names is a caption or resolver model on another machine; whether that stays is open.
