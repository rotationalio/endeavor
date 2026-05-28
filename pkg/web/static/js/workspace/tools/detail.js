const OAUTH_COMPLETE_ALERT_DISMISS_MS = 5000;

// Hide the OAuth-complete banner, strip ?oauth=complete from the URL and HTMX loader,
// and re-fetch the integration partial.
function dismissOAuthCompleteAlert() {
  const banner = document.getElementById("oauth-complete-alert");
  if (!banner) {
    return;
  }

  setTimeout(() => {
    banner.classList.add("d-none");
    banner.setAttribute("aria-hidden", "true");

    const loader = document.getElementById("integration-detail-loader");
    if (loader) {
      const hxGet = loader.getAttribute("hx-get") || "";
      const integrationURL = hxGet.split("?")[0];
      if (integrationURL) {
        loader.setAttribute("hx-get", integrationURL);
        if (window.htmx) {
          htmx.process(loader);
        }
      }
    }

    try {
      window.history.replaceState(null, "", window.location.pathname);
    } catch (e) {
      // ignore
    }

    if (window.htmx) {
      htmx.trigger(document.body, "integration-updated");
    }
  }, OAUTH_COMPLETE_ALERT_DISMISS_MS);
}

$(document).ready(function () {
  dismissOAuthCompleteAlert();
});
