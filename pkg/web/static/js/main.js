document.body.addEventListener('htmx:configRequest', (e) => {
  e.detail.headers["Accept"] = "text/html";
});

/* const notyf = new Notyf({
  duration: 5000,
  ripple: false,
});

document.body.addEventListener('htmx:responseError', (e) => {
  const error = JSON.parse(e.detail.xhr.responseText);
  notyf.error(error?.error)
}) */

/* // Display toast notifications after a successful request
document.body.addEventListener('htmx:afterRequest', (e) => {
  if (e?.detail?.successful) {
    notyf.success(e?.detail?.xhr?.statusText);
  }
}) */