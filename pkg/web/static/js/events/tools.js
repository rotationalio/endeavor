const integrationRefreshReloadDelayMs = 2000;

export function initializeToolModalEvents() {
  document.body.addEventListener("integration-deleted", (e) => {
    const elt = e.detail?.elt;
    // Close the delete modal after a list-page deletion. Detail-page
    // deletions use the server redirect instead.
    if (elt?.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal?.hide();
    }
  });

  document.body.addEventListener("integration-updated", (e) => {
    const elt = e.detail?.elt;
    // Only user-submitted integration changes close the edit modal. Background
    // refreshes use integration-synced and leave any open modal untouched.
    const editModal = bootstrap.Modal.getInstance(document.getElementById("editModal"));
    editModal?.hide();
    elt?.reset?.();
  });

  document.body.addEventListener("htmx:afterRequest", (e) => {
    const requestPath = e.detail?.requestConfig?.path;
    if (!e.detail?.successful || !requestPath?.endsWith("/refresh")) {
      return;
    }

    // Refresh runs asynchronously. Reload only the detail fragment after the
    // task has had a chance to persist the new catalog.
    setTimeout(() => {
      const loader = document.getElementById("integration-detail-loader");
      const detailURL = loader?.getAttribute("hx-get");
      if (loader && detailURL) {
        htmx.ajax("GET", detailURL, {
          target: loader,
          swap: "innerHTML",
        });
      }
    }, integrationRefreshReloadDelayMs);
  });
};
