/** @param {string} name */
export function icon(name) {
  const template = document.getElementById(`icon-${name}`);
  if (!(template instanceof HTMLTemplateElement)) throw new Error(`unknown icon: ${name}`);

  return /** @type {Element} */ (template.content.firstElementChild?.cloneNode(true));
}
