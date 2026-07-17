// Utility functions for clipboard operations.

// Copy text to clipboard.
export function copyToClipboard(el) {
  if (!el) return;
  const text = el.textContent;
  navigator.clipboard.writeText(text);
}

// Toggle icons to provide feedback to users after an action.
export function toggleIcon(iconEl, defaultIcon, feedbackIcon, timeout = 1000) {
  if (!iconEl) return;
  iconEl.classList.remove(defaultIcon);
  iconEl.classList.add(feedbackIcon);

  // Reset icon after timeout.
  setTimeout(() => {
    iconEl.classList.remove(feedbackIcon);
    iconEl.classList.add(defaultIcon);
  }, timeout);
}