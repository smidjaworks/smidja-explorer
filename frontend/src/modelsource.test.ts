import { describe, expect, it } from "vitest";
import { addressLabel, fileSource, shaEnds, shortCommit, sourcePages } from "./modelsource";

const VISION =
  "https://huggingface.co/onnx-community/siglip2-so400m-patch16-384-ONNX/resolve/29f74e673c298fd07482d8e20138179282001eb7/onnx/vision_model_fp16.onnx";
const TOKENIZER =
  "https://huggingface.co/google/siglip2-so400m-patch16-384/resolve/dd658faac399427308559e2c3ac1e99cbe43845d/tokenizer.model";

describe("modelsource (board 217)", () => {
  it("reads a Hugging Face address as its repository, commit and path", () => {
    expect(fileSource(VISION)).toEqual({
      page: "https://huggingface.co/onnx-community/siglip2-so400m-patch16-384-ONNX",
      label: "huggingface.co/onnx-community/siglip2-so400m-patch16-384-ONNX",
      commit: "29f74e673c298fd07482d8e20138179282001eb7",
      path: "onnx/vision_model_fp16.onnx",
    });
  });

  it("reads a raw GitHub address as its repository, and any other by its host", () => {
    expect(fileSource("https://raw.githubusercontent.com/ggml-org/llama.cpp/1715275/LICENSE").page).toBe(
      "https://github.com/ggml-org/llama.cpp",
    );
    expect(fileSource("https://github.com/ggml-org/llama.cpp/releases/download/b12774/llama.zip")).toEqual({
      page: "https://github.com/ggml-org/llama.cpp",
      label: "github.com/ggml-org/llama.cpp",
      commit: "b12774",
      path: "llama.zip",
    });
    expect(fileSource("https://developer.download.nvidia.com/compute/x.zip")).toEqual({
      page: "",
      label: "developer.download.nvidia.com",
      commit: "",
      path: "compute/x.zip",
    });
  });

  it("lists the model's page first, then each other repository once", () => {
    const home = "https://huggingface.co/google/siglip2-so400m-patch16-384";
    expect(sourcePages(home, [VISION, VISION, TOKENIZER])).toEqual([
      "https://huggingface.co/google/siglip2-so400m-patch16-384",
      "https://huggingface.co/onnx-community/siglip2-so400m-patch16-384-ONNX",
    ]);
  });

  it("shortens a commit and a SHA-256 and writes an address without its scheme", () => {
    expect(shortCommit("29f74e673c298fd0")).toBe("29f74e6");
    expect(shaEnds("7a805923aaaaaaaa096a")).toEqual({ start: "7a805923", end: "096a" });
    expect(addressLabel("https://onnxruntime.ai/")).toBe("onnxruntime.ai");
  });
});
