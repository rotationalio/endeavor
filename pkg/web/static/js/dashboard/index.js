import { initializeTasksTable } from "../tasks/datatables.js";

htmx.onLoad((content) => {
  initializeTasksTable(content);
});