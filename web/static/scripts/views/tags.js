import { useListNavigation } from "../lib/listNavigation.js";

export class TagsView extends HTMLElement {
  static define(tag = "x-tagsview") {
    customElements.define(tag, this);
  }

  // Lifecycle ----------------------------------------------

  #disconnect = new AbortController();

  connectedCallback() {
    this.#disconnect = new AbortController();

    useListNavigation(".search-results > li", {
      activate: ":scope > header a",
      signal: this.#disconnect.signal,
    });
  }

  disconnectedCallback() {
    this.#disconnect.abort();
  }
}
