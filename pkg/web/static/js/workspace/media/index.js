import { initializeMediaTable } from "./datatables.js";

htmx.onLoad((content) => {
  initializeMediaTable(content);
  initializeMediaDropzone();
  initializeMediaSelection(content);
  syncSelectedEditMedia();
});

function initializeMediaSelection(content) {
  for (const label of content.querySelectorAll("label.btn-selectable")) {
    label.addEventListener("click", (event) => {
      event.preventDefault();
      const checkbox = label.parentElement.querySelector(".media-checkbox");
      if (checkbox?.matches(".media-checkbox")) {
        checkbox.checked = !checkbox.checked;
        if (label.closest("#editMediaList, #editMediaAttachments")) {
          moveSelectedEditMedia(checkbox);
        }
      }
    });
  }
}

function moveSelectedEditMedia(checkbox) {
  const item = checkbox.closest("[data-media-id]");
  const target = document.querySelector("#editMediaAttachments");
  const sourceList = document.querySelector("#editMediaList ul");
  if (!item || !target || !sourceList) return;

  if (checkbox.checked) {
    target.querySelector(`[data-media-id="${checkbox.value}"]`)?.remove();
    item.append(checkbox);
    target.append(item);
    return;
  }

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
  for (const filename of filenames) {
    filename.textContent = file.name;
  }
}

export function syncSelectedEditMedia() {
  const selectedIDs = new Set();

  for (const span of document.querySelectorAll('[data-selected-media-id]')) {
    selectedIDs.add(span.dataset.selectedMediaId);
  }

  for (const input of document.querySelectorAll("#editMediaList .media-checkbox")) {
    input.checked = selectedIDs.has(input.value);
    if (input.checked) {
      moveSelectedEditMedia(input);
    }
  }
}