import { formValidation } from "../../main.js";
import { initializeTasksTable } from "../tasks/datatables.js";

htmx.onLoad((content) => {
  initializeTasksTable(content);
  initializeCriteriaControls(content);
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

const removeEmptyCriteria = (event) => {
  const parameters = event.detail.parameters;
  Object.keys(parameters).forEach((key) => {
    if (!key.startsWith("bao.kpis[") || !key.endsWith("].criteria")) {
      return;
    }

    const value = parameters[key];
    if (value === null || value === undefined || String(value).trim() === "") {
      delete parameters[key];
    }
  });
};

const initializeCriteriaControls = (content) => {
  const renumberCriteria = (container) => {
    container.querySelectorAll(".criteria-row").forEach((criteriaRow, index) => {
      const input = criteriaRow.querySelector("input");
      input.id = `criteria-${index}`;
      input.name = `bao.kpis[${index}].criteria`;
    });
  };

  const removeCriteria = (event) => {
    const removeButton = event.currentTarget;
    const row = removeButton.closest(".criteria-row");
    const container = row?.closest("#criteria-container");
    if (!row || !container) {
      return;
    }

    row.remove();
    renumberCriteria(container);
  };

  content.querySelectorAll(".criteria-remove").forEach((removeButton) => {
    removeButton.addEventListener("click", removeCriteria);
  });

  content.querySelectorAll("#createObjectiveForm, #editObjectiveForm").forEach((form) => {
    form.addEventListener("htmx:configRequest", removeEmptyCriteria);
  });

  content.querySelectorAll("#criteria-add").forEach((addButton) => {
    addButton.addEventListener("click", () => {
      const container = addButton.closest("form")?.querySelector("#criteria-container");
      if (!container) {
        return;
      }

      const index = container.querySelectorAll(".criteria-row").length;
      const row = document.createElement("div");
      row.className = "input-group mb-3 criteria-row";
      row.innerHTML = `
        <input type="text" class="form-control" id="criteria-${index}" name="bao.kpis[${index}].criteria"
          placeholder="How will you measure success? (e.g. Reduce time by 50%)">
        <button type="button" class="btn btn-danger criteria-remove" aria-label="Remove success criteria">
          <i class="fas fa-fw fa-trash" aria-hidden="true"></i>
        </button>
      `;
      container.appendChild(row);
      row.querySelector(".criteria-remove").addEventListener("click", removeCriteria);
    });
  });
};
