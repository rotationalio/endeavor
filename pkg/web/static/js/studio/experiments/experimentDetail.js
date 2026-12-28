import { initializeSelect2 } from "../../ui/select2.js";
import { initializeGenerationsTable } from "../generations/datatables.js";
import { copyToClipboard, toggleIcon } from "../../utils/clipboard.js";
import { initializeReleaseModalEvents } from "../tasks/release.js";

initializeReleaseModalEvents();

htmx.onLoad((content) => {
  initializeSelect2(content);
  initializeGenerationsTable(content);
});

// TODO: Initialize quill editor inside onload
// Initialize Quill editor. This is a workaround for theme switch re-initialization issue per the AppStack documentation.
let isQuillInitialized = false;
let editor;

document.addEventListener("htmx:afterSettle", (e) => {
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
    placeholder: "Add a comment...",
    bounds: "#quill-editor"
  })
  editor.root.style.minHeight = "100px";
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

document.body.addEventListener("htmx:afterSettle", (e) => {
  // Add chroma-pre class to pre elements inside prompts for
  // custom CSS.
  const promptEls = document.querySelectorAll('.prompt');
  promptEls.forEach(prompt => {
    const preEl = prompt.querySelectorAll('pre');
    preEl.forEach(pre => {
      pre.classList.add('chroma-pre');
    });
  });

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
