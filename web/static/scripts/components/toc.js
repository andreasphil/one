import { getActive } from "../lib/listNavigation.js";

export class Toc extends HTMLElement {
  static define(tag = "x-toc") {
    customElements.define(tag, this);
  }

  /** @type {HTMLAnchorElement | null} */
  #current = null;

  #frame = 0;

  #marker = document.createElement("span");

  get for() {
    return this.getAttribute("for");
  }

  get #selector() {
    return `#${CSS.escape(this.for ?? "")} > li`;
  }

  // Lifecycle ----------------------------------------------

  #disconnect = new AbortController();

  connectedCallback() {
    this.#disconnect = new AbortController();
    this.render();

    const { signal } = this.#disconnect;

    document.addEventListener("scroll", this, { capture: true, passive: true, signal });
    window.addEventListener("resize", this, { passive: true, signal });
    window.addEventListener("hashchange", this, { signal });

    this.#update();
  }

  disconnectedCallback() {
    this.#disconnect.abort();
    cancelAnimationFrame(this.#frame);
  }

  render() {
    this.#marker.className = "marker";
    this.prepend(this.#marker);
  }

  /** @param {Event} event */
  handleEvent(event) {
    switch (event.type) {
      case "scroll":
      case "hashchange":
        this.#scheduleUpdate();
        break;
      case "resize":
        if (this.#current) this.#placeMarker(this.#current);
        this.#scheduleUpdate();
        break;
    }
  }

  /** @param {{ current?: HTMLAnchorElement | null }} state */
  #sync(state) {
    if (state.current !== undefined) {
      if (state.current) this.#placeMarker(state.current);
      this.#current?.removeAttribute("aria-current");
      state.current?.setAttribute("aria-current", "location");
      this.#current = state.current;
      if (state.current) this.#reveal(state.current);
    }
  }

  // Internal -----------------------------------------------

  #scheduleUpdate() {
    if (this.#frame) return;

    this.#frame = requestAnimationFrame(() => {
      this.#frame = 0;
      this.#update();
    });
  }

  #update() {
    const active = this.for ? getActive(this.#selector) : null;
    const id = active?.id;
    const links = [...this.querySelectorAll("a")];
    const next = links.find((a) => decodeURIComponent(a.hash.slice(1)) === id) ?? null;
    if (next !== this.#current) this.#sync({ current: next });
  }

  /** @param {HTMLAnchorElement} link */
  #placeMarker(link) {
    const top = link.getBoundingClientRect().top - this.getBoundingClientRect().top;
    this.#marker.style.top = `${top}px`;
    this.#marker.style.height = `calc(${link.offsetHeight}px - 0.5rem)`;
  }

  /** @param {HTMLAnchorElement} link */
  #reveal(link) {
    const container = this.parentElement;
    if (!container) return;

    const outer = container.getBoundingClientRect();
    const inner = link.getBoundingClientRect();
    const padding = outer.height * 0.2;

    if (inner.top < outer.top + padding) {
      container.scrollBy({ top: inner.top - outer.top - padding });
    } else if (inner.bottom > outer.bottom - padding) {
      container.scrollBy({ top: inner.bottom - outer.bottom + padding });
    }
  }
}
