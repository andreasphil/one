import { BaseElement } from "../lib/baseElement.js";

export class NotesView extends BaseElement {
  static tag = "x-notesview";

  #resizeObserver = new ResizeObserver(() => this.#layout());

  // Lifecycle ----------------------------------------------

  connected() {
    const list = this.querySelector("ul");
    if (!list || CSS.supports("display", "grid-lanes")) return;

    this.setAttribute("data-lanes-fallback", "");
    this.#layout();

    for (const item of list.children) this.#resizeObserver.observe(item);
    this.signal.addEventListener("abort", () => this.#resizeObserver.disconnect());
  }

  // Internal -----------------------------------------------

  #layout() {
    const list = this.querySelector("ul");
    if (!list) return;

    const items = Array.from(list.children).filter((item) => item instanceof HTMLElement);
    for (const item of items) item.style.removeProperty("grid-area");

    const style = getComputedStyle(list);
    const columns = style.gridTemplateColumns.split(" ").length;
    const gap = parseFloat(style.columnGap) || 0;
    const tolerance = parseFloat(style.fontSize);
    const lanes = Array.from({ length: columns }, () => 0);

    const heights = items.map((item) => item.getBoundingClientRect().height);

    items.forEach((item, i) => {
      const lane = pickLane(lanes, tolerance);
      item.style.gridArea = `1 / ${lane + 1}`;
      item.style.marginTop = `${lanes[lane]}px`;
      lanes[lane] += heights[i] + gap;
    });
  }
}

/**
 * @param {number[]} lanes
 * @param {number} tolerance
 */
function pickLane(lanes, tolerance) {
  const shortest = Math.min(...lanes);
  return lanes.findIndex((height) => height <= shortest + tolerance);
}
