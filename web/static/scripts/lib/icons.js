const svgNamespace = "http://www.w3.org/2000/svg";

/**
 * @param {string} name
 * @returns {SVGSVGElement}
 */
export function icon(name) {
  const symbol = document.getElementById(`icon-${name}`);
  if (!(symbol instanceof SVGSymbolElement)) throw new Error(`unknown icon: ${name}`);

  const use = document.createElementNS(svgNamespace, "use");
  use.setAttribute("href", `#icon-${name}`);

  const svg = document.createElementNS(svgNamespace, "svg");
  svg.setAttribute("viewBox", symbol.getAttribute("viewBox") ?? "");
  svg.setAttribute("aria-hidden", "true");
  svg.append(use);

  return svg;
}
