import { BaseElement } from "../lib/baseElement.js";
import { getIcons } from "../state/icons.js";

/** @param {string | null} value */
function plainTextItem(value) {
  return new ClipboardItem({ "text/plain": new Blob([value ?? ""], { type: "text/plain" }) });
}

/**
 * @typedef {object} CopyButtonState
 * @property {string | null} [label]
 * @property {string} [copiedMessage]
 * @property {boolean} [iconOnly]
 * @property {string | null} [variant]
 * @property {string | null} [size]
 * @property {boolean} [didCopy]
 */

export class CopyButton extends BaseElement {
  static tag = "x-copybutton";

  #element = document.createElement("button");

  #labelText = document.createElement("span");

  #copiedText = document.createElement("span");

  get label() {
    return this.getAttribute("label");
  }

  /** Plain string value * */
  get value() {
    return this.getAttribute("value");
  }

  /**
   * Should be set to the ID of an HTML element. When set, the value is taken from that HTML
   * element. If it is a script tag with type `text/plain`, the content is copied as plain text. If
   * it is a regular HTML element, the content is copied as rich text.
   */
  get valueFrom() {
    return this.getAttribute("valuefrom");
  }

  get copiedMessage() {
    return this.getAttribute("copiedmessage") ?? "Copied!";
  }

  get iconOnly() {
    return this.hasAttribute("icononly");
  }

  get variant() {
    return this.getAttribute("variant");
  }

  get size() {
    return this.getAttribute("size");
  }

  // Lifecycle ----------------------------------------------

  connected() {
    this.append(this.#element);

    this.#element.addEventListener("click", this, { signal: this.signal });

    if (this.valueFrom && this.value !== null) {
      console.warn("value and valuefrom are both set, valuefrom takes precedence", this);
    }

    this.#sync({
      label: this.label,
      copiedMessage: this.copiedMessage,
      iconOnly: this.iconOnly,
      variant: this.variant,
      size: this.size,
      didCopy: false,
    });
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
    const { getElement: icon } = getIcons();

    this.#element.setAttribute("type", "button");

    const slot = document.createElement("span");
    slot.classList.add("slot");
    this.#element.append(slot);

    const label = document.createElement("span");
    label.classList.add("label");
    label.append(icon("Copy"), this.#labelText);
    slot.append(label);

    const copied = document.createElement("span");
    copied.classList.add("copied-message");
    copied.append(icon("Check"), this.#copiedText);
    slot.append(copied);
  }

  /** @param {CopyButtonState} state */
  #sync(state) {
    if (state.label !== undefined) {
      this.#labelText.textContent = state.label;
    }

    if (state.copiedMessage !== undefined) {
      this.#copiedText.textContent = state.copiedMessage;
    }

    if (state.iconOnly !== undefined) {
      this.#labelText.classList.toggle("visually-hidden", state.iconOnly);
      this.#copiedText.classList.toggle("visually-hidden", state.iconOnly);
    }

    if (state.variant !== undefined) {
      if (state.variant) this.#element.setAttribute("variant", state.variant);
      else this.#element.removeAttribute("variant");
    }

    if (state.size !== undefined) {
      if (state.size) this.#element.setAttribute("size", state.size);
      else this.#element.removeAttribute("size");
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
    else if (source instanceof HTMLScriptElement) {
      if (source.type !== "application/json") {
        throw new Error(`script ${this.valueFrom} is not of type application/json`);
      }

      const value = JSON.parse(source.textContent);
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
