import { icon } from "../lib/icons.js";
import { hydrate } from "../lib/ssr.js";

/** @param {string | null} value */
function plainTextItem(value) {
  return new ClipboardItem({ "text/plain": new Blob([value ?? ""], { type: "text/plain" }) });
}

/**
 * @typedef {object} CopyButtonState
 * @property {string | null} [label]
 * @property {boolean} [iconOnly]
 * @property {string | null} [size]
 * @property {boolean} [didCopy]
 */

export class CopyButton extends HTMLElement {
  static define(tag = "x-copybutton") {
    customElements.define(tag, this);
  }

  #element = document.createElement("button");

  #labelText = document.createElement("span");

  #copiedText = document.createElement("span");

  get label() {
    return this.getAttribute("label");
  }

  get value() {
    return this.getAttribute("value");
  }

  get valueFrom() {
    return this.getAttribute("valuefrom");
  }

  get iconOnly() {
    return this.hasAttribute("icononly");
  }

  get size() {
    return this.getAttribute("size");
  }

  // Lifecycle ----------------------------------------------

  #disconnect = new AbortController();

  connectedCallback() {
    this.#disconnect = new AbortController();
    this.render();

    this.append(this.#element);

    this.#element.addEventListener("click", this, { signal: this.#disconnect.signal });

    if (this.valueFrom && this.value !== null) {
      console.warn("value and valuefrom are both set, valuefrom takes precedence", this);
    }

    this.#sync({
      label: this.label,
      iconOnly: this.iconOnly,
      size: this.size,
      didCopy: false,
    });
  }

  disconnectedCallback() {
    this.#disconnect.abort();
  }

  /** @param {Event} event */
  handleEvent(event) {
    switch (event.type) {
      case "click":
        this.#handleClick();
        break;
    }
  }

  render() {
    this.#element.setAttribute("type", "button");

    const slot = document.createElement("span");
    slot.classList.add("slot");
    this.#element.append(slot);

    const label = document.createElement("span");
    label.classList.add("label");
    label.append(icon("copy"), this.#labelText);
    slot.append(label);

    this.#copiedText.textContent = "Copied!";

    const copied = document.createElement("span");
    copied.classList.add("copied-message");
    copied.append(icon("check"), this.#copiedText);
    slot.append(copied);
  }

  /** @param {CopyButtonState} state */
  #sync(state) {
    if (state.label !== undefined) {
      this.#labelText.textContent = state.label;
    }

    if (state.iconOnly !== undefined) {
      this.#labelText.classList.toggle("visually-hidden", state.iconOnly);
      this.#copiedText.classList.toggle("visually-hidden", state.iconOnly);
    }

    if (state.size !== undefined) {
      if (state.size) this.#element.setAttribute("data-size", state.size);
      else this.#element.removeAttribute("data-size");
    }

    if (state.didCopy !== undefined) {
      this.classList.toggle("copied", state.didCopy);
    }
  }

  // Internal -----------------------------------------------

  async #handleClick() {
    try {
      await navigator.clipboard.write([this.#clipboardItem()]);
      this.#showDidCopy();
    } catch (e) {
      alert("Could not copy the value to the clipboard.");
      console.error("error copying the value to the clipboard", e);
    }
  }

  #showDidCopy() {
    this.#sync({ didCopy: true });
    setTimeout(() => this.#sync({ didCopy: false }), 2000);
  }

  #clipboardItem() {
    if (!this.valueFrom) return plainTextItem(this.value);

    const source = document.getElementById(this.valueFrom);
    if (!source) throw new Error(`element with id ${this.valueFrom} does not exist`);

    if (source instanceof HTMLScriptElement) {
      /** @type {unknown} */
      const value = hydrate(this.valueFrom);
      if (typeof value !== "string") {
        throw new Error(`script ${this.valueFrom} does not contain a JSON string`);
      }

      return plainTextItem(value);
    }

    return new ClipboardItem({
      "text/html": new Blob([source.outerHTML], { type: "text/html" }),
      "text/plain": new Blob([source.innerText], { type: "text/plain" }),
    });
  }
}
