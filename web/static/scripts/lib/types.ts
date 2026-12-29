/** Client-side types for note metadata. Should mirror noteMeta in render.go. */
export type NoteMeta = {
  Title: string;
  Slug: string;
  Date?: string;
  IsDailyNote: boolean;
  IsChildNote: boolean;
};

/** Should mirror Match in lib/search/filter.go. */
export type SearchMatch = {
  kind: "text" | "tag";
  value: string;
  caseSensitive: boolean;
};

/** Should mirror savedLink in saved.go. */
export type SavedLink = {
  Kind: "note" | "tag" | "search";
  Title: string;
  URL: string;
};
