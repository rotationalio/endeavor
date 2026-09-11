import { initializeMediaTable } from "./datatables.js";

htmx.onLoad((content) => {
  initializeMediaTable(content);
  initializeMediaDropzone(content);
  syncSelectedEditMedia();
});

export function initializeMediaDropzone(content = document) {
  // Text form file input and dropzone.
  const textFileInput = content.querySelector("#file");
  const textFileDropzone = content.querySelector("#dropzone");
  
  // Edit form file input and dropzone.
  const editFileInput = content.querySelector("#editFile");
  const editFileDropzone = content.querySelector("#editDropzone");
  

  let fileInput;
  let fileDropzone;
  if (textFileInput && textFileDropzone) {
    fileInput = textFileInput;
    fileDropzone = textFileDropzone;
  }
  if (editFileInput && editFileDropzone) {
    fileInput = editFileInput;
    fileDropzone = editFileDropzone;
  }
  
  if (!fileInput || !fileDropzone) {
    console.error("File input or file dropzone not found");
    return;
  }

  console.log(fileInput.name);
  console.log(fileDropzone.name);

  // Listen for when a user clicks to upload a file and display
  // the selected file name.
  fileInput.addEventListener("change", (event) => {
    const file = event.target.files[0];
    if (!file) return;
    showSelectedFile(file);
  });

  // Give users the ability to upload files via drag and drop.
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

function showSelectedFile(file) {
  const filename = document.getElementById("dropzone-filename");
  const editFilename = document.getElementById("edit-dropzone-filename");
  if (filename) {
    filename.textContent = file.name;
  }
  if (editFilename) {
    editFilename.textContent = file.name;
  }
  console.log(file.name);
}

export function syncSelectedEditMedia() {
  const selectedIDs = new Set();

  for (const span of document.querySelectorAll('[data-selected-media-id]')) {
    selectedIDs.add(span.dataset.selectedMediaId);
  }

  for (const input of document.querySelectorAll('#editMediaList input[name="attachments[]"]')) {
    input.checked = selectedIDs.has(input.value);
  }
}