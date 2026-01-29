import { initializeLLMsTable } from "./datatables.js";

htmx.onLoad((content) => {
  initializeLLMsTable(content);
});