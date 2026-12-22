# 0012: Raw evidence, then a re-runnable merge into tags

Status: Accepted. The numbers are in [0045](0045-phase-3-merge-review-and-search.md)

Diagram: [from evidence to tags](../diagrams/pipeline.svg).

## Context

Many sources say something about a file: embedded metadata, its name, its download origin, its post, a tagger, a caption model, a classifier, the owner. They disagree and spell things differently, and the rules for combining them will keep improving.

## Decision

**1. Collect raw evidence.** Every producer writes what it found, untouched, as a record identified by file, view, producer, model, kind and, where it belongs to one post, that post. The same identity written again replaces the record.

| Producer                            | Evidence                                                                                                                |
|-------------------------------------|-------------------------------------------------------------------------------------------------------------------------|
| Manual                              | Tags and notes added by hand                                                                                            |
| Embedded metadata                   | EXIF, XMP keywords, PNG text chunks (an AI image's prompt)                                                              |
| Sidecar files                       | Same-named `.txt` tags, `.json` or `.yaml` metadata                                                                     |
| Filename                            | Site and post from name patterns                                                                                        |
| Recorded origin                     | Host and referrer URL                                                                                                   |
| Source post                         | Author, caption, hashtags, site tags                                                                                    |
| Embedder                            | A vector, stored in the vector table, where the classifier reads it                                                     |
| Tagger                              | Raw tags with scores above a threshold                                                                                  |
| Captioner                           | Caption text and structured fields                                                                                      |
| Classifier                          | Category and character scores ([0013](0013-categorisation.md), [0010](0010-typed-tags-and-character-identification.md)) |
| Matcher                             | Matches to a tag's description, on request ([0036](0036-tags-with-a-description-matched-on-demand.md))                  |
| Caption match                       | Tags whose words or meaning the file's description has ([0036](0036-tags-with-a-description-matched-on-demand.md))      |
| Face detector, recogniser and match | The faces found, that they were read, and the person a face is like ([0065](0065-recognising-a-person-by-face.md))      |
| Leftover resolver                   | The known tag a new name is, chosen by the description model (step 3 below)                                             |
| Extension                           | Source claims of an extension the owner runs ([0072](0072-extensions-hooks-and-blocks.md))                              |

A tag added by hand is stored as confirmed at once, outside the merge; one taken off by hand is stored as rejected ([0034](0034-tags-added-by-hand.md)).

**2. Merge into tag suggestions**, deterministically, per file:

1. **Normalise** each raw name to its key, with its kind: stated by its source (a namespace, an artist or person field, a creator, a site's account role) or guessed for a bare name. Look it up by kind family: a stated identity kind (character, series, person, artist) finds only a tag of that kind, by name or other name; a stated descriptive kind finds the descriptive kinds, its own first; a bare name finds the one tag of its name in any kind, else an other name. A name that finds nothing is a new name of its stated or guessed kind ([0049](0049-tag-identity-aliases-and-relations.md) §5, §8).
2. **Merge by trust.** The one trust order; other records refer to it:

   | Rank | Producers                                                                                                                                                     | Why                                                                                      |
   |------|---------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------|
   | 1    | Manual                                                                                                                                                        | The owner said so                                                                        |
   | 2    | Source post, sidecar files                                                                                                                                    | Written by the artist or curated by people                                               |
   | 3    | Embedded metadata, filename, recorded origin, an extension's source claims ([0072](0072-extensions-hooks-and-blocks.md)), confidence capped below a sidecar's | Factual but narrow                                                                       |
   | 4    | Tagger, face match                                                                                                                                            | Curated training tags, blind to anything newer; a person's face, by the owner's examples |
   | 5    | Classifier                                                                                                                                                    | The owner's examples and category phrases                                                |
   | 6    | Matcher, caption match, leftover resolver                                                                                                                     | A language model's answers and words                                                     |

   Agreement raises confidence; the formula, the thresholds and the trust of each producer are in [0045](0045-phase-3-merge-review-and-search.md). Disagreement on a single-valued kind (medium alone: a file has any number of artists, people, characters and series) becomes a conflict for review; a best candidate below the threshold becomes an "unsure" review item.
3. **Resolve leftovers.** A file's new names (raw tags no tag or alias has) go to the description model on its server, each with the known tags it may be, and the file's description as context; it may only choose one of those candidates or "none". Its answers are evidence of the producer `resolver` for the next merge; a name it maps nowhere stays a new name for the owner. How the candidates are found and what an answer counts for is in [0045](0045-phase-3-merge-review-and-search.md) §10.

The merge replaces what it wrote last time, suggestions and review items (conflicts, unsure picks, unresolved raw tags, proposed tags), so unsupported suggestions disappear. It never changes a tag the owner confirmed or rejected. It confirms a tag itself only where the owner made a rule for that tag and the classifier's score reaches it (`merge.Automatic`, [0085](0085-scoring-methods-and-tags-put-on-by-a-rule.md)).

**A file whose content changes** (a listing finds another size or modified time): in the listing's transaction the library clears its probe (size, hashes, format) and drops the evidence of producers that read content: embedded metadata, embedder, tagger, captioner, classifier, matcher, caption match and the three of the faces (`contracts.ContentProducers`). Tags added or taken off by hand, sidecar files, the name, the recorded origin and source posts stay. The backlog reads the file again and the merge re-derives; vectors are replaced on the next embed. A rename or move is not a change of content.

## Consequences

- The merge re-runs over the library in minutes when other names, trust order or thresholds change.
- Tagger evidence costs about 100 to 150 MB at 150k images.
- Every suggestion can show the producers supporting it. A new producer just writes evidence.
- The resolver needs the description model; without one, new names stay new names for the owner.
- Rejected: producers writing tags directly (no re-derivation, overwrites), a language model doing the whole merge (invents names, slow, not reproducible).
