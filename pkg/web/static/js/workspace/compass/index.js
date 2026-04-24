
// HTMX Event Listeners
document.body.addEventListener("htmx:afterRequest", (event) => {
  const targetId = event.target.id;
  const domainForm =
    targetId === "save-file" ||
    targetId === "save-recording-form" ||
    targetId === "text-form";
  if (!domainForm || !event.detail.successful) return;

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
});

document.body.addEventListener("htmx:afterSettle", (event) => {
  // Change stepper active element after a successful request.
  // After an outerHTML swap, event.detail.target is the detached original element.
  // Use getElementById to get the newly swapped-in element which carries data-step-index.
  if (event.detail?.target?.id === "compass-content") {
    const newContent = document.getElementById("compass-content");
    if (!newContent) return;

    const stepIndex = parseInt(newContent.dataset.stepIndex, 10);
    if (isNaN(stepIndex)) return;

    const activeStepperItem = document.querySelector(".compass-stepper-item.active");
    if (activeStepperItem) {
      activeStepperItem.classList.remove("active", "text-white");
    }

    const nextStepperItem = document.querySelector(`.compass-stepper-item:nth-child(${stepIndex + 1})`);
    if (!nextStepperItem) return;
    nextStepperItem.classList.add("active", "text-white");
  }
});

// Non-HTMX Event Listeners
const fileContent = document.getElementById("file-content");
const fileInput = document.getElementById("file");
const filePreviewCol = document.getElementById("file-preview-col");
const textContent = document.getElementById("text-content");
const transcript = document.getElementById("transcript");
const uploadFileCol = document.getElementById("upload-file-col");


if (fileInput) {
  fileInput.addEventListener("change", (event) => {
    const file = event.target.files[0];
    if (!file) return;

    const reader = new FileReader();
    reader.onload = (event) => {
      if (filePreviewCol && uploadFileCol) {
        uploadFileCol.classList.add("col-lg-5");
        filePreviewCol.classList.remove("d-none");
        fileContent.value = event.target?.result;
      }
    };
    reader.readAsText(file);
  });
}