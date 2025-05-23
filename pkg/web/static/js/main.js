document.body.addEventListener('htmx:configRequest', (e) => {
  e.detail.headers["Accept"] = "text/html";
});