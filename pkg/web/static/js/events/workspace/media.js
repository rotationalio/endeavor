import { clearFormErrors } from "../../main.js";

export function initializeMediaModalEvents() {
  document.body.addEventListener("media-created", (e) => {
    const elt = e.detail?.elt;
    if (elt?.id !== "uploadMediaForm" && elt?.id !== "editUploadMediaForm") return;

    const modal = elt?.id === "uploadMediaForm" ? "uploadMediaModal" : "editMediaModal";
    bootstrap.Modal.getInstance(document.getElementById(modal))?.hide();
    elt.reset();
    clearFormErrors(elt);

    const filename = document.getElementById("dropzone-filename");
    const editFilename = document.getElementById("edit-dropzone-filename");
    if (filename) {
      filename.textContent = "Select a file from your device";
    }
    if (editFilename) {
      editFilename.textContent = "Select a file from your device";
    }
  });

  document.body.addEventListener("media-updated", (e) => {
    const elt = e.detail?.elt;
    if (elt?.id !== "editMediaForm") return;

    bootstrap.Modal.getInstance(document.getElementById("editModal"))?.hide();
    elt.reset();
    clearFormErrors(elt);
  });

  document.body.addEventListener("media-deleted", (e) => {
    const elt = e.detail?.elt;
    if (elt?.id !== "deleteButton") return;

    bootstrap.Modal.getInstance(document.getElementById("deleteModal"))?.hide();
  });
}
