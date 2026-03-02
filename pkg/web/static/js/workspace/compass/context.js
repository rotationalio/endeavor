document.addEventListener("DOMContentLoaded", () => {
  document.querySelectorAll(".captured-context-show-toggle").forEach((btn) => {
    btn.addEventListener("click", () => {
      const card = btn.closest(".captured-context-card");
      const full = card && card.querySelector(".captured-conversation-full");
      const preview = card && card.querySelector(".captured-conversation-preview");
      if (!full || !preview) return;
      const expanded = btn.getAttribute("aria-expanded") === "true";
      if (expanded) {
        full.classList.add("d-none");
        preview.classList.remove("d-none");
        btn.setAttribute("aria-expanded", "false");
        btn.textContent = "Show more";
      } else {
        full.classList.remove("d-none");
        preview.classList.add("d-none");
        btn.setAttribute("aria-expanded", "true");
        btn.textContent = "Show less";
      }
    });
  });
});