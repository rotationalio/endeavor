// Resolve the gallery on click so HTMX swaps never reset an open preview.
document.addEventListener("click", (event) => {
  const opener = event.target.closest("[data-media-preview]");
  if (!opener) return;
  event.preventDefault();

  const scope = opener.closest(".modal") || document;
  const links = [...scope.querySelectorAll("[data-media-preview]")];
  const lightbox = GLightbox({
    elements: links.map(link => ({ href: link.href, type: "image", alt: link.getAttribute("aria-label") })),
  });

  lightbox.on("open", () => {
    const dialog = document.getElementById("glightbox-body");
    dialog.setAttribute("role", "dialog");
    dialog.setAttribute("aria-modal", "true");
    dialog.setAttribute("aria-label", "Image preview");

    // Bootstrap listens on document for focus leaving the underlying modal.
    dialog.addEventListener("focusin", event => event.stopPropagation());
    dialog.addEventListener("keydown", (event) => {
      if (event.key !== "Tab") return;
      event.preventDefault();
      event.stopPropagation();
      const buttons = [...dialog.querySelectorAll(".gbtn")].filter(button =>
        button.offsetWidth && !button.classList.contains("disabled"));
      const next = buttons.indexOf(document.activeElement) + (event.shiftKey ? -1 : 1);
      buttons[(next + buttons.length) % buttons.length].focus();
    });
    dialog.querySelector(".gclose").focus();
  });
  lightbox.on("close", () => opener.focus({ preventScroll: true }));
  lightbox.openAt(links.indexOf(opener));
});
