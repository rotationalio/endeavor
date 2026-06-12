import { initializeTasksTable } from "./datatables.js";

htmx.onLoad((content) => {
  initializeTasksTable(content);
});