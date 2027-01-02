/**
 * Arranges the items of a grid in lanes if the browser doesn't support `display: grid-lanes`.
 *
 * @param {HTMLElement} list
 * @param {{ signal?: AbortSignal }} [options]
 */
export function useLanesFallback(list, { signal } = {}) {
  if (CSS.supports("display", "grid-lanes")) return;

  list.setAttribute("data-lanes-fallback", "");
  layout(list);

  const resizeObserver = new ResizeObserver(() => layout(list));
  for (const item of list.children) resizeObserver.observe(item);
  signal?.addEventListener("abort", () => resizeObserver.disconnect());
}

/** @param {HTMLElement} list */
function layout(list) {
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

/**
 * @param {number[]} lanes
 * @param {number} tolerance
 */
function pickLane(lanes, tolerance) {
  const shortest = Math.min(...lanes);
  return lanes.findIndex((height) => height <= shortest + tolerance);
}
