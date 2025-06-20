$(document).ready(function () {
  // TODO: Create a reusable select2 initialization function.
  const select2Options = {
      theme: "bootstrap-5",
      width: "100%",
      placeholder: $(this).data("placeholder"),
      dropdownParent: $("#createRunForm"), // Append dropdown to the form to avoid overflow issues.
    };

  const $runForm = $("#createRunForm");
  const taskID = $("#createRunModal").data("taskid");

  const fetchOptions = {
    method: "GET",
    headers: {
      "Content-Type": "application/json",
    },
  };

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
      const $modelSelect = $runForm.find("[data-run-param='models']");
      console.log("Model select found:", $modelSelect.length);
      console.log("Model select element:", $modelSelect[0]);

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
      const $templateSelect = $runForm.find("[data-run-param='templates']");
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
});
