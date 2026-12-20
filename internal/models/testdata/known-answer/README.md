# Known answers for the phase 4 models

Generated images and what the three phase 4 models give for them, for the known-answer tests of [ADR 0047](../../../../docs/adr/0047-phase-4-fast-models.md). Made in the phase 4 spike (2026-11-30), from the fp32 ONNX files on ONNX Runtime's CPU provider with Pillow's pre-processing, as below.

| File               | What                                                                                                                                                                                                                    |
|--------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `red_circle.png`   | A red disc on white, 512 × 512                                                                                                                                                                                          |
| `landscape.png`    | Sky, sun, three mountain ridges, a lake, pine trees                                                                                                                                                                     |
| `anime_face.png`   | A simply drawn girl's face: long black hair, blue eyes, a smile                                                                                                                                                         |
| `checkerboard.png` | Black and white squares of 64 pixels                                                                                                                                                                                    |
| `text_page.png`    | Rows of black blocks on white, like a page of text                                                                                                                                                                      |
| `expected.json`    | Per image: its SHA-256, the SigLIP 2 image embedding (L2-normalised, 1,152 numbers), its cosine to each of eight phrases, PixAI's and JoyTag's top 15 tags with scores; per phrase: its 64 token IDs and text embedding |

## The face models

`faces/` holds the known answers of the face models ([ADR 0065](../../../../docs/adr/0065-recognising-a-person-by-face.md) §2):

| File            | What                                                                                                                                                                                                                                            |
|-----------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `portrait.jpg`  | Abraham Lincoln, photographed by Alexander Gardner on 8 November 1863: [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Abraham_Lincoln_O-77_matte_collodion_print.jpg), its rendition 500 pixels wide, as downloaded. Public domain |
| `expected.json` | The picture's SHA-256 and size; the known image without a face (`landscape.png`); YuNet's one face in the portrait, as fractions of the picture; SFace's and AuraFace's vector of that face                                                     |

Unlike the answers above, these come from the app's own worker, not from a reference implementation: `TestWriteTheFaceReferences` (`internal/app/feature/modelmanager/real_faces_check_test.go`) writes them from the catalogue's entries on ONNX Runtime 1.32.0's CPU provider, with `REFLIB_TEST_FACES`, `REFLIB_TEST_RUNTIME` and `REFLIB_WRITE_FACE_REFS=1` set. The reading of YuNet's outputs follows OpenCV's (`modules/objdetect/src/face_detect.cpp`), and the gate of ADR 0065 §9 showed the recognisers telling people apart through the same path. A detector passes by overlap (0.5 or more of the joined area), a recogniser by a cosine of 0.99 or more.

## The phase 4 models

How they were made:

- The images are drawn with Pillow from fixed shapes and seeds (no photographs, nothing of the owner's).
- Pre-processing as each model's config says, in Pillow: SigLIP 2 squash to 384 bilinear, `x/255`, mean and std 0.5; PixAI squash to 448 bilinear, mean and std 0.5; JoyTag pad to a square on white, 448 bicubic, `x/255`, CLIP mean and std.
- The outputs come from the **fp32** ONNX files on ONNX Runtime 1.32.0's **CPU** provider (the Python package), from the pinned revisions named in `expected.json`. JoyTag's scores are the sigmoid of its logits; PixAI's are its `prediction` output.
- The phrases are tokenized by the reference processor as in `internal/tokenize/testdata` (no lower-casing, EOS, padding to 64).

Tolerances seen on the RTX 3080 Ti with ONNX Runtime 1.32.0's CUDA provider against these values: SigLIP 2 fp16 image cosine 0.99998 or more, text 0.99999 or more; PixAI scores within 0.0033 with TF32 (ONNX Runtime's default) and 5e-6 without; JoyTag scores within 0.079 with TF32 and 1e-4 without. The worker resizes with libvips, not Pillow, so its own inputs differ slightly: the test should compare by cosine and by top tags, not number for number.
