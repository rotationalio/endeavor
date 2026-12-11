import { initializeSelect2 } from "../../ui/select2.js";
import "./usageChart.js";

/* Code to manage the daterangepicker library used to display a calendar */
const DATE_FORMAT = "MM/DD/YY";
const ISO_DATE = "YYYY-MM-DD";
const MIN_DATE = "2026-01-01";

function formatRange(start, end) {
  return `${start.format(DATE_FORMAT)} - ${end.format(DATE_FORMAT)}`;
}

// Submit selected custom date range as full UTC days after user clicks the Apply button.
function bindUsageDateRange(input) {
  const $input = $(input);
  if ($input.data("daterangepicker")) return;

  // Keep the server's YYYY-MM-DD dates as written when initializing the date picker.
  // Note: Moment is used because it is bundled with the daterangepicker library.
  const startDate = moment(input.dataset.start, ISO_DATE);
  const endDate = moment(input.dataset.end, ISO_DATE);
  const minDate = moment(MIN_DATE, ISO_DATE);
  const maxDate = moment(moment.utc().format(ISO_DATE), ISO_DATE);

  // Initialize the date picker.
  $input.daterangepicker({
    autoApply: false,
    // Keep the server-rendered label visible until a user clicks Apply.
    autoUpdateInput: false,
    opens: "center",
    minDate,
    maxDate,
    // Keep the initial selection within the dates users can pick.
    startDate: moment.min(moment.max(startDate, minDate), maxDate),
    endDate: moment.min(moment.max(endDate, minDate), maxDate),
    locale: { format: DATE_FORMAT },
  });

  const picker = $input.data("daterangepicker");
  // Keep a copy of the last applied dates while the picker edits its draft range.
  let confirmedStart = picker.startDate.clone();
  let confirmedEnd = picker.endDate.clone();

  picker.container.find("button.applyBtn").attr("aria-describedby", "usageCustomRangeHelp");

  $input.on("apply.daterangepicker", () => {
    confirmedStart = picker.startDate.clone();
    confirmedEnd = picker.endDate.clone();
    input.value = formatRange(confirmedStart, confirmedEnd);

    const form = input.form;
    // Switching to a custom range clears the preset and submits both full UTC days.
    const preset = form.querySelector('input[name="period"]:checked');
    if (preset) preset.checked = false;

    form.elements.start.value = confirmedStart.format(ISO_DATE) + "T00:00:00Z";
    form.elements.end.value = confirmedEnd.format(ISO_DATE) + "T23:59:59.999999999Z";
    form.requestSubmit();
  });

  $input.on("hide.daterangepicker", () => {
    // Wait for Apply to save the new range before updating the calendar. If a user
    // closes the calendar without clicking Apply, restore the previously selected range.
    // Resetting immediately could overwrite the dates Apply is about to read. A timer
    // could let the calendar reopen before the reset. A microtask avoids both cases.
    queueMicrotask(() => {
      picker.setStartDate(confirmedStart);
      picker.setEndDate(confirmedEnd);
    });
  });
}

function loadDeployedTaskOptions(event, container, taskPrompt) {
  // Reset the deployed task dropdown before the change bubbles to #usageFilterForm
  // so a previous agent's task_id is not submitted with the newly selected agent.
  container.replaceChildren(taskPrompt.cloneNode(true));

  const agentID = $("#usageAgentFilter").find(":selected").val();
  if (!agentID) {
    return;
  }

  // Register the selected agent's URL before firing the container's HTML trigger.
  container.setAttribute("hx-get", `/v2/agents/${agentID}/tasks/options?page_size=1000`);
  htmx.process(container);
  htmx.trigger(container, "load-deployed-tasks");
}

htmx.onLoad((content) => {
  // The agent select arrives in its own HTMX response.
  if (content.id === "usageAgentFilter") {
    const container = document.getElementById("usageDeployedTaskFilterContainer");
    const taskPrompt = container?.querySelector("#usageDeployedTaskFilter");
    if (taskPrompt) {
      content.addEventListener("change", (event) => loadDeployedTaskOptions(event, container, taskPrompt));
    }
  }
  if (content.matches("#usageAgentFilter.select2, #usageDeployedTaskFilter.select2")) {
    // The shared Select2 helper searches descendants, so pass the select's parent.
    initializeSelect2(content.parentElement);
  }

  // HTMX renders a new input when it refreshes the metrics.
  const input = content.id === "usageCustomRange"
    ? content
    : content.querySelector("#usageCustomRange");
  if (input) bindUsageDateRange(input);
});

document.addEventListener("htmx:beforeCleanupElement", ({ detail: { elt } }) => {
  if (elt.id !== "usageCustomRange") return;

  const $input = $(elt);
  const picker = $input.data("daterangepicker");
  if (!picker) return;

  // The date picker appends its calendar panel to <body>, outside the fragment HTMX replaces.
  $input.off("hide.daterangepicker");
  picker.hide();
  picker.remove();
});

// Ensure blank IDs and conflicting date/period params are removed from usage requests.
document.addEventListener("htmx:configRequest", (event) => {
  if (!event.target.closest("#usageControls, #usageActivityContainer")) return;
  const { parameters } = event.detail;

  if (!parameters.agent_id) delete parameters.agent_id;
  if (!parameters.task_id) delete parameters.task_id;

  if (parameters.period) {
    delete parameters.start;
    delete parameters.end;
  } else {
    delete parameters.period;
    if (!parameters.start) delete parameters.start;
    if (!parameters.end) delete parameters.end;
  }
});
