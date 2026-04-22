document.body.addEventListener('htmx:configRequest', (e) => {
  // Ensure the accept type for all HTMX requests is HTML partials.
  e.detail.headers['Accept'] = 'text/html'

  // Ensure that any CSRF token is included in HTMX requests.
  const csrfToken = getCookie('csrf_token');
  if (csrfToken) {
    e.detail.headers['X-CSRF-Token'] = csrfToken;
  }
});

// Initialize and set Notyf config to display toast notifications.
const notyf = new Notyf({
  duration: 5000,
  ripple: false,
});

// Handle errors when we cannot connect to Quarterdeck or the backend.
document.body.addEventListener('htmx:sendError', (e) => {
  console.error("could not load authentication htmx partial");
  e.detail.target.innerHTML = `
    <div class="alert alert-danger" role="alert">
      <div class="alert-icon">
        <i class="far fa-fw fa-times-circle"></i>
      </div>
      <div class="alert-message">
        Authentication unavailable &mdash; please try again later.
      </div>
    </div>
  `;
});

// Ensure that all 500 errors redirect to the error page; otherwise display a toast
// notification with the error message.
document.body.addEventListener('htmx:responseError', (e) => {
  switch (e.detail.xhr.status) {
    case 500:
      window.location.href = '/error';
      break;
    case 501:
      window.location.href = '/not-allowed';
      break;
    default:
      try {
        const error = JSON.parse(e.detail.xhr.responseText);
        if (error?.error) {
          notyf.error("Error: " + error.error);
        } else {
          notyf.error("An unknown error occurred");
        }
      } catch (err) {
        console.error("Failed to parse error response:", err);
        notyf.error("An unknown error occurred");
      }
  }
});

export function getCookie(name) {
  const nameEQ = name + "=";
  const cookies = document.cookie.split(';');

  for (let cookie of cookies) {
    // Remove leading whitespace
    while (cookie.charAt(0) === ' ') {
      cookie = cookie.substring(1);
    }

    // If cookie starts with the desired name, return its value, less the name part
    if (cookie.indexOf(nameEQ) === 0) {
      return cookie.substring(nameEQ.length, cookie.length);
    }
  }

  // Cookie not found
  return null;
}