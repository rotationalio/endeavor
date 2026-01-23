import { initializeDatatables } from "../../ui/datatables.js";

export function initializeTeamTable(content) {
  const teamTableSelector = "#team-table";
  const teamTableOptions = {
    order: [[0, "asc"]],
  };

  initializeDatatables(content, teamTableSelector, teamTableOptions)
}