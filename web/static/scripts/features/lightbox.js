import { matchShortcut } from "../lib/keyboard.js";

export function init() {
  const images = [...document.querySelectorAll("[data-board] > ul > li img:not(a *)")];
  if (!images.length) return;

  let current = 0;

  const dialog = document.createElement("dialog");
  dialog.classList.add("lightbox");
  dialog.ariaLabel = "Image";
  document.body.append(dialog);

  /** @param {number} index */
  function show(index) {
    const image = images[index];
    if (!image) return;

    const preview = image.cloneNode();
    if (preview instanceof HTMLElement) preview.removeAttribute("tabindex");

    current = index;
    dialog.replaceChildren(preview);
    if (!dialog.open) dialog.showModal();
  }

  images.forEach((image, i) => {
    if (!(image instanceof HTMLElement)) return;

    image.tabIndex = 0;
    image.addEventListener("click", () => show(i));
    image.addEventListener("keydown", (event) => {
      if (matchShortcut({ key: "Enter" }, event)) show(i);
    });
  });

  dialog.addEventListener("click", () => dialog.close());

  dialog.addEventListener("keydown", (event) => {
    event.stopPropagation();
    if (matchShortcut({ key: "ArrowRight" }, event)) show(current + 1);
    else if (matchShortcut({ key: "ArrowLeft" }, event)) show(current - 1);
  });
}
