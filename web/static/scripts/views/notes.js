import { useLanesFallback } from "../lib/lanesFallback.js";

export class NotesView extends HTMLElement {
  static define(tag = "x-notesview") {
    customElements.define(tag, this);
  }

  // Lifecycle ----------------------------------------------

  #disconnect = new AbortController();

  connectedCallback() {
    this.#disconnect = new AbortController();

    const list = this.querySelector("ul");
    if (list) useLanesFallback(list, { signal: this.#disconnect.signal });
  }

  disconnectedCallback() {
    this.#disconnect.abort();
  }
}
