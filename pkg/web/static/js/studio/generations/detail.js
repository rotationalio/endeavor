// --------------------------------------------------------------------------------
// HTMX Event Listeners
// --------------------------------------------------------------------------------

import { initializeSelect2 } from "../../ui/select2.js";
import { copyToClipboard, toggleIcon } from "../../utils/clipboard.js";

// Initialize GLightBox to display media.
const lightbox = GLightbox({ selector: ".glightbox" });

htmx.onLoad((content) => {
  initializeSelect2(content);
  lightbox.reload();
})

function toggleOutput() {
  const richOutput = document.getElementById("outputRich");
  const rawOutput = document.getElementById("outputRaw");
  const toggleBtn = document.getElementById("toggleOutputBtn");

  if (!richOutput || !rawOutput || !toggleBtn) return;

  const showingRaw = !rawOutput.classList.contains("d-none");
  richOutput.classList.toggle("d-none", !showingRaw);
  rawOutput.classList.toggle("d-none", showingRaw);
  toggleBtn.textContent = showingRaw ? "Show Raw" : "Show Rich";
}

document.body.addEventListener("click", (event) => {
  if (event.target.closest("#toggleOutputBtn")) {
    toggleOutput();
  }
});

document.body.addEventListener("feedback-updated", () => {
  const successMessage = document.getElementById("success-message");
  const feedbackSubmitBtn = document.getElementById("feedback-submit-btn");
  const feedbackForm = document.querySelector("form[hx-post*='/feedback']");

  if (!successMessage || !feedbackSubmitBtn || !feedbackForm) return;

  successMessage.classList.remove("d-none");
  feedbackSubmitBtn.classList.remove("btn-primary");
  feedbackSubmitBtn.classList.add("btn-success");
  feedbackSubmitBtn.textContent = 'Feedback saved!';
  feedbackForm?.reset();

  setTimeout(() => {
    successMessage.classList.add("d-none");
    feedbackSubmitBtn.classList.remove("btn-success");
    feedbackSubmitBtn.classList.add("btn-primary");
    feedbackSubmitBtn.textContent = 'Submit';
  }, 3000);
});

// Initialize Quill editor. This is a workaround for theme switch re-initialization issue per the AppStack documentation.
let isQuillInitialized = false;
let editor;

document.addEventListener("htmx:afterSettle", () => {
  if (isQuillInitialized) return;

  isQuillInitialized = true;

  const toolbarOptions = [
    [{ 'header': [1, 2, 3, 4, 5, 6, false] }],
    ['bold', 'italic', 'underline', 'strike'],
    ['blockquote', 'code-block'],
    ['link'],
    [{ 'list': 'ordered' }, { 'list': 'bullet' }, { 'list': 'check' }],
    [{ 'indent': '-1' }, { 'indent': '+1' }],
    ['clean']
  ];

  editor = new Quill("#quill-editor", {
    theme: "snow",
    modules: {
      toolbar: toolbarOptions
    },
    placeholder: "Add a review note...",
    bounds: "#quill-editor"
  })
  editor.root.style.minHeight = "100px";

  const copyPromptBtn = document.querySelectorAll('.copy-prompt-btn');
  copyPromptBtn.forEach(btn => {
    const prompt = btn.parentElement?.nextElementSibling;
    const iconEl = btn.querySelector('.copy-prompt-icon');
    btn.addEventListener('click', () => {
      copyToClipboard(prompt);
      toggleIcon(iconEl, 'fa-copy', 'fa-check');
    });
  });
})

document.body.addEventListener("htmx:configRequest", function (e) {
  if (e.detail.target.id === "comment-form") {
    const form = e.detail.parameters;
    const commentInput = document.getElementById("comment-input");
    if (commentInput) {
      form.content = editor.root.innerHTML;
    }
  }
});

document.body.addEventListener("htmx:afterRequest", function (e) {
  if (e.detail.target.id === "comment-form" && e.detail.successful) {
    editor.root.innerHTML = "";
  }
});
