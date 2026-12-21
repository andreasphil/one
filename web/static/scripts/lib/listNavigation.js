import { isEditable, matchShortcut } from "./keyboard.js";

/** @param {Element} item */
function isInView(item) {
  const { top, bottom } = item.getBoundingClientRect();
  return bottom > 0 && top < window.innerHeight;
}

/**
 * The selected item, unless the user has scrolled it out of view.
 *
 * @param {string} selector
 */
function getCurrent(selector) {
  const selected = document.querySelector(`${selector}:target`);
  return selected && isInView(selected) ? selected : null;
}

/**
 * @param {string} selector
 * @param {1 | -1} offset
 */
function getRelative(selector, offset) {
  const items = [...document.querySelectorAll(selector)];
  const current = getCurrent(selector);
  if (current) return items[items.indexOf(current) + offset];

  const line = getLine(items);
  return offset > 0
    ? items.find((i) => getTop(i) >= line)
    : items.findLast((i) => getTop(i) < line);
}

/**
 * Items land at the scroll margin when navigated to, so that's the line between "above" and
 * "visible". The pixel of slack absorbs rounding.
 *
 * @param {Element[]} items
 */
function getLine(items) {
  return (parseFloat(getComputedStyle(items[0] ?? document.body).scrollMarginTop) || 0) - 1;
}

/** @param {Element} item */
function getTop(item) {
  return (item.querySelector(":scope > header") ?? item).getBoundingClientRect().top;
}

/** @param {string} selector */
export function getActive(selector) {
  const current = getCurrent(selector);
  if (current) return current;

  const items = [...document.querySelectorAll(selector)];
  const line = getLine(items);
  return items.findLast((i) => getTop(i) <= line + 1) ?? items[0] ?? null;
}

/** @param {Element | undefined} item */
function select(item) {
  if (!item) return;
  location.replace(`#${item.id}`);
}

/**
 * @param {string} selector
 * @param {{ activate?: string, signal?: AbortSignal }} [options]
 */
export function useListNavigation(selector, { activate, signal } = {}) {
  document.addEventListener(
    "keydown",
    (e) => {
      if (isEditable(e.target)) return;

      const items = [...document.querySelectorAll(selector)];
      if (!items.length) return;

      if (matchShortcut({ key: "j" }, e)) {
        e.preventDefault();
        select(getRelative(selector, 1));
      } else if (matchShortcut({ key: "k" }, e)) {
        e.preventDefault();
        select(getRelative(selector, -1));
      } else if (matchShortcut({ key: "J", shiftKey: true }, e)) {
        e.preventDefault();
        select(items.at(-1));
      } else if (matchShortcut({ key: "K", shiftKey: true }, e)) {
        e.preventDefault();
        select(items[0]);
      } else if (matchShortcut({ key: "Enter" }, e) && activate) {
        if (e.target instanceof HTMLElement && e.target.matches("a, button")) return;

        const link = getCurrent(selector)?.querySelector(activate);
        if (!(link instanceof HTMLAnchorElement)) return;

        e.preventDefault();
        link.click();
      }
    },
    { signal },
  );
}
