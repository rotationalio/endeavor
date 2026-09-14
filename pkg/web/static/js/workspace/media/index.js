import { initializeMediaTable } from "./datatables.js";

htmx.onLoad((content) => {
  initializeMediaTable(content);
  initializeMediaDropzone();
  // Media lists are loaded with HTMX, so bind selection behavior after each swap.
  initializeMediaSelection(content);
  // Restore existing version attachments after the media list is rendered.
  syncSelectedEditMedia();
});

function initializeMediaSelection(content) {
  if (document.body.dataset.mediaSelectionInitialized) return;
  document.body.dataset.mediaSelectionInitialized = "true";

  document.body.addEventListener("click", (event) => {
    const label = event.target.closest("label.btn-selectable");
    if (!label || !label.closest("#editMediaList, #editMediaAttachments")) return;

    // The checkbox has no id/for pair because create and edit lists can share media IDs.
    event.preventDefault();
    const checkbox = label.parentElement.querySelector(".media-checkbox");
    if (!checkbox) return;

    checkbox.checked = !checkbox.checked;
    moveSelectedEditMedia(checkbox);
  });
}

function moveSelectedEditMedia(checkbox, moveToAttachments = false) {
  const item = checkbox.closest("[data-media-id]");
  const target = document.querySelector("#editMediaAttachments");
  const sourceList = document.querySelector("#editMediaList ul");
  if (!item || !target || !sourceList) return;

  if (checkbox.checked) {
    // Newly selected files remain in the picker until the edit form is saved.
    // Existing attachments are explicitly moved here during initialization.
    if (!moveToAttachments) return;

    // Remove the server-rendered copy before moving the picker item into attachments.
    target.querySelector(`[data-media-id="${checkbox.value}"]`)?.remove();
    // Keep the checked input in the form, but place it after the label so the
    // checked-state CSS does not make an attachment appear selected.
    item.append(checkbox);
    target.append(item);
    return;
  }

  // Restore the original picker structure so its hover and selected styles work.
  item.prepend(checkbox);
  item.querySelector("label")?.classList.add("btn-selectable");
  sourceList.append(item);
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

export function syncSelectedEditMedia() {
  const selectedIDs = new Set();

  // Existing attachments are exposed by the version editor as data attributes.
  for (const span of document.querySelectorAll('[data-selected-media-id]')) {
    selectedIDs.add(span.dataset.selectedMediaId);
  }

  // Check existing attachments and move them into the edit attachment list.
  for (const input of document.querySelectorAll("#editMediaList .media-checkbox")) {
    input.checked = selectedIDs.has(input.value);
    if (input.checked) {
      moveSelectedEditMedia(input, true);
    }
  }
}