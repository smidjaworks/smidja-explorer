---
id: guide.running-extensions
title: When your extension runs
chapter: Extensions
lead: What the app does with an error, when it calls again, how your tool hears of changes, how much fits in a call, and where to look when something goes wrong.
version: 0.1.0
minutes: 7
screens: [boards 191, 194]
---

# When your extension runs

[Writing an extension](writing-extensions.md) shows one call and its reply. This article is about the others: calls that fail, come twice, are too large, or arrive because something changed.

## Errors and retries

When your tool can't answer, it says why with a code, and a message of up to 500 characters that the owner may read:

```json
{ "protocol": 1, "error": { "code": "rate_limited", "message": "The service allows no more today.", "retryAfter": 3600 } }
```

```props
invalid: You don't understand the request. Counts as a failure.
not_found: You have nothing for this. An answer, not a failure.
unavailable: You can't work just now, for example with no connection. Not a failure.
rate_limited: Too many calls. Not a failure.
unsupported: You don't serve this hook point. It is shown and logged, nothing more: the app calls it again as before.
internal: Something broke in your tool. Counts as a failure.
```

`retryAfter` is in seconds, at most 3,600: how long the app waits before it tries again in the background.

What the owner starts is never sent again by itself. Work in the background, such as events and previews, is tried again after 2, 10 and 60 seconds, then given up. That happens when your tool doesn't answer, breaks off or takes too long, on an HTTP status of 500 or more, and on `unavailable`, `rate_limited` and `internal`.

A repeated call has the same `call.id`, and `attempt` counts up from 1 to 4.

> **Tip**
> Make every call safe to repeat. Remember the IDs of the calls you finished, and give the same answer again instead of doing the work twice.

## Hear of changes

Your tool can be told when files and tags change. Name each event in both `hooks` and `events`, and ask for the permission `events.files` or `events.tags`. This is the `data` of such a call:

```json
{
  "event": "tags.changed",
  "seq": 118,
  "changes": [{ "ref": 42, "added": ["sleeping"], "removed": [] }],
  "reset": false,
  "by": "owner"
}
```

Answer within 10 seconds with the status 204 and nothing else. Changes come in batches, at most one every 2 seconds and always in order.

```props
seq: Goes up by one with each batch, and starts at 1 again when the app starts. A gap means you missed something.
by: Who made the change: owner, cli, mcp, scan, job or extension.
reset: When true, there are no changes in the batch: read again what you need, as something was left out.
```

A `reset` comes when too much changed at once, when a batch was given up, or when a folder joined or left the library. Nothing is kept while the app is closed or your extension is off, so read what you need when your tool starts, too.

Your own writes don't come back to you as events, whether a reply asked for them or `smidja` made them during a call.

## What fits in a call

```props
A request: 16 MiB.
A reply: 256 KiB for source.find and events; 8 MiB for the others.
A view: 256 KiB of JSON and 200 blocks. Pictures aren't counted in it; each may have 4 MiB.
Time for view: 5 seconds.
Time for events: 10 seconds.
Time for action: 15 seconds.
Time for file.preview: 30 seconds.
Time for source.find and canvas.call: 60 seconds.
Time for files.command: 10 minutes.
```

After a start, your tool has 15 seconds to be ready.

A command on a folder comes in batches of at most `max` files. A batch can be smaller when the files carry a lot of facts, and `batch.count` can grow on the way: the last batch is the one whose `index` equals `count`. A command on picked files is always one call. If it doesn't fit, nothing is sent and the owner is told to try fewer files.

## What you're given, and what you can write

A file the owner's privacy rules hold back has only its `ref`, its `kind` and `"held": true`. Leave it out of your work: a reply can't write to it, nor to a file the call didn't give.

Long texts are cut with "…": a note, a description or a prompt at 20,000 characters, a tag at 200. `location` is there only when the file has a position; names of places alone aren't given.

Of what a reply asks for, the app writes only what changes something, and the owner sees how many files really changed. Writes that were refused or failed are told too. A reply that changes nothing makes no step to undo.

Your tool can also run `smidja` for more than a call gives it. Set `SMIDJA_CALL` to the `call.id` for it: its changes then count as your extension's. It works only until you've answered that call.

## Where your tool runs

The app starts your tool in the extension's folder when it's first needed, and stops it after `idleAfterMinutes` without a call, 10 when you don't say.

```props
SMIDJA_PORT: The port to listen on, at 127.0.0.1. The app also puts it in place of {port} in the arguments.
SMIDJA_KEY: The key every call carries. Refuse a call without it, and say so with checksKey in the manifest.
PYTHONDONTWRITEBYTECODE: Set for Python, so that it makes no __pycache__ in the folder.
```

A tool you start yourself and add by its address isn't told the key, so it can't check it: listen on 127.0.0.1 only.

Never write into the extension's own folder. For Node and Python every file in it counts, and a change switches the extension off as **Changed on disk**. Keep settings and caches in a folder of your own elsewhere.

The owner agrees to the whole command: the program's path and each argument. With the runtime `command`, the files in the folder that your arguments name count too, but not what those files load. A Docker image is fetched by Docker before the first start, and its container sees none of the owner's folders.

## Find what went wrong

- What your tool prints is in `logs\extensions\<id>.log` in the data folder.
- Every call is a line of `logs\extensions.jsonl`, and the latest 20 are on the extension's page under **Activity**.
- **Check** on its page, or `smidja extension check`, calls your tool with made-up files and says what doesn't fit.

Three failures within a minute switch the extension off. A failure is a call that ran out of time or broke off, a reply that is too large or doesn't fit the schema, the errors `invalid` and `internal`, and a crash. So answer a mistake in a form with `errors`, not with `invalid`, and a service that is down with `unavailable`.

## Related

- [Writing an extension](writing-extensions.md)
- [Blocks, each beside its JSON](extension-blocks.md)
- [Using extensions](extensions-in-use.md)
