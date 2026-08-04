import { initializeDatatables } from "../../ui/datatables.js";

export function initializeTeamTable(content) {
  const teamTableSelector = "#team-table";
  const teamTableOptions = {
    order: [[0, "asc"]],
    language: {
      emptyTable:
        "No team members have been added. Click Add User above to get started!",
    },
  };

  initializeDatatables(content, teamTableSelector, teamTableOptions)
}