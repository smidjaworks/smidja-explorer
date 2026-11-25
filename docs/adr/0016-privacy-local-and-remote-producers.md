# 0016: Producers are local or remote, and remote is off by default

Status: Proposed

## Context

Describing text and PDF files means reading their content, a possible leak unless the model is local. The captioner endpoint is a URL that could point anywhere. Nothing in the plan uploads an image ([0032](0032-no-reverse-lookup.md)).

## Decision

- **Every producer declares its locality.** Local: content stays on this machine. Remote: content, or something derived from it, is sent elsewhere.
- **Locality is derived, not chosen.** An endpoint on a loopback address is local; any other host is remote.
- **A policy check runs before every job**, given the producer, its locality and the file.
- **Defaults:** local producers are allowed for everything; remote producers are off globally. A remote caption or resolver model also needs a rule naming it, optionally limited to a folder, covering images only unless it lists documents or text. Whether that rule stays is open.
- **gallery-dl** is allowed by its own switch in settings, off by default, instead of a rule ([0009](0009-source-capture.md)). Pasting a URL into capture is the owner asking for that request; background enrichment needs its own switch.
- **The UI shows it**: a marker whenever a remote producer is enabled, and a per-file log of what was sent where.
- **Downloads are not producers.** Fetching a model, the GPU pack or gallery-dl sends nothing about the library and works with remote producers off.

| Remote producer | Sends |
|---|---|
| gallery-dl download or enrich | A post URL, with the owner's cookies for that site |
| Captioner or resolver on a non-local endpoint | The image or text |

## Alternatives considered

No remote producers at all (loses a GPU box on the network), trusting the configuration (one mistyped endpoint leaks documents).

## Consequences

- Safe behaviour does not depend on remembering a setting.
- A model server elsewhere on the local network is remote and must be allowed explicitly.
- The databases hold extracted text, captions and summaries, so they are as sensitive as the files; the data folder should not sit in a synced or shared place if the originals would not.
- One more check per job, and a little UI.
