import { formValidation } from "../../main.js";
import { initializeTasksTable } from "../tasks/datatables.js";

htmx.onLoad((content) => {
  initializeTasksTable(content);
  formatDisplayCriteria(content);
  formatModalOnOpen(content);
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

const formatModalCriteria = (content) => {
  const currentCriteria = content.querySelectorAll(
    "#criteria-container [name$='.criteria']",
  );
  const delimiters = /-\s*|[\r\n\t]+/;

  return [...currentCriteria].flatMap((criteria) =>
    criteria.value
      .split(delimiters)
      .map((part) => part.trim())
      .filter(Boolean),
  );
};

const formatModalOnOpen = (content) => {
  const modals = content.matches?.("#editObjectiveModal")
    ? [content]
    : content.querySelectorAll("#editObjectiveModal");

  modals.forEach((modal) => {
    modal.addEventListener("show.bs.modal", () => {
      const criteria = formatModalCriteria(modal);
      const container = modal.querySelector("#criteria-container");
      if (!container) {
        return;
      }

      const fields = [...container.querySelectorAll("[name$='.criteria']")];
      criteria.slice(fields.length).forEach((_, index) => {
        const row = document.createElement("div");
        row.className = "input-group mb-3 criteria-row";
        row.innerHTML = `
          <input type="text" class="form-control" id="criteria-${fields.length + index}"
            name="bao.kpis[${fields.length + index}].criteria"
            placeholder="How will you measure success? (e.g. Reduce time by 50%)">
          <button type="button" class="btn btn-outline-danger criteria-remove" aria-label="Remove success criteria">
            <i class="fas fa-fw fa-trash" aria-hidden="true"></i>
          </button>
        `;
        container.appendChild(row);
        row.querySelector(".criteria-remove").addEventListener("click", () => {
          row.remove();
          container.querySelectorAll(".criteria-row").forEach((criteriaRow, rowIndex) => {
            const input = criteriaRow.querySelector("input");
            input.id = `criteria-${rowIndex}`;
            input.name = `bao.kpis[${rowIndex}].criteria`;
          });
        });
      });

      [...container.querySelectorAll("[name$='.criteria']")].forEach((field, index) => {
        field.value = criteria[index] ?? "";
      });
    });
  });
};

const formatDisplayCriteria = (content) => {
  const delimiters = /-\s*|[\r\n\t]+/;

  content.querySelectorAll("#baoContent ul").forEach((list) => {
    const formattedCriteria = [...list.querySelectorAll(":scope > li")].flatMap((criteria) =>
      criteria.textContent
        .split(delimiters)
        .map((part) => part.trim())
        .filter(Boolean),
    );
    const className = list.querySelector("li")?.className ?? "mb-3 text-wrap";

    list.replaceChildren(
      ...formattedCriteria.map((part) => {
        const item = document.createElement("li");
        item.className = className;
        item.textContent = part;
        return item;
      }),
    );
  });
};

const removeEmptyCriteria = (event) => {
  const parameters = event.detail.parameters;
  const formattedCriteria = formatModalCriteria(event.currentTarget);

  for (const [key, value] of Object.entries(parameters)) {
    if (key.startsWith("bao.kpis[") && key.endsWith("].criteria")) {
      // Remove stale criteria parameters beyond the current non-empty criteria list.
      const index = Number(key.match(/\[(\d+)\]/)?.[1]);
      if (value === null || value === undefined || String(value).trim() === "" || index >= formattedCriteria.length) {
        delete parameters[key];
      }
    }
  }

  formattedCriteria.forEach((criteria, index) => {
    parameters[`bao.kpis[${index}].criteria`] = criteria;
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
