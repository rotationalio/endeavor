import { addValidationMethods } from "./main.js";

$(document).ready(function () {
  const $runForm = $("#createRunForm");
  const $modelSelect = $runForm.find("[data-run-param='models']");
  const $templateSelect = $runForm.find("[data-run-param='templates']");

  // TODO: Create a reusable validation function.
  $runForm.validate({
    errorElement: "span",
    errorClass: "invalid-feedback",
    highlight: function (element) {
      $(element).addClass("is-invalid");
    },
    unhighlight: function (element) {
      $(element).removeClass("is-invalid");
    },
    errorPlacement: function (error, element) {
      error.addClass("text-danger");
      if (element.hasClass("select2")) {
        error.insertAfter(element.next(".select2-container"));
      } else if (element.attr("type") === "radio") {
        error.insertAfter(element.closest("fieldset"));
      } else {
        error.insertAfter(element);
      }
    },
  });

  // TODO: Create a reusable select2 initialization function.
  const select2Options = {
    theme: "bootstrap-5",
    width: "100%",
    multiple: true,
    placeholder: $(this).data("placeholder"),
    dropdownParent: $("body"), // Append dropdown to the body to avoid overflow and layout shifting issues.
    tags: true,
  };
  const taskID = $("#createRunModal").data("taskid");

  const fetchOptions = {
    method: "GET",
    headers: {
      "Content-Type": "application/json",
    },
  };

  // Fetch the model and template data to populate the select element options.
  // Since we only need the data, using fetch is preferred over htmx.
  async function fetchModalOptions() {
    try {
      const [modelsResponse, templatesResponse] = await Promise.all([
        fetch("/v1/models", fetchOptions),
        fetch(`/v1/tasks/${taskID}/prompts`, fetchOptions),
      ]);

      const [models, templates] = await Promise.all([
        modelsResponse.json(),
        templatesResponse.json(),
      ]);

      // Populate the model select.
      const modelData = models?.models?.map((model) => ({
        id: model.id,
        text: model.name,
      }));

      if (modelData && modelData.length > 0) {
        $modelSelect.select2({
          ...select2Options,
          data: modelData,
        });
      }

      // Populate the template select.
      const templateData = templates?.prompt_templates?.map((template) => ({
        id: template.id,
        text: template.name,
      }));

      if (templateData && templateData.length > 0) {
        $templateSelect.select2({
          ...select2Options,
          data: templateData,
        });
      }
    } catch (error) {
      console.error("Error fetching models or templates", error);
    }
  }

  $("#createRunModal").on("show.bs.modal", function () {
    fetchModalOptions();
  });

  // TODO: Display error if user selects multiple options for each parameter. 
  // Ex. if user selects multiple models, they may only select one template.
});
