// Default select2 options.
const select2Options = {
  theme: "bootstrap-5",
  width: "100%",
  dropdownParent: $("body"), // Append dropdown to the body to avoid overflow issues.
  minimumResultsForSearch: Infinity, // Temporarily hide search box until the full width issue is resolved.
};

// Initialize select2 elements that have been swapped into the DOM via HTMX.
export function initializeSelect2(content) {
  content.querySelectorAll(".select2").forEach(function (select) {
    // Check if a select2 element has already been initialized. If it has, don't reinitialize it.
    const alreadyInitialized = $(select).hasClass("select2-hidden-accessible");

    if (!alreadyInitialized) {
      $(select).select2(select2Options);
      
      // Dispatch a change event when a select2 option is selected or unselected.
      $(select).on("select2:select select2:unselect", (e) => {
        e.currentTarget.dispatchEvent(new Event("change", { bubbles: true }));
      });
    }
  });
};