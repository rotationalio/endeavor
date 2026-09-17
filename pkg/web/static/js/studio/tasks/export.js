import { setCSRFHeader } from "../../security/csrf.js";

export function initializeExport() {
  document.body.addEventListener("click", async (event) => {
    const button = event.target.closest("#exportExperimentsButton");
    if (!button) return;

    const form = document.getElementById("experiment-export-form");
    const experimentIDs = new FormData(form).getAll("experiment_ids[]");

    button.disabled = true;

    const headers = { "Content-Type": "application/json" };
    setCSRFHeader(headers);
    const response = await fetch("/v2/experiments/horizon/export", {
      method: "POST",
      credentials: "include",
      headers,
      body: JSON.stringify({ experiment_ids: experimentIDs }),
    });

    if (!response.ok) {
      throw new Error(`Export failed with status ${response.status}`);
    }

    const download = document.createElement("a");
    download.href = URL.createObjectURL(await response.blob());
    download.download = response.headers.get("Content-Disposition")?.split("filename=")[1]?.replaceAll('"', "") || "horizon-export.zip";
    download.click();
    URL.revokeObjectURL(download.href);
  });

  document.body.addEventListener("click", () => {
    const exportExperimentsButton = document.getElementById("exportExperimentsButton");
    if (!exportExperimentsButton) return;

    exportExperimentsButton.disabled = !document.querySelector(
      ".experiment-export-checkbox:checked",
    );
  });
}
