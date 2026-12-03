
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
    opens: "left",
    minDate,
    maxDate,
    // Keep the initial selection within the dates users can pick.
    startDate: moment.min(moment.max(startDate, minDate), maxDate),
    endDate: moment.min(moment.max(endDate, minDate), maxDate),
    // TODO: Set format to user's local.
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

// HTMX renders a new input when it refreshes the metrics.
htmx.onLoad((content) => {
  const input = content.id === "usageCustomRange"
    ? content
    : content.querySelector("#usageCustomRange");
  if (input) bindUsageDateRange(input);
});

document.body.addEventListener("htmx:beforeCleanupElement", ({ detail: { elt } }) => {
  if (elt.id !== "usageCustomRange") return;

  const $input = $(elt);
  const picker = $input.data("daterangepicker");
  if (!picker) return;

  // The date picker appends its calendar panel to <body>, outside the fragment HTMX replaces.
  $input.off("hide.daterangepicker");
  picker.hide();
  picker.remove();
});

// Ensure blank IDs and dates superseded by a preset are removed from the request.
document.body.addEventListener("htmx:configRequest", (event) => {
  if (!event.target.closest("#usageControls")) return;
  const { parameters } = event.detail;

  if (!parameters.agent_id) delete parameters.agent_id;
  if (!parameters.task_id) delete parameters.task_id;

  if (parameters.period) {
    delete parameters.start;
    delete parameters.end;
  }
});
