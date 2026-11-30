# SigLIP 2 tokenizer goldens

`siglip2-gemma.jsonl`: 301 lines of `{"text": ..., "ids": [64 IDs]}`, the contract for `internal/tokenize` ([ADR 0047](../../../docs/adr/0047-phase-4-fast-models.md) §2). Made once, outside the product, in the phase 4 spike ([docs/phase4-spike.md](../../../docs/phase4-spike.md#4-the-tokenizer)).

- **Source**: `tokenizer.model`, `tokenizer_config.json` and `special_tokens_map.json` of `onnx-community/siglip2-so400m-patch16-384-ONNX` at `29f74e673c298fd07482d8e20138179282001eb7` (`tokenizer.model` SHA-256 `61a7b147390c64585d6c3543dd6fc636906c9af3865a5548f27f31aee1d4c8e2`, the same file as in `google/siglip2-so400m-patch16-384`).
- **Reference**: Hugging Face `transformers` 5.24.1, `AutoProcessor.from_pretrained(<that folder>)` (a `SiglipProcessor` with `GemmaTokenizer`), called as `proc(text=[t], padding="max_length", max_length=64, truncation=True)["input_ids"][0]` on the text exactly as written in the line. Python 3.12 in a throwaway venv, never part of the product.
- **The texts**: English phrases and tag descriptions; Danbooru names; Japanese, Chinese, Korean and other scripts; mixed scripts; accents (composed and decomposed); full-width and half-width forms; emoji with skin tones, ZWJ sequences and flags; runs of spaces, tabs and line breaks; controls and rare characters (byte fallback); an empty string; texts longer than 64 tokens; and every 400th name of PixAI v0.9's `selected_tags.csv` (DeepGHS export at `d8cf666911a2c3d10d586d7823259192313c7eb7`).

What the lines show:

- **No lower-casing.** The processor does not lower-case although `tokenizer_config.json` says `do_lower_case: true`: `A Photo` and `a photo` give different IDs. The lines hold the text as written; lower-casing, if `internal/tokenize` does it, is a separate step before these IDs.
- **No BOS; EOS (ID 1) after the text**, then `<pad>` (ID 0) to 64. A text longer than 63 pieces is cut to 63 and EOS is kept as the 64th ID.
- **Four lines carry `"control": true`** (`<pad>`, `<eos>`, `<bos>`, `<unk>` as plain text). The processor reads these strings as the control tokens themselves (`<pad>` gives `[0, 1, 0, ...]`); SentencePiece itself and `go-sentencepiece` spell them out as `<`, the word, `>`. `internal/tokenize` spells them out, as ADR 0047 §2 decides: its test checks that these four give no control ID before EOS, not that they match. The other 297 lines are the same under both.

`github.com/eliben/go-sentencepiece` v0.7.0, with EOS appended, cut and padding as above, gives every ID of the 297 other lines; it differs only on the four control lines. SentencePiece's Python library 0.2.3 agrees with `go-sentencepiece` on all 301.

## `tokenizer.model`

A copy of the pinned file above (4.2 MB, SHA-256 checked by the test), so the golden test runs in every `go test`. It is Google's, under Apache-2.0 as `google/siglip2-so400m-patch16-384` is; the licence's text is `tokenizer.model.LICENSE`. It is test data only: the app reads the model's own copy from the models folder, downloaded with the model. With `REFLIB_TEST_MODELS` set, the tests read `$REFLIB_TEST_MODELS/siglip2/tokenizer.model` instead.
