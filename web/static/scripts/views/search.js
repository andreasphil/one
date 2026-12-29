import { RecentSearches } from "../components/recentSearches.js";
import { init as initHighlightSearchMatches } from "../features/highlightSearchMatches.js";
import { BaseElement } from "../lib/baseElement.js";
import { useListNavigation } from "../lib/listNavigation.js";
import { getRecentSearches } from "../state/recentSearches.js";

export class SearchView extends BaseElement {
  static tag = "x-searchview";

  #store = getRecentSearches();

  // Lifecycle ----------------------------------------------

  connected() {
    const { signal } = this;

    useListNavigation(".search-results > li", { activate: ":scope > header a", signal });

    this.querySelector("form")?.addEventListener("submit", this, { signal });
    this.querySelector(RecentSearches.tag)?.addEventListener("remove", this, { signal });

    this.#sync({ searches: this.#store.searches() });

    initHighlightSearchMatches();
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
      const recent = this.querySelector(RecentSearches.tag);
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
