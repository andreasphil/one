import { hydrate } from "../lib/ssr.js";

/** @import { NoteMeta } from "../lib/types.ts" */

function createNotesState(src = "clientState.NotesMeta") {
  /** @type {NoteMeta[]} */
  const notes = hydrate(src);

  return { notes };
}

/** @type {ReturnType<typeof createNotesState>} */
let state;

export function getNotes() {
  return (state ??= createNotesState());
}
