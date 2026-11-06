import { initializeMediaTable } from "./datatables.js";

htmx.onLoad((content) => {
  initializeMediaTable(content);
  initializeMediaDropzone();
  // Media lists are loaded with HTMX, so bind selection behavior after each swap.
  initializeMediaSelection(content);
});

// Media lists are replaced by HTMX, so use one delegated listener to handle
// selection for both existing and newly loaded media items.
function initializeMediaSelection(content) {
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

// Track whether an existing attachment should be retained or removed when the
// test case form is submitted.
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
    // HTMX re-runs this after every swap, so bind each input only once.
    if (fileInput.dataset.dropzoneBound) continue;

    const fileDropzone = fileInput.closest("form")?.querySelector(".media-dropzone");
    if (!fileDropzone) continue;
    fileInput.dataset.dropzoneBound = "true";

    // Remember the prompt text so it can be restored when the selection is cleared.
    const label = fileDropzone.querySelector(".media-dropzone-text");
    if (label && label.dataset.defaultText === undefined) {
      label.dataset.defaultText = label.textContent;
    }

    // Keep the filename shown in the dropzone synchronized with the selected files.
    fileInput.addEventListener("change", (event) => {
      const files = event.target.files;
      if (files.length === 0) return;
      showSelectedFiles(fileInput, files);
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

          // Single-file inputs keep only the first dropped file.
          const dropped = Array.from(event.dataTransfer.files);
          const selected = fileInput.multiple ? dropped : dropped.slice(0, 1);
          if (selected.length === 0) return;

          const transfer = new DataTransfer();
          selected.forEach((file) => transfer.items.add(file));
          fileInput.files = transfer.files;
          showSelectedFiles(fileInput, transfer.files);
        }
      });
    });
  }
}

// Restore a form's dropzones to their empty state, e.g. when its inputs are cleared.
export function resetMediaDropzone(form) {
  for (const fileInput of form.querySelectorAll(".media-file")) {
    fileInput.value = "";
  }
  for (const label of form.querySelectorAll(".media-dropzone-text")) {
    if (label.dataset.defaultText !== undefined) {
      label.textContent = label.dataset.defaultText;
    }
  }
}

function showSelectedFiles(fileInput, files) {
  // Scope to the input's form so unrelated dropzones on the page are not changed.
  const scope = fileInput.closest("form") ?? document;
  const names = Array.from(files, (file) => file.name).join(", ");
  for (const filename of scope.querySelectorAll(".media-dropzone-text")) {
    filename.textContent = names;
  }
}