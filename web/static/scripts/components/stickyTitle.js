import { BaseElement } from "../lib/baseElement.js";
import { debounce } from "../lib/debounce.js";

export class StickyTitle extends BaseElement {
  static tag = "x-stickytitle";

  #pill = document.createElement("div");

  /** @type {Element | null} */
  #current = null;

  #scheduleUpdate = debounce(() => this.#update(), 50, 200);

  /** ID of the list whose items' titles are shown. */
  get for() {
    return this.getAttribute("for");
  }

  // Lifecycle ----------------------------------------------

  connected() {
    const { signal } = this;

    this.append(this.#pill);

    document.addEventListener("scroll", this, { capture: true, passive: true, signal });
    window.addEventListener("resize", this, { passive: true, signal });

    this.#update();
  }

  disconnected() {
    this.#scheduleUpdate.cancel();
  }

  /** @param {Event} event */
  handleEvent(event) {
    switch (event.type) {
      case "scroll":
      case "resize":
        this.#scheduleUpdate();
        break;
    }
  }

  render() {
    this.#pill.classList.add("pill", "glass");
    this.#pill.setAttribute("aria-hidden", "true");
  }

  /** @param {{ title?: string | null }} state `title: null` hides the pill. */
  #sync(state) {
    if (state.title !== undefined) {
      this.classList.toggle("active", state.title !== null);
      if (state.title !== null) this.#pill.textContent = state.title;
    }
  }

  // Internal -----------------------------------------------

  #update() {
    const id = this.for;
    if (!id) return;

    const list = document.getElementById(id);
    if (!list) return;

    const items = [...list.querySelectorAll(":scope > li")];
    if (!items.length) return;

    const { top } = this.getBoundingClientRect();
    const scrollMargin = parseFloat(getComputedStyle(items[0]).scrollMarginTop) || 0;
    const line = Math.max(top + this.#pill.offsetHeight, scrollMargin);
    const minHeight = window.innerHeight * 0.3;

    const next =
      items.find((i) => {
        const rect = i.getBoundingClientRect();
        if (rect.height <= minHeight || rect.top >= line || rect.bottom <= line) return false;

        const header = i.querySelector(":scope > header");
        return header && header.getBoundingClientRect().bottom < top;
      }) ?? null;

    if (next === this.#current) return;

    this.#current = next;
    this.#sync({
      title: next ? (next.querySelector(":scope > header a")?.textContent?.trim() ?? "") : null,
    });
  }
}
