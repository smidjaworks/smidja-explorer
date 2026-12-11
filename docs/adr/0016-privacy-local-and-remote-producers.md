# 0016: Producers are local or remote, and remote is off by default

Status: Accepted (the owner, 2026-12-01: nothing is sent; the privacy rules are built with MCP in phase 7)

## Context

Describing text and PDF files means reading their content, a possible leak unless the model is local. The address of a description server is a URL that could point anywhere. Nothing in the plan uploads an image ([0032](0032-no-reverse-lookup.md)).

## Decision

**Nothing is sent by default** (the owner, 2026-12-01). No remote producer is planned now: gallery-dl was dropped ([0032](0032-no-reverse-lookup.md)), and the description model runs in a `llama-server` on a loopback address, which is local ([0008](0008-two-tier-image-description.md)). The rules below are built in phase 7, as far as MCP needs them ([0028](0028-command-line-and-mcp-server.md)), and the rest with the first remote producer, such as a server of the owner's on another machine.

- **Every producer declares its locality.** Local: content stays on this machine. Remote: content, or something derived from it, is sent elsewhere.
- **Locality is derived, not chosen.** An endpoint on a loopback address is local; any other host is remote.
- **A policy check runs before every job**, given the producer, its locality and the file.
- **Defaults:** local producers are allowed for everything; remote producers are off globally. A remote description or resolver model also needs a rule naming it, optionally limited to a folder, covering images only unless it lists documents or text. Whether that rule stays is open.
- **The UI shows it**: a marker whenever a remote producer is enabled, and a per-file log of what was sent where.
- **An extension is a local producer** ([0072](0072-extensions-hooks-and-blocks.md)): the app reaches its tool only on a loopback address, and what the tool does beyond is the owner's tool, as `smidja` is. What the app gives it is recorded in the Sent log ("given to <extension>"), and the never-send rules apply unless switched off for that extension.
- **Downloads are not producers.** Fetching a model or the GPU pack sends nothing about the library and works with remote producers off.
- **A picture dragged from a web browser** is saved from what the browser hands over; only when the browser gives nothing but the picture's address (or a page's HTML with an `<img>`) does the app ask that address for it, as the browser did. Nothing of the library is sent, so it is not a producer either; it has its own switch in Settings › Privacy, on by default, and each request, with its host and what came back, is a row of Privacy › Sent's list of requests to the internet beside the update checks, with the host a redirect answered from (boards 131, 136).

| Remote producer                                             | Sends                                                                                                                                                |
|-------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------|
| Description or resolver model on a non-local address        | The image or text                                                                                                                                    |
| An MCP client ([0028](0028-command-line-and-mcp-server.md)) | What its tools answer about library files: facts, tags, suggestions, descriptions, palettes, metadata, sources, notes, thumbnails; never an original |

## Alternatives considered

No remote producers at all (loses a GPU box on the network), trusting the configuration (one mistyped endpoint leaks documents).

## Consequences

- Safe behaviour does not depend on remembering a setting.
- A model server elsewhere on the local network is remote and must be allowed explicitly.
- The databases hold extracted text, captions and summaries, so they are as sensitive as the files; the data folder should not sit in a synced or shared place if the originals would not.
- One more check per job, and a little UI.
