import { BaseElement } from "../lib/baseElement.js";
import { getIcons } from "../state/icons.js";

/** @param {string} query */
function toSearchLink(query, base = location.href) {
  const url = new URL(base);
  url.searchParams.set("query", query);
  return url.toString();
}

export class RecentSearches extends BaseElement {
  static tag = "x-recentsearches";

  #list = document.createElement("ul");

  #fallback = document.createElement("div");

  /** @type {string[]} */
  #value = [];

  get value() {
    return this.#value;
  }

  /** @param {string[]} value */
  set value(value) {
    this.#value = value;
    this.#sync({ value });
  }

  // Lifecycle ----------------------------------------------

  connected() {
    this.#list.addEventListener("click", this, { signal: this.signal });

    this.#sync({ value: this.#value });
  }

  /** @param {Event} event */
  handleEvent(event) {
    switch (event.type) {
      case "click":
        this.#handleClick(event);
        break;
    }
  }

  render() {
    const { getElement: icon } = getIcons();

    this.#fallback.setAttribute("fallback-for", "empty");

    const fallbackIcon = document.createElement("p");
    fallbackIcon.append(icon("Search"));

    const fallbackText = document.createElement("p");
    fallbackText.textContent = "No recent searches.";

    this.#fallback.append(fallbackIcon, fallbackText);
  }

  /** @param {{ value?: string[] }} state */
  #sync(state) {
    if (state.value !== undefined) {
      const { getElement: icon } = getIcons();

      const items = state.value.map((i) => {
        const item = document.createElement("li");

        const link = document.createElement("a");
        link.setAttribute("href", toSearchLink(i));
        link.textContent = i;

        const button = document.createElement("button");
        button.setAttribute("type", "button");
        button.setAttribute("variant", "muted");
        button.setAttribute("size", "small");
        button.dataset.query = i;
        button.append(icon("X"));

        const label = document.createElement("span");
        label.classList.add("visually-hidden");
        label.textContent = `Remove "${i}"`;
        button.append(label);

        item.append(link, button);
        return item;
      });

      this.#list.replaceChildren(...items);
      this.replaceChildren(items.length ? this.#list : this.#fallback);
    }
  }

  // Internal -----------------------------------------------

  /** @param {Event} event */
  #handleClick(event) {
    if (!(event.target instanceof Element)) return;

    const button = event.target.closest("button[data-query]");
    if (!(button instanceof HTMLButtonElement)) return;

    this.dispatchEvent(new CustomEvent("remove", { detail: button.dataset.query }));
  }
}
