import { getSearchMatches } from "../state/searchMatches.js";

/** @import { SearchMatch } from "../lib/types.ts" */
/** @typedef {{ node: Text, start: number }} IndexedNode */

export function init() {
  if (!("highlights" in CSS)) return;

  const { matches } = getSearchMatches();

  /** @type {Range[]} */
  const ranges = [];

  for (const [slug, terms] of Object.entries(matches)) {
    const result = document.getElementById(`result-${slug}`);
    if (result) ranges.push(...resultRanges(result, terms));
  }

  const highlight = new Highlight(...ranges);
  highlight.priority = 1;
  CSS.highlights.set("search-match", highlight);
}

/**
 * @param {HTMLElement} result
 * @param {SearchMatch[]} terms
 */
function resultRanges(result, terms) {
  const roots = result.querySelectorAll(":scope > header a, :scope > .prose");
  const texts = terms.filter((t) => t.kind === "text" && t.value);
  const tags = terms.filter((t) => t.kind === "tag");

  return [...roots].flatMap((root) => [...textRanges(root, texts), ...tagRanges(root, tags)]);
}

/**
 * @param {Element} root
 * @param {SearchMatch[]} terms
 */
function textRanges(root, terms) {
  const { text, nodes } = indexText(root);

  /** @type {Range[]} */
  const ranges = [];

  for (const term of terms) {
    const content = term.caseSensitive ? text : text.toLowerCase();
    const value = term.caseSensitive ? term.value : term.value.toLowerCase();

    for (let i = content.indexOf(value); i !== -1; i = content.indexOf(value, i + value.length)) {
      ranges.push(createRange(nodes, i, i + value.length));
    }
  }

  return ranges;
}

/**
 * @param {Element} root
 * @param {SearchMatch[]} terms
 */
function tagRanges(root, terms) {
  const values = new Set(terms.map((t) => t.value));

  return [...root.querySelectorAll("a.tag")]
    .filter((tag) => values.has(tag.textContent ?? ""))
    .map((tag) => {
      const range = new Range();
      range.selectNodeContents(tag);
      return range;
    });
}

/** @param {Element} root */
function indexText(root) {
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);

  /** @type {IndexedNode[]} */
  const nodes = [];
  let text = "";

  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    if (!(node instanceof Text)) continue;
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

  const range = new Range();
  range.setStart(first.node, start - first.start);
  range.setEnd(last.node, end - last.start);
  return range;
}
