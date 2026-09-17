export function initializeExport(content) {
  const exportForm = content.querySelector("#experiment-export-form");
  const exportExperimentsButton = content.querySelector("#exportExperimentsButton");
  if (!exportForm || !exportExperimentsButton) return;

  exportForm.addEventListener("htmx:configRequest", (event) => {
    event.detail.headers["Content-Type"] = "application/json";
  });

  exportForm.addEventListener("htmx:beforeRequest", (event) => {
    event.detail.xhr.responseType = "blob";
  });

  exportForm.addEventListener("htmx:beforeSwap", (event) => {
    const response = event.detail.xhr;
    if (!(response?.response instanceof Blob)) return;

    const download = document.createElement("a");
    download.href = URL.createObjectURL(response.response);
    download.download = response.getResponseHeader("Content-Disposition")?.split("filename=")[1]?.replaceAll('"', "") || "horizon-export.zip";
    download.click();
    URL.revokeObjectURL(download.href);
    event.preventDefault();
  });

  const checkboxes = [...content.querySelectorAll(".experiment-export-checkbox")];
  const selectAllCheckbox = content.querySelector("#selectAllExportExperiments");

  const updateSelection = () => {
    const selectedCount = checkboxes.filter((checkbox) => checkbox.checked).length;
    exportExperimentsButton.disabled = selectedCount === 0;

    if (selectAllCheckbox) {
      selectAllCheckbox.checked = checkboxes.length > 0 && selectedCount === checkboxes.length;
      selectAllCheckbox.indeterminate = selectedCount > 0 && selectedCount < checkboxes.length;
    }
  };

  checkboxes.forEach((checkbox) => {
    checkbox.addEventListener("change", updateSelection);
  });

  selectAllCheckbox?.addEventListener("change", () => {
    checkboxes.forEach((checkbox) => {
      checkbox.checked = selectAllCheckbox.checked;
    });
    updateSelection();
  });
}
