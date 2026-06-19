// Toggle truncated text appearance in the UI.

const SELECTORS = {
  root: "[data-truncate-text]",
  preview: ".truncate-text-preview",
  full: ".truncate-text-full",
  toggle: ".truncate-text-toggle",
};

const HIDDEN_CLASS = "d-none";
const MORE_LABEL = "Show more";
const LESS_LABEL = "Show less";

export function toggleTruncatedText(toggle) {
  const container = toggle.closest(SELECTORS.root);
  if (!container) return;

  const preview = container.querySelector(SELECTORS.preview);
  const full = container.querySelector(SELECTORS.full);
  if (!preview || !full) return;

  const expanded = toggle.getAttribute("aria-expanded") === "true";
  const nextExpanded = !expanded;

  full.classList.toggle(HIDDEN_CLASS, !nextExpanded);
  preview.classList.toggle(HIDDEN_CLASS, nextExpanded);

  toggle.setAttribute("aria-expanded", String(nextExpanded));
  toggle.textContent = nextExpanded
    ? (toggle.dataset.lessLabel ?? LESS_LABEL)
    : (toggle.dataset.moreLabel ?? MORE_LABEL);
}

export function bindTruncateToggles(root) {
  root.querySelectorAll(`${SELECTORS.root} ${SELECTORS.toggle}`).forEach((toggle) => {
    // Replace handler each settle — safe when DataTables rebuilds the table.
    toggle.onclick = (event) => {
      event.preventDefault();
      toggleTruncatedText(toggle);
    };
  });
}