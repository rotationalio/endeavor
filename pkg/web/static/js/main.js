document.body.addEventListener('htmx:configRequest', (e) => {
  e.detail.headers["Accept"] = "text/html";
});


document.body.addEventListener('htmx:responseError', (e) => {
  const error = JSON.parse(e.detail.xhr.responseText);
  const notyf = new Notyf({
    duration: 5000,
    ripple: false,
  });

  notyf.error(error?.message)
})