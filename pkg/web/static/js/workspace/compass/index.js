const fileInput = document.getElementById("file");

fileInput.addEventListener("change", (event) => {
  const file = event.target.files[0];
  if (!file) return;

  const reader = new FileReader();
  reader.onload = (event) => {
    const filePreviewCol = document.getElementById("file-preview-col");
    const uploadFileCol = document.getElementById("upload-file-col");
    const fileContent = document.getElementById("file-content");
    if (filePreviewCol && uploadFileCol) {
      uploadFileCol.classList.add("col-lg-5");
      filePreviewCol.classList.remove("d-none");
      fileContent.value = event.target?.result;
    }
  }
  reader.readAsText(file);
});

document.body.addEventListener("htmx:afterRequest", (event) => {
  if (event.target.id === "save-file" && event.detail.successful) {
    const transcript = document.getElementById("transcript");
    const fileContent = document.getElementById("file-content");
    const textContent = document.getElementById("text-content");
    
    // Clear uploaded file content after obtaining the domain.
    if (fileContent) {
      fileContent.value = "";
    }

    // Clear transcribed audio after obtaining the domain.
    if (transcript) {
      transcript.value = "";
    }

    // Clear manual entry after obtaining the domain.
    if (textContent) {
      textContent.value = "";
    }
  }
});