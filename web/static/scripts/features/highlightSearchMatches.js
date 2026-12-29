import { hydrate } from "../lib/ssr.js";

/** @import {SearchMatch} from "../lib/types.ts" */
/** @typedef {{ node: Text; start: number }} IndexedNode */

const matchesId = "clientState.SearchMatches";

const blockSelector = "p, li, h1, h2, h3, h4, h5, h6, pre, blockquote, td, th, dt, dd, div";

export function init({ maxPerResult = 10, maxTotal = 200 } = {}) {
  if (!("highlights" in CSS)) return;

  /** @type {Record<string, SearchMatch[]>} */
  const matches = document.getElementById(matchesId) ? hydrate(matchesId) : {};

  const highlight = new Highlight();
  highlight.priority = 1;

  for (const result of document.querySelectorAll("[id^='result-']")) {
    if (!(result instanceof HTMLElement)) continue;

    const terms = matches[result.id.substring("result-".length)];
    if (!terms) continue;

    const remaining = Math.min(maxPerResult, maxTotal - highlight.size);
    if (remaining <= 0) break;

    for (const range of resultRanges(result, terms).take(remaining)) highlight.add(range);
  }

  CSS.highlights.set("search-match", highlight);
}

/**
 * @param {HTMLElement} result
 * @param {SearchMatch[]} terms
 */
function* resultRanges(result, terms) {
  const roots = result.querySelectorAll(":scope > header a, :scope > .prose");
  const texts = terms.filter((t) => t.kind === "text" && t.value);
  const tags = terms.filter((t) => t.kind === "tag");

  for (const root of roots) {
    yield* textRanges(root, texts);
    yield* tagRanges(root, tags);
  }
}

/**
 * @param {Element} root
 * @param {SearchMatch[]} terms
 */
function* textRanges(root, terms) {
  const { text, nodes } = indexText(root);
  const folded = foldCase(text);

  for (const term of terms) {
    const content = term.caseSensitive ? text : folded;
    const value = term.caseSensitive ? term.value : foldCase(term.value);

    for (let i = content.indexOf(value); i !== -1; i = content.indexOf(value, i + value.length)) {
      yield createRange(nodes, i, i + value.length);
    }
  }
}

/**
 * @param {Element} root
 * @param {SearchMatch[]} terms
 */
function* tagRanges(root, terms) {
  const values = new Set(terms.map((t) => t.value));

  for (const tag of root.querySelectorAll("a.tag")) {
    if (!values.has(tag.textContent ?? "")) continue;

    yield new StaticRange({
      startContainer: tag,
      startOffset: 0,
      endContainer: tag,
      endOffset: tag.childNodes.length,
    });
  }
}

/** @param {string} text */
function foldCase(text) {
  let folded = "";

  for (const char of text) {
    const lower = char.toLowerCase();
    folded += lower.length === char.length ? lower : char;
  }

  return folded;
}

/** @param {Element} root */
function indexText(root) {
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);

  /** @type {IndexedNode[]} */
  const nodes = [];
  let text = "";

  /** @type {Element | null | undefined} */
  let block;

  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    if (!(node instanceof Text)) continue;

    const nodeBlock = node.parentElement?.closest(blockSelector);
    if (nodes.length && nodeBlock !== block) text += "\n";
    block = nodeBlock;

    nodes.push({ node, start: text.length });
    text += node.data;
  }

  return { text, nodes };
}

/**
 * @param {IndexedNode[]} nodes
 * @param {number} start
 * @param {number} end
 */
function createRange(nodes, start, end) {
  const first = nodes.findLast((n) => n.start <= start) ?? nodes[0];
  const last = nodes.findLast((n) => n.start < end) ?? first;

  return new StaticRange({
    startContainer: first.node,
    startOffset: clampOffset(first, start),
    endContainer: last.node,
    endOffset: clampOffset(last, end),
  });
}

/**
 * @param {IndexedNode} indexed
 * @param {number} position
 */
function clampOffset(indexed, position) {
  return Math.min(Math.max(position - indexed.start, 0), indexed.node.length);
}
