import { hydrate } from "../lib/ssr.js";

/** @import { SavedLink } from "../lib/types.ts" */

function createSavedState(src = "clientState.Saved") {
  /** @type {SavedLink[]} */
  const saved = hydrate(src);

  return { saved };
}

/** @type {ReturnType<typeof createSavedState>} */
let state;

export function getSaved() {
  return (state ??= createSavedState());
}
