import { formValidation } from "../../main.js";
import { initializeTasksTable } from "../tasks/datatables.js";

htmx.onLoad((content) => {
  initializeTasksTable(content);
});

document.body.addEventListener("htmx:afterSettle", () => {
  const editAgentForm = "#editAgentForm";
  if (editAgentForm) {
    formValidation(editAgentForm);
  }

  const createObjectiveForm = "#createObjectiveForm";
  if (createObjectiveForm) {
    formValidation(createObjectiveForm);
  }

  const editObjectiveForm = "#editObjectiveForm";
  if (editObjectiveForm) {
    formValidation(editObjectiveForm);
  }
});

document.body.addEventListener("click", (event) => {
  const addButton = event.target.closest("#criteria-add");
  if (addButton) {
    const container = addButton.closest("form")?.querySelector("#criteria-container");
    if (!container) {
      return;
    }
    const rows = container.querySelectorAll(".criteria-row");
    const index = rows.length;
    const row = document.createElement("div");
    row.className = "input-group mb-2 criteria-row";
    row.innerHTML = `
      <input type="text" class="form-control" id="criteria-${index}" name="bao.kpis[${index}].criteria" required
        placeholder="How will you measure success? (e.g. Reduce time by 50%)">
      <button type="button" class="btn btn-outline-danger criteria-remove" aria-label="Remove success criterion">
        <i class="fas fa-fw fa-trash" aria-hidden="true"></i>
      </button>
    `;
    container.appendChild(row);
    return;
  }

  const removeButton = event.target.closest(".criteria-remove");
  if (!removeButton) {
    return;
  }

  const row = removeButton.closest(".criteria-row");
  const container = row.closest("#criteria-container");
  row.remove();

  container.querySelectorAll(".criteria-row").forEach((criteriaRow, index) => {
    const input = criteriaRow.querySelector("input");
    input.id = `criteria-${index}`;
    input.name = `bao.kpis[${index}].criteria`;
  });
});