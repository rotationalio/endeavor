import { initializeMediaTable } from "./datatables.js";

htmx.onLoad((content) => {
  initializeMediaTable(content);
});

export function initializeMediaDropzone() {
  const fileInput = document.querySelector("#file");
  const fileDropzone = document.querySelector("#dropzone");
  if (!fileInput || !fileDropzone) return;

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
  if (filename) filename.textContent = file.name;
}

initializeMediaDropzone();