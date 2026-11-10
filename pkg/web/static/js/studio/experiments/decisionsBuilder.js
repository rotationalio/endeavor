// Decisions builder for the experiment draft form.
//
// Models with the decisions output modality take typed questions instead of a system
// prompt. This replaces the system prompt textarea with inputs and writes the JSON they
// describe back into #prompts_system, which is what is saved and sent to Horizon.

// Each question type maps to [label, help text].
const QUESTION_TYPES = {
  noul: ["Yes / No", "A yes/no question. The model answers with how likely the answer is yes. Optionally describe what yes and no mean here."],
  choice: ["Choice", "Pick one of several options. Add each option with a short description of when it applies."],
  score: ["Score", "Rate on an ordered scale. Add the levels from lowest to highest (for example: poor, fair, good, excellent). The model answers with where on the scale the input falls."],
};

// Creates an element. Special props: class, text. Other props are set as attributes.
function el(tag, props = {}, ...children) {
  const node = document.createElement(tag);
  for (const [key, value] of Object.entries(props)) {
    if (value == null || value === false) continue;
    if (key === "class") node.className = value;
    else if (key === "text") node.textContent = value;
    else node.setAttribute(key, value);
  }
  node.append(...children);
  return node;
}

function textInput(cls, placeholder, value = "") {
  return el("input", { type: "text", class: `form-control form-control-sm ${cls}`, placeholder, value });
}

function button(action, label) {
  return el("button", { type: "button", class: "btn btn-sm btn-outline-secondary", "data-action": action, text: label });
}

// An info icon explaining a question type. Rows are added after the page's tooltips are
// initialized, so each icon sets up its own.
function typeHelp(type) {
  const icon = el("i", { class: "db-q-help fas fa-fw fa-circle-info text-muted", "data-bs-toggle": "tooltip", "data-bs-placement": "top", title: QUESTION_TYPES[type][1] });
  if (typeof bootstrap !== "undefined") bootstrap.Tooltip.getOrCreateInstance(icon);
  return icon;
}

function removeButton() {
  return el(
    "button",
    { type: "button", class: "btn btn-sm btn-outline-danger", "data-action": "remove-row", "aria-label": "Remove" },
    el("i", { class: "fas fa-fw fa-trash" }),
  );
}

// ---- Rendering -------------------------------------------------------------

function optionRow(name = "", description = "") {
  return el("div", { class: "db-option d-flex gap-2 mb-1" }, textInput("db-option-name", "option", name), textInput("db-option-desc", "what this option means", description), removeButton());
}

function levelRow(label = "") {
  return el("div", { class: "db-level d-flex gap-2 mb-1" }, textInput("db-level-label", "level (lowest first)", label), removeButton());
}

// Fills the criteria inputs for a question type.
function renderCriteria(container, type, criteria) {
  container.replaceChildren();

  if (type === "noul") {
    container.append(el("div", { class: "d-flex gap-2" }, textInput("db-noul-true", "Yes means... (optional)", criteria?.true), textInput("db-noul-false", "No means... (optional)", criteria?.false)));
  } else if (type === "choice") {
    const entries = Object.entries(criteria || {});
    const rows = (entries.length ? entries : [["", ""], ["", ""]]).map(([name, description]) => optionRow(name, description));
    container.append(el("div", { class: "db-options" }, ...rows), button("add-option", "Add option"));
  } else if (type === "score") {
    const labels = Array.isArray(criteria) && criteria.length ? criteria : ["", ""];
    container.append(el("div", { class: "db-levels" }, ...labels.map(levelRow)), button("add-level", "Add level"));
  }
}

// Questions are keyed 1, 2, 3... Ids are never reused or renumbered, so answers keep their keys.
function nextQuestionId(root) {
  const id = Number(root.dataset.nextId || 1);
  root.dataset.nextId = id + 1;
  return String(id);
}

function questionRow(id, question = {}) {
  const type = question.type || "noul";
  const typeSelect = el("select", { class: "form-select form-select-sm db-q-type" }, ...Object.entries(QUESTION_TYPES).map(([value, [label]]) => el("option", { value, text: label })));
  typeSelect.value = type;

  const criteria = el("div", { class: "db-q-criteria" });
  renderCriteria(criteria, type, question.criteria);

  return el(
    "div",
    { class: "db-question border rounded p-2 mb-2", "data-id": id },
    el("div", { class: "d-flex align-items-center gap-2 mb-2" }, el("span", { class: "fw-semibold small text-nowrap", text: `Question ${id}` }), typeSelect, typeHelp(type), removeButton()),
    el("textarea", { class: "form-control form-control-sm mb-2 db-q-instructions", rows: "2", placeholder: "What should the model decide?", text: question.instructions }),
    criteria,
  );
}

