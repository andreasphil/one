import { BaseElement } from "../lib/baseElement.js";
import { useListNavigation } from "../lib/listNavigation.js";

export class TagsView extends BaseElement {
  static tag = "x-tagsview";

  // Lifecycle ----------------------------------------------

  connected() {
    useListNavigation(".search-results > li", {
      activate: ":scope > header a",
      signal: this.signal,
    });
  }
}
