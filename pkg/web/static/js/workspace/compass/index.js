import { initializeSelect2 } from "../../ui/select2.js";

const fileContent = document.getElementById("file-content");
const fileInput = document.getElementById("file");
const fileDropzone = document.getElementById("dropzone");
const filePreviewCol = document.getElementById("file-preview-col");
const textContent = document.getElementById("text-content");
const transcript = document.getElementById("transcript");
const uploadFileCol = document.getElementById("upload-file-col");

const domainFormConfig = {
  "save-recording-form": { btnId: "save-recording-btn", statusId: "save-recording-status" },
  "save-file": { btnId: "save-file-btn", statusId: "save-file-status" },
  "text-form": { btnId: "save-text-btn", statusId: "save-text-status" },
};

// ---------------------------------------------------------------------------
// HTMX Event Handlers
// ----------------------------------------------------------------------------

// Render the Compass experiment model dropdown as a searchable select2 so users can
// type to find a model instead of scrolling. Only the model select is initialized here.
htmx.onLoad((content) => {
  content.querySelectorAll('select[id^="compass-experiment-model-"].select2').forEach((select) => {
    initializeSelect2(select.parentElement);
  });
});

document.body.addEventListener("htmx:beforeRequest", (event) => {
  const cfg = domainFormConfig[event.target.id];
  if (cfg) {
    const btn = document.getElementById(cfg.btnId);
    const status = document.getElementById(cfg.statusId);
    if (btn) btn.disabled = true;
    if (status) status.classList.remove("d-none");
  }

  if (event.target.id === "preview-agent-form") {
    const btn = document.getElementById("preview-agent-btn");
    if (btn) btn.disabled = true;
  }
});

document.body.addEventListener("htmx:afterRequest", (event) => {
  const targetId = event.target.id;
  const cfg = domainFormConfig[targetId];

  if (cfg) {
    const btn = document.getElementById(cfg.btnId);
    const status = document.getElementById(cfg.statusId);
    if (btn) btn.disabled = false;
    if (status) status.classList.add("d-none");
  }

  // Re-enable Preview Agent if its request failed (on success the page swaps away).
  if (targetId === "preview-agent-form" && !event.detail.successful) {
    const btn = document.getElementById("preview-agent-btn");
    if (btn) btn.disabled = false;
  }

  const domainForm = targetId in domainFormConfig;
  if (!domainForm || !event.detail.successful) return;

  // Enable Preview Agent once context has been saved successfully.
  const previewBtn = document.getElementById("preview-agent-btn");
  if (previewBtn) previewBtn.disabled = false;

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
  if (event.detail?.target?.id === "compass-content") {
    // Get the newly swapped-in element which carries the data-step-index.
    // The new content is the one that was swapped in, not the original element.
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

// ---------------------------------------------------------------------------
// Non-HTMX Event Listeners
// ---------------------------------------------------------------------------

// Listen for when a use clicks to upload a file and display
// a preview of the file content.
if (fileInput) {
  fileInput.addEventListener("change", (event) => {
    const file = event.target.files[0];
    if (!file || !isTextFile(file)) return;
    readUploadedFile(file);
  });
}

// Give users the ability to upload files via drag and drop.
if (fileInput && fileDropzone) {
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
        const file = event.dataTransfer.files[0];
        if (!file || !isTextFile(file)) return;
        readUploadedFile(file);
      }
    });
  });
};

function isTextFile(file) {
  if (!file.name.toLowerCase().endsWith(".txt")) {
    const fileDropzoneDanger = document.getElementById("file-dropzone-danger");
    if (fileDropzoneDanger) {
      let timer;
      // Show the danger zone and hide the dropzone.
      fileDropzoneDanger.classList.remove("d-none");
      fileDropzone.classList.add("d-none");

      // Clear any existing timer.
      clearTimeout(timer);

      // Hide the danger zone and show the dropzone after 3 seconds.
      timer = setTimeout(() => {
        fileDropzoneDanger.classList.add("d-none");
        fileDropzone.classList.remove("d-none");
      }, 3000);
    }
    return false;
  }
  return true;
}

function readUploadedFile(file) {
  const reader = new FileReader();
  reader.onload = (event) => {
    if (filePreviewCol && uploadFileCol) {
      uploadFileCol.classList.add("col-lg-5");
      filePreviewCol.classList.remove("d-none");
      fileContent.value = event.target?.result;
    }
  };
  reader.readAsText(file);
}

// Expand the captured context preview after a user clicks the
// "Show more" button.
document.addEventListener("htmx:afterSettle", () => {
  const showMoreBtn = document.getElementById("show-more-btn");
  const capturedContextCard = document.querySelector(".captured-context-card");
  if (showMoreBtn && capturedContextCard) {
    showMoreBtn.addEventListener("click", () => {
      const full = capturedContextCard.querySelector(".captured-context-full");
      const preview = capturedContextCard.querySelector(".captured-context-preview");

      if (!full || !preview) return;

      if (full.classList.contains("d-none")) {
        full.classList.remove("d-none");
        preview.classList.add("d-none");
      } else {
        preview.classList.remove("d-none");
        full.classList.add("d-none");
      }
    });
  }
});