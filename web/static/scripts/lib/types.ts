/** Client-side types for note metadata. Should mirror noteMeta in mapper.go. */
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
