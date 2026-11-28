import { BaseElement } from "../lib/baseElement.js";
import { useCommands } from "../lib/commands.js";
import { isEditable, matchShortcut } from "../lib/keyboard.js";
import { useListNavigation } from "../lib/listNavigation.js";
import { getIcons } from "../state/icons.js";

const maximizedKey = "maximize_note";

export class NoteView extends BaseElement {
  static tag = "x-noteview";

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

  connected() {
    const { signal } = this;

    this.maximized = localStorage.getItem(maximizedKey) === "true";

    useListNavigation("#note :is(h2, h3, h4, h5, h6)[id]", { signal });

    document.addEventListener("keydown", this, { signal });

    const { getElement: icon } = getIcons();
    const { register } = useCommands();

    const removeCommands = register({
      id: "note:fullscreen",
      name: "Toggle fullscreen",
      groupName: "Note",
      chord: "f",
      icon: icon("Maximize2"),
      action: () => this.toggleMaximized(),
    });

    signal.addEventListener("abort", removeCommands);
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
