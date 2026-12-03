# Known answers for the phase 4 models

Generated images and what the three phase 4 models give for them, for the known-answer tests of [ADR 0047](../../../../docs/adr/0047-phase-4-fast-models.md). Made in the phase 4 spike ([docs/phase4-spike.md](../../../../docs/phase4-spike.md#6-reference-vectors)).

| File               | What                                                                                                                                                                                                                    |
|--------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `red_circle.png`   | A red disc on white, 512 × 512                                                                                                                                                                                          |
| `landscape.png`    | Sky, sun, three mountain ridges, a lake, pine trees                                                                                                                                                                     |
| `anime_face.png`   | A simply drawn girl's face: long black hair, blue eyes, a smile                                                                                                                                                         |
| `checkerboard.png` | Black and white squares of 64 pixels                                                                                                                                                                                    |
| `text_page.png`    | Rows of black blocks on white, like a page of text                                                                                                                                                                      |
| `expected.json`    | Per image: its SHA-256, the SigLIP 2 image embedding (L2-normalised, 1,152 numbers), its cosine to each of eight phrases, PixAI's and JoyTag's top 15 tags with scores; per phrase: its 64 token IDs and text embedding |

How they were made:

- The images are drawn with Pillow from fixed shapes and seeds (no photographs, nothing of the owner's).
- Pre-processing as each model's config says, in Pillow: SigLIP 2 squash to 384 bilinear, `x/255`, mean and std 0.5; PixAI squash to 448 bilinear, mean and std 0.5; JoyTag pad to a square on white, 448 bicubic, `x/255`, CLIP mean and std.
- The outputs come from the **fp32** ONNX files on ONNX Runtime 1.32.0's **CPU** provider (the Python package), from the pinned revisions named in `expected.json`. JoyTag's scores are the sigmoid of its logits; PixAI's are its `prediction` output.
- The phrases are tokenized by the reference processor as in `internal/tokenize/testdata` (no lower-casing, EOS, padding to 64).

Tolerances seen on the RTX 3080 Ti with ONNX Runtime 1.32.0's CUDA provider against these values: SigLIP 2 fp16 image cosine 0.99998 or more, text 0.99999 or more; PixAI scores within 0.0033 with TF32 (ONNX Runtime's default) and 5e-6 without; JoyTag scores within 0.079 with TF32 and 1e-4 without. The worker resizes with libvips, not Pillow, so its own inputs differ slightly: the test should compare by cosine and by top tags, not number for number.
