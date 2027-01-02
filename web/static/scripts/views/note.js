import { useCommands } from "../lib/commands.js";
import { icon } from "../lib/icons.js";
import { isEditable, matchShortcut } from "../lib/keyboard.js";
import { useLanesFallback } from "../lib/lanesFallback.js";
import { useListNavigation } from "../lib/listNavigation.js";

const maximizedKey = "maximize_note";

export class NoteView extends HTMLElement {
  static define(tag = "x-noteview") {
    customElements.define(tag, this);
  }

  get maximized() {
    return this.hasAttribute("maximized");
  }

  set maximized(value) {
    this.toggleAttribute("maximized", value);

    if (value) localStorage.setItem(maximizedKey, "true");
    else localStorage.removeItem(maximizedKey);
  }

  toggleMaximized(value = !this.maximized) {
    this.maximized = value;
  }

  // Lifecycle ----------------------------------------------

  #disconnect = new AbortController();

  connectedCallback() {
    this.#disconnect = new AbortController();

    const { signal } = this.#disconnect;

    this.maximized = localStorage.getItem(maximizedKey) === "true";

    useListNavigation("#note :is(h2, h3, h4, h5, h6)[id]", { signal });

    for (const list of this.querySelectorAll("[data-board] > ul")) {
      if (list instanceof HTMLElement) useLanesFallback(list, { signal });
    }

    document.addEventListener("keydown", this, { signal });

    const { register } = useCommands();

    const removeCommands = register({
      id: "note:fullscreen",
      name: "Toggle fullscreen",
      groupName: "Note",
      chord: "f",
      icon: icon("maximize-2"),
      action: () => this.toggleMaximized(),
    });

    signal.addEventListener("abort", removeCommands);
  }

  disconnectedCallback() {
    this.#disconnect.abort();
  }

  /** @param {Event} event */
  handleEvent(event) {
    switch (event.type) {
      case "keydown":
        this.#handleKeydown(/** @type {KeyboardEvent} */ (event));
        break;
    }
  }

  // Internal -----------------------------------------------

  /** @param {KeyboardEvent} event */
  #handleKeydown(event) {
    if (!matchShortcut({ key: "f" }, event) || isEditable(event.target)) return;
    this.toggleMaximized();
  }
}
