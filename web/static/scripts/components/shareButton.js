import { BaseElement } from "../lib/baseElement.js";
import { icon } from "../lib/icons.js";
import { hydrate } from "../lib/ssr.js";

export class ShareButton extends BaseElement {
  static tag = "x-sharebutton";

  #element = document.createElement("button");

  get label() {
    return this.getAttribute("label") ?? "Share";
  }

  get shareTitle() {
    return this.getAttribute("sharetitle") ?? undefined;
  }

  get filename() {
    return this.getAttribute("filename");
  }

  get valueFrom() {
    return this.getAttribute("valuefrom");
  }

  // Lifecycle ----------------------------------------------

  connected() {
    if (!navigator.canShare?.({ text: "" })) {
      this.closest('[role="menuitem"]')?.remove();
      this.remove();
      return;
    }

    this.append(this.#element);
    this.#element.addEventListener("click", this, { signal: this.signal });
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
    this.#element.append(icon("share"), this.label);
  }

  // Internal -----------------------------------------------

  async #handleClick() {
    try {
      await navigator.share(this.#shareData());
    } catch (e) {
      if (e instanceof DOMException && e.name === "AbortError") return;
      alert("Could not share the note.");
      console.error("error sharing the note", e);
    }
  }

  /** @returns {ShareData} */
  #shareData() {
    const text = this.#text();
    if (!this.filename) return { title: this.shareTitle, text };

    const file = new File([text], this.filename, { type: "text/markdown" });
    if (navigator.canShare({ files: [file] })) return { files: [file] };

    return { title: this.shareTitle, text };
  }

  #text() {
    if (!this.valueFrom) throw new Error("valuefrom is required");

    /** @type {unknown} */
    const value = hydrate(this.valueFrom);
    if (typeof value !== "string") {
      throw new Error(`${this.valueFrom} does not contain a JSON string`);
    }

    return value;
  }
}
