// --------------------------------------------------------------------------------
// HTMX Event Listeners
// --------------------------------------------------------------------------------

import { initializeSelect2 } from "../../ui/select2.js";
import { copyToClipboard, toggleIcon } from "../../utils/clipboard.js";
import "../../utils/output.js";

// Initialize GLightBox to display media.
const lightbox = GLightbox({ selector: ".glightbox" });

// Module-scoped Quill instance used by comment form handlers.
let editor;

// TODO: Make export function and move to js/ui dir.
function initializeQuill() {
  const quillEditor = document.getElementById("quill-editor");
  if (!quillEditor) return;

  // Already initialized (Quill rewrites the container DOM).
  if (quillEditor.classList.contains("ql-container") || quillEditor.querySelector(".ql-editor")) return;

  const toolbarOptions = [
    [{ 'header': [1, 2, 3, 4, 5, 6, false] }],
    ['bold', 'italic', 'underline', 'strike'],
    ['blockquote', 'code-block'],
    ['link'],
    [{ 'list': 'ordered' }, { 'list': 'bullet' }, { 'list': 'check' }],
    [{ 'indent': '-1' }, { 'indent': '+1' }],
    ['clean']
  ];

  editor = new Quill(quillEditor, {
    theme: "snow",
    modules: {
      toolbar: toolbarOptions
    },
    placeholder: "Add a review note...",
    bounds: quillEditor
  });
  editor.root.style.minHeight = "100px";
}

htmx.onLoad((content) => {
  initializeSelect2(content);
  initializeQuill();
  lightbox.reload();
})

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

document.addEventListener("htmx:afterSettle", () => {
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
    if (commentInput && editor) {
      form.content = editor.root.innerHTML;
    }
  }
});

document.body.addEventListener("htmx:afterRequest", function (e) {
  if (e.detail.target.id === "comment-form" && e.detail.successful && editor) {
    editor.root.innerHTML = "";
  }
});
