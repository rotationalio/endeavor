// Default select2 options.
const select2Options = {
  theme: "bootstrap-5",
  width: "100%",
  dropdownParent: $("body"), // Append dropdown to the body to avoid overflow issues.
  minimumResultsForSearch: Infinity, // Temporarily hide search box until the full width issue is resolved.
};

// Initialize select2 elements that have been swapped into the DOM via HTMX.
export function initializeSelect2(content, options) {
  content.querySelectorAll(".select2").forEach(function (select) {
    // Set the select element ID with getAttribute if it is missing.
    // This is a workaround for a Firefox bug where the select element ID is not set correctly.
    if (!select.id && select.getAttribute("id")) {
      select.id = select.getAttribute("id");
    }

    // Check if a select2 element has already been initialized. If it has, don't reinitialize it.
    const $select = $(select);
    if ($select.hasClass("select2-hidden-accessible")) {
      $select.select2("destroy");
    }

    // Dispatch a change event when a select2 option is selected or unselected.
    if (select.id) {
      const mergedOptions = { ...select2Options, ...options };
      if (select.dataset.placeholder) {
        mergedOptions.placeholder = select.dataset.placeholder;
      }
      $select.select2(mergedOptions);
      $select.on("select2:select select2:unselect", (e) => {
        e.currentTarget.dispatchEvent(new Event("change", { bubbles: true }));
      });
    }
  });
};