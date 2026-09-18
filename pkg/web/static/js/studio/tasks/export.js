export function initializeExport(content) {
  // Find the export controls within the HTMX-rendered content.
  const exportForm = content.querySelector("#experiment-export-form");
  const exportExperimentsButton = content.querySelector("#exportExperimentsButton");
  if (!exportForm || !exportExperimentsButton) return;

  // Send the form data as JSON instead of the browser's default form encoding.
  exportForm.addEventListener("htmx:configRequest", (event) => {
    event.detail.headers["Content-Type"] = "application/json";
  });

  // Treat the export response as binary data so it can be downloaded as a ZIP file.
  exportForm.addEventListener("htmx:beforeRequest", (event) => {
    event.detail.xhr.responseType = "blob";
  });

  // Turn the binary response into a browser download instead of swapping it into the page.
  exportForm.addEventListener("htmx:beforeSwap", (event) => {
    const response = event.detail.xhr;
    if (!(response?.response instanceof Blob)) return;

    // Create a temporary link whose object URL points to the returned ZIP data.
    const download = document.createElement("a");
    download.href = URL.createObjectURL(response.response);
    download.download = response.getResponseHeader("Content-Disposition")?.split("filename=")[1]?.replaceAll('"', "") || "horizon-export.zip";
    download.click();
    URL.revokeObjectURL(download.href);

    // Clear the selection and disable Export until the modal is opened again.
    exportForm.reset();
    updateSelection();

    // Close the modal after the browser has started the download.
    bootstrap.Modal.getInstance(document.getElementById("experimentExportModal"))?.hide();

    // Prevent HTMX from trying to render the ZIP response into the form.
    event.preventDefault();
  });

  // Track the experiment checkboxes and the optional "select all" checkbox.
  const checkboxes = [...exportForm.querySelectorAll(".experiment-export-checkbox")];
  const selectAllCheckbox = exportForm.querySelector("#selectAllExportExperiments");

  // Keep the button and "select all" checkbox state synchronized with the selections.
  const updateSelection = () => {
    const selectedCount = checkboxes.filter((checkbox) => checkbox.checked).length;
    exportExperimentsButton.disabled = selectedCount === 0;

    if (selectAllCheckbox) {
      selectAllCheckbox.checked = checkboxes.length > 0 && selectedCount === checkboxes.length;
      selectAllCheckbox.indeterminate = selectedCount > 0 && selectedCount < checkboxes.length;
    }
  };

  // Update the form state whenever an individual experiment is selected or cleared.
  checkboxes.forEach((checkbox) => {
    checkbox.addEventListener("change", updateSelection);
  });

  // Select or clear every experiment when "select all" changes.
  selectAllCheckbox?.addEventListener("change", () => {
    checkboxes.forEach((checkbox) => {
      checkbox.checked = selectAllCheckbox.checked;
    });
    updateSelection();
  });
}
