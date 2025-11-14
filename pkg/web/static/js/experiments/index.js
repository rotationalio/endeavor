let selectedTaskID = null;
const createExperimentForm = "createExperimentForm";

// Listen for Select2 changes and update the create experiment form hx-post attribute.
$(document.body).on('change', '#task-select', function () {
  selectedTaskID = this.value;
  setFormHXPostAttribute(createExperimentForm, `/v1/tasks/${selectedTaskID}/experiments`);
});

// Set the create experiment form hx-post attribute with the initial task ID value.
document.body.addEventListener('htmx:afterSettle', () => {
  const taskSelect = document.getElementById('task-select');

  // Set task ID to the initial value if already selected.
  if (taskSelect) {
    selectedTaskID = taskSelect.value || null;

    if (selectedTaskID) {
      // Update the create experiment form hx-post attribute with the initial task ID value.
      setFormHXPostAttribute(createExperimentForm, `/v1/tasks/${selectedTaskID}/experiments`);
    }
  }
});

// Set and process and form's hx-post attribute.
function setFormHXPostAttribute(formName, endpoint) {
  const form = document.getElementById(formName);

  if (form && endpoint) {
    form.setAttribute('hx-post', endpoint);
    htmx.process(form);
  }
}