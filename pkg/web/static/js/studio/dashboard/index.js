import { formValidation } from "../../main.js";
import { initializeTasksTable } from "../tasks/datatables.js";


htmx.onLoad((content) => {
  initializeTasksTable(content);
});

// Validate create agent form.
document.addEventListener("DOMContentLoaded", () => {
  formValidation("#createAgentForm");
});