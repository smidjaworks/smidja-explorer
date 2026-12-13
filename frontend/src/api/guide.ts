// The UI's calls to Go: the user guide built into the app (boards 138 to 142, ADR 0064).
// Only the files of this folder talk to Go (ADR 0019).

import type {
  GuideArticle,
  GuideBlock,
  GuideChapter,
  GuideContents,
  GuideEntry,
  GuideHit,
  GuideItem,
  GuideRow,
  GuideRun,
  GuideSection,
  GuideSpan,
} from "../../bindings/reflib/internal/api/models";
import * as GuideService from "../../bindings/reflib/internal/app/feature/guidetab/guideservice";

/** An article and its parts, the contents, and what the guide's search found. */
export type {
  GuideArticle,
  GuideBlock,
  GuideChapter,
  GuideContents,
  GuideEntry,
  GuideHit,
  GuideItem,
  GuideRow,
  GuideRun,
  GuideSection,
  GuideSpan,
};

/** The guide's languages: the UI's language picks the guide's. */
export type GuideLang = "en" | "cs";

/** The guide's chapters and their articles, in a language. */
export const guideContents = (lang: GuideLang): Promise<GuideContents> => GuideService.Contents(lang);
/** An article by its ID ("guide.views"), with the words of query marked; rejected with not_found for an ID the guide does not have. */
export const guideArticle = (lang: GuideLang, id: string, query: string): Promise<GuideArticle> =>
  GuideService.Article(lang, id, query);
/** The articles that hold every word of query, the best first. */
export const searchGuide = (lang: GuideLang, query: string): Promise<GuideHit[]> =>
  GuideService.Search(lang, query).then((r) => r ?? []);
