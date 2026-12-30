import { RecentSearches } from "../components/recentSearches.js";
import { init as initHighlightSearchMatches } from "../features/highlightSearchMatches.js";
import { useListNavigation } from "../lib/listNavigation.js";
import { getRecentSearches } from "../state/recentSearches.js";

export class SearchView extends HTMLElement {
  static define(tag = "x-searchview") {
    customElements.define(tag, this);
  }

  #store = getRecentSearches();

  // Lifecycle ----------------------------------------------

  #disconnect = new AbortController();

  connectedCallback() {
    this.#disconnect = new AbortController();

    const { signal } = this.#disconnect;

    useListNavigation(".search-results > li", { activate: ":scope > header a", signal });

    this.querySelector("form")?.addEventListener("submit", this, { signal });
    this.querySelector("x-recentsearches")?.addEventListener("remove", this, { signal });

    this.#sync({ searches: this.#store.searches() });

    initHighlightSearchMatches();
  }

  disconnectedCallback() {
    this.#disconnect.abort();
  }

  /** @param {Event} event */
  handleEvent(event) {
    switch (event.type) {
      case "submit":
        this.#handleSubmit(/** @type {SubmitEvent} */ (event));
        break;
      case "remove":
        this.#handleRemove(/** @type {CustomEvent<string>} */ (event));
        break;
    }
  }

  /** @param {{ searches?: string[] }} state */
  #sync(state) {
    if (state.searches !== undefined) {
      const recent = this.querySelector("x-recentsearches");
      if (recent instanceof RecentSearches) recent.value = state.searches;
    }
  }

  // Internal -----------------------------------------------

  /** @param {SubmitEvent} event */
  #handleSubmit(event) {
    if (!(event.target instanceof HTMLFormElement)) return;

    const query = new FormData(event.target).get("query");
    if (typeof query === "string" && query) this.#store.addSearch(query);
  }

  /** @param {CustomEvent<string>} event */
  #handleRemove(event) {
    this.#store.removeSearch(event.detail);
    this.#sync({ searches: this.#store.searches() });
  }
}
