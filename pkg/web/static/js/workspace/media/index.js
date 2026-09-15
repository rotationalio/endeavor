import { initializeMediaTable } from "./datatables.js";

htmx.onLoad((content) => {
  initializeMediaTable(content);
  initializeMediaDropzone();
  // Media lists are loaded with HTMX, so bind selection behavior after each swap.
  initializeMediaSelection(content);
});

function initializeMediaSelection(content) {
  removeAttachedMediaFromList();
  if (document.body.dataset.mediaSelectionInitialized) return;
  document.body.dataset.mediaSelectionInitialized = "true";

  document.body.addEventListener("click", (event) => {
    const label = event.target.closest("label.btn-selectable");
    if (!label || !label.closest("#editMediaList, #editMediaAttachments")) return;

    // Keep attachment toggling in sync with the visual delete/restore state.
    event.preventDefault();
    const checkbox = label.parentElement.querySelector(".media-checkbox");
    if (!checkbox) return;

    checkbox.checked = !checkbox.checked;
    updateAttachmentState(checkbox);
  });
}

function removeAttachedMediaFromList() {
  // Keep files already attached to the test-case version out of the
  // selectable media list to avoid showing the same file twice.
  const attachedIDs = new Set(
    [...document.querySelectorAll("#editMediaAttachments [data-media-id]")].map(
      (media) => media.dataset.mediaId,
    ),
  );

  for (const item of document.querySelectorAll("#editMediaList [data-media-id]")) {
    if (attachedIDs.has(item.dataset.mediaId)) {
      item.remove();
    }
  }
}

function updateAttachmentState(checkbox) {
  // This state only applies to attachments already associated with the
  // test-case version. Files in the available-media list are unaffected.
  const item = checkbox.closest("[data-media-id]");
  if (!item?.classList.contains("media-attachment")) return;

  const deleted = !checkbox.checked;
  const badge = item.querySelector(".check-badge");

  // Preserve the attachment in the form while showing whether it will be
  // removed or restored when the test case is saved.
  item.classList.toggle("media-attachment-selected", !deleted);
  item.classList.toggle("media-attachment-deleted", deleted);
  if (badge) {
    badge.innerHTML = deleted
      ? '<i class="fas fa-fw fa-undo" aria-hidden="true"></i>'
      : '<i class="far fa-fw fa-trash-alt" aria-hidden="true"></i>';
  }
}

export function initializeMediaDropzone() {
  const fileInputs = document.querySelectorAll(".media-file");
  if (fileInputs.length === 0) {
    console.error("File input or file dropzone not found");
    return;
  }

  for (const fileInput of fileInputs) {
    const fileDropzone = fileInput.closest("form")?.querySelector(".media-dropzone");
    if (!fileDropzone) continue;

    // Keep the filename shown in the dropzone synchronized with the selected file.
    fileInput.addEventListener("change", (event) => {
      const file = event.target.files[0];
      if (!file) return;
      showSelectedFile(file);
    });

    ["dragenter", "dragover", "dragleave", "drop"].forEach((eventName) => {
      fileDropzone.addEventListener(eventName, (event) => {
        if (eventName === "dragenter" && fileInput && fileDropzone) {
          event.preventDefault();
          event.stopPropagation();
          fileDropzone.classList.add("file-dropzone-active");
        }

        if (eventName === "dragover" && fileInput && fileDropzone) {
          event.preventDefault();
          event.stopPropagation();
          fileDropzone.classList.add("file-dropzone-active");
        }

        if (eventName === "dragleave" && fileInput && fileDropzone) {
          event.preventDefault();
          event.stopPropagation();
          fileDropzone.classList.remove("file-dropzone-active");
        }

        if (eventName === "drop" && fileInput && fileDropzone) {
          event.preventDefault();
          event.stopPropagation();
          fileDropzone.classList.remove("file-dropzone-active");
          const file = event.dataTransfer.files[0];
          if (!file) return;
          fileInput.files = event.dataTransfer.files;
          showSelectedFile(file);
        }
      });
    });
  }
}

function showSelectedFile(file) {
  const filenames = document.querySelectorAll(".media-dropzone-text");
  // Update each active dropzone because create and edit forms can coexist.
  for (const filename of filenames) {
    filename.textContent = file.name;
  }
}