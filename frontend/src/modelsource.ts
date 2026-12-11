// Where a model's files come from (board 217): the repository each file is
// pinned to, read from its address. A Hugging Face address names its
// repository and the commit after resolve/; a raw GitHub address names its
// repository and commit too, a GitHub release's its repository and tag;
// any other address is shown by its host. The
// DTO carries the addresses (files[].url) and the model's page (homepage);
// nothing here calls Go.

/** Where one file comes from: the page to open (empty when there is none), its words, the commit and the path in it. */
export interface FileSource {
  readonly page: string;
  readonly label: string;
  readonly commit: string;
  readonly path: string;
}

const HUGGING_FACE = /^https:\/\/huggingface\.co\/([^/]+\/[^/]+)\/resolve\/([^/]+)\/(.+)$/i;
const RAW_GITHUB = /^https:\/\/raw\.githubusercontent\.com\/([^/]+\/[^/]+)\/([^/]+)\/(.+)$/i;
const GITHUB_RELEASE = /^https:\/\/github\.com\/([^/]+\/[^/]+)\/releases\/download\/([^/]+)\/(.+)$/i;

/** An address as words: without its scheme and its last slash. */
export const addressLabel = (url: string): string => url.replace(/^https?:\/\//i, "").replace(/\/+$/, "");

/** Where a file's address points: its repository and commit, or its host and path. */
export function fileSource(url: string): FileSource {
  const hf = HUGGING_FACE.exec(url);
  if (hf) return repo(`https://huggingface.co/${hf[1] ?? ""}`, hf[2] ?? "", hf[3] ?? "");
  const gh = RAW_GITHUB.exec(url);
  if (gh) return repo(`https://github.com/${gh[1] ?? ""}`, gh[2] ?? "", gh[3] ?? "");
  const rel = GITHUB_RELEASE.exec(url);
  if (rel) return repo(`https://github.com/${rel[1] ?? ""}`, rel[2] ?? "", rel[3] ?? "");
  try {
    const u = new URL(url);
    return { page: "", label: u.host, commit: "", path: u.pathname.replace(/^\//, "") };
  } catch {
    return { page: "", label: url, commit: "", path: "" };
  }
}

/** A repository's page with the commit a file is pinned to. */
const repo = (page: string, commit: string, path: string): FileSource => ({
  page,
  label: addressLabel(page),
  commit,
  path,
});

/** The same page however its address is written. */
const samePage = (a: string, b: string): boolean => addressLabel(a).toLowerCase() === addressLabel(b).toLowerCase();

/** The pages a model comes from: its own page first, then each other repository its files are pinned to, once. */
export function sourcePages(homepage: string, urls: readonly string[]): string[] {
  const pages: string[] = /^https:\/\//i.test(homepage) ? [homepage] : [];
  for (const url of urls) {
    const page = fileSource(url).page;
    if (page !== "" && !pages.some((p) => samePage(p, page))) pages.push(page);
  }
  return pages;
}

/** A commit as the table shows it: its first seven characters. */
export const shortCommit = (commit: string): string => commit.slice(0, 7);

/** A SHA-256's two ends, the first eight and the last four characters, for the start and end of its cell. */
export const shaEnds = (sha256: string): { start: string; end: string } => ({
  start: sha256.slice(0, 8),
  end: sha256.slice(-4),
});