function renderBuilder(root, spec = {}) {
  const questions = Object.entries(spec.questions || {});
  const highest = Math.max(0, ...questions.map(([id]) => Number(id)).filter(Number.isFinite));
  root.dataset.nextId = highest + 1;

  const rows = questions.map(([id, q]) => questionRow(id, q));
  if (!rows.length) rows.push(questionRow(nextQuestionId(root)));

  root.replaceChildren(
    el("p", { class: "form-label fw-semibold mb-2", text: "Questions" }),
    el("div", { class: "db-questions" }, ...rows),
    button("add-question", "Add question"),
  );
}

// ---- Reading ---------------------------------------------------------------

// Returns the criteria, or undefined when empty so it is left out of the JSON.
function orUndefined(criteria) {
  return (Array.isArray(criteria) ? criteria.length : Object.keys(criteria).length) ? criteria : undefined;
}

function readCriteria(row, type) {
  const value = (selector) => row.querySelector(selector)?.value.trim();

  if (type === "noul") {
    const answers = [["true", value(".db-noul-true")], ["false", value(".db-noul-false")]];
    return orUndefined(Object.fromEntries(answers.filter(([, text]) => text)));
  }

  if (type === "choice") {
    const options = Array.from(row.querySelectorAll(".db-option"), (option) => [option.querySelector(".db-option-name").value.trim(), option.querySelector(".db-option-desc").value.trim()]);
    return orUndefined(Object.fromEntries(options.filter(([name]) => name)));
  }

  return orUndefined(Array.from(row.querySelectorAll(".db-level-label"), (input) => input.value.trim()).filter(Boolean));
}

// Reads the questions, skipping any without instructions since there is nothing to decide.
function readQuestions(root) {
  const questions = {};
  root.querySelectorAll(".db-question").forEach((row) => {
    const instructions = row.querySelector(".db-q-instructions").value.trim();
    if (!instructions) return;

    const type = row.querySelector(".db-q-type").value;
    const question = { type, instructions };
    const criteria = readCriteria(row, type);
    if (criteria !== undefined) question.criteria = criteria;
    questions[row.dataset.id] = question;
  });
  return questions;
}

// Writes the builder's JSON into the system prompt textarea and notifies the form so it
// autosaves. An empty builder clears the prompt, which keeps the section incomplete.
function writeSystemPrompt(root) {
  const textarea = document.getElementById("prompts_system");
  if (!textarea) return;

  const questions = readQuestions(root);
  const next = Object.keys(questions).length ? JSON.stringify({ questions }, null, 2) : "";
  if (textarea.value === next) return;

  textarea.value = next;
  textarea.dispatchEvent(new Event("input", { bubbles: true }));
}

function parseSpec(text) {
  try {
    const value = JSON.parse(text);
    return value && typeof value === "object" && !Array.isArray(value) ? value : null;
  } catch {
    return null;
  }
}

// ---- Wiring ----------------------------------------------------------------

function onClick(root, event) {
  const target = event.target.closest("[data-action]");
  if (!target || !root.contains(target)) return;

  switch (target.dataset.action) {
    case "add-question":
      root.querySelector(".db-questions").append(questionRow(nextQuestionId(root)));
      break;
    case "add-option":
      target.previousElementSibling.append(optionRow());
      break;
    case "add-level":
      target.previousElementSibling.append(levelRow());
      break;
    case "remove-row":
      target.closest(".db-option, .db-level, .db-question").remove();
      break;
    default:
      return;
  }
  writeSystemPrompt(root);
}

function onChange(root, event) {
  if (event.target.matches(".db-q-type")) {
    const row = event.target.closest(".db-question");
    renderCriteria(row.querySelector(".db-q-criteria"), event.target.value);

    const icon = row.querySelector(".db-q-help");
    bootstrap.Tooltip.getInstance(icon)?.dispose();
    icon.replaceWith(typeHelp(event.target.value));
  }
  writeSystemPrompt(root);
}

// The server renders the builder in place of the system prompt for decisions models, so it
// only exists when needed. Each time it is rendered, fill it from the saved JSON.
function initDecisionsBuilder() {
  const root = document.getElementById("decisionsBuilder");
  const textarea = document.getElementById("prompts_system");
  if (!root || !textarea || root.dataset.ready) return;

  root.dataset.ready = "true";
  renderBuilder(root, parseSpec(textarea.value) || {});
  root.addEventListener("click", (event) => onClick(root, event));
  root.addEventListener("input", () => writeSystemPrompt(root));
  root.addEventListener("change", (event) => onChange(root, event));
}

htmx.onLoad(initDecisionsBuilder);
