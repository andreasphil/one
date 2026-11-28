import { hydrate } from "../lib/ssr.js";

/** @import { SearchMatch } from "../lib/types.ts" */

const src = "clientState.SearchMatches";

function createSearchMatchesState() {
  /** @type {Record<string, SearchMatch[]>} */
  const matches = document.getElementById(src) ? hydrate(src) : {};

  return { matches };
}

/** @type {ReturnType<typeof createSearchMatchesState>} */
let state;

export function getSearchMatches() {
  return (state ??= createSearchMatchesState());
}
