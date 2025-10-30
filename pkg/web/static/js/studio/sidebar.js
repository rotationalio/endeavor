document.addEventListener("DOMContentLoaded", () => {
  const sidebarMarqueeDiv = document.querySelector(
    ".sidebar .sidebar-header .agent-name-marquee"
  );
  if (!sidebarMarqueeDiv) return;

  const staticAgentEl = sidebarMarqueeDiv.querySelector(".agent-name-static");
  const scrollAgentEl = sidebarMarqueeDiv.querySelector(".agent-name-scroll");
  if (!staticAgentEl || !scrollAgentEl) return;

  // The updateMarquee function sets the scroll distance and duration of the marquee animation
  // for an agent name whose name exceeds the marquee viewport width of 20ch. 20ch has been set as the
  // maximum viewport width to prevent the agent name from appearing longer than the Back to Workspace link.
  const updateMarquee = () => {
    // Calculate the scroll distance by subtracting the width of the sidebar from the width of the agent name.
    const scrollDistance = Math.max(
      0,
      staticAgentEl.scrollWidth - sidebarMarqueeDiv.clientWidth
    );

    // Calculate the duration of the marquee animation.
    const pxPerSecond = 40;
    const basePause = 2;
    const duration = (scrollDistance > 0 ? scrollDistance / pxPerSecond : 0) + basePause;

    // Set the scroll distance for the marquee animation.
    sidebarMarqueeDiv.style.setProperty("--scroll-distance", scrollDistance + "px");

    // Set the duration for the marquee animation.
    sidebarMarqueeDiv.style.setProperty(
      "--marquee-duration",
      Math.max(2, duration) + "s"
    );
    sidebarMarqueeDiv.classList.toggle("can-scroll", scrollDistance > 0);
  };

  // Update the marquee animation when the page is loaded and when the window is resized.
  updateMarquee();
  window.addEventListener("resize", updateMarquee);

  // The triggerMarquee function is called when the mouse enters or leaves the sidebar.
  // It adds or removes the is-scrolling class to the sidebar marquee div, which triggers the marquee animation.
  // The timeout is used to delay removal of the is-scrolling class to prevent the marquee animation from
  // being triggered too quickly.
  let timeout;
  const triggerMarquee = () => {
    if (!sidebarMarqueeDiv.classList.contains("can-scroll")) return;
    
    sidebarMarqueeDiv.classList.add("is-scrolling");
    clearTimeout(timeout);
    
    const marqueeDurationMs =
      parseFloat(
        getComputedStyle(sidebarMarqueeDiv).getPropertyValue("--marquee-duration")
      ) * 1000;
    
      timeout = setTimeout(
      () => sidebarMarqueeDiv.classList.remove("is-scrolling"),
      marqueeDurationMs + 50
    );
  };

  // Start the marquee animation every 8 seconds.
  let marqueeInterval = setInterval(triggerMarquee, 8000);

  // Add the is-scrolling class to the sidebar marquee div when the mouse enters the element.
  sidebarMarqueeDiv.addEventListener("mouseenter", () => {
    clearInterval(marqueeInterval);
    sidebarMarqueeDiv.classList.add("is-scrolling");
  });

  // Remove the is-scrolling class from the sidebar marquee div when the mouse leaves the element.
  sidebarMarqueeDiv.addEventListener("mouseleave", () => {
    sidebarMarqueeDiv.classList.remove("is-scrolling");
    marqueeInterval = setInterval(triggerMarquee, 8000);
  });
});
