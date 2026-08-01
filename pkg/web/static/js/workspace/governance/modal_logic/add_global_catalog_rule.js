document.body.addEventListener("change", (event) => {
  if (event.target.id !== "governancePolicyType") return;
  if (!event.target.closest("#addGovernancePolicyForm")) return;

  const policySelect = event.target;
  const inputContainer = document.getElementById("ruleInputContainer");
  if (!inputContainer) return;

  if (!policySelect.value) {
    inputContainer.replaceChildren();
    policySelect.removeAttribute("hx-get");
    return;
  }

  policySelect.setAttribute(
    "hx-get",
    `/v2/models/governance/types/${encodeURIComponent(policySelect.value)}`,
  );
  htmx.process(policySelect);
  htmx.trigger(policySelect, "policy-type-change");
});
