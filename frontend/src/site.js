(() => {
  document.querySelectorAll(".image-touch-target").forEach((image) => {
    let touchTimer;
    image.addEventListener(
      "pointerdown",
      (event) => {
        if (event.pointerType !== "touch") {
          return;
        }

        window.clearTimeout(touchTimer);
        image.classList.add("image-touch-active");
        touchTimer = window.setTimeout(() => {
          image.classList.remove("image-touch-active");
        }, 400);
      },
      { passive: true },
    );
  });

  const menuBtn = document.getElementById("mobile-menu-btn");
  const mobileMenu = document.getElementById("mobile-menu");
  const iconOpen = document.getElementById("menu-icon-open");
  const iconClose = document.getElementById("menu-icon-close");

  if (menuBtn && mobileMenu && iconOpen && iconClose) {
    menuBtn.addEventListener("click", () => {
      mobileMenu.classList.toggle("hidden");
      iconOpen.classList.toggle("hidden");
      iconClose.classList.toggle("hidden");
    });

    mobileMenu.querySelectorAll("a").forEach((link) => {
      link.addEventListener("click", () => {
        mobileMenu.classList.add("hidden");
        iconOpen.classList.remove("hidden");
        iconClose.classList.add("hidden");
      });
    });
  }

  const themeToggle = document.getElementById("theme-toggle");
  const themeIconLight = document.getElementById("theme-icon-light");
  const themeIconDark = document.getElementById("theme-icon-dark");

  if (themeToggle && themeIconLight && themeIconDark) {
    if (document.documentElement.classList.contains("dark")) {
      themeIconLight.classList.add("hidden");
      themeIconDark.classList.remove("hidden");
    }

    themeToggle.addEventListener("click", () => {
      document.documentElement.classList.toggle("dark");
      const isDark = document.documentElement.classList.contains("dark");
      localStorage.setItem("theme", isDark ? "dark" : "light");
      themeIconLight.classList.toggle("hidden");
      themeIconDark.classList.toggle("hidden");
    });
  }

  const consentCookieName = "nexgen_cookie_consent";
  const consentBanner = document.getElementById("cookie-consent-banner");
  const consentStatus = document.getElementById("cookie-consent-status");
  const contactMap = document.getElementById("contact-map");
  const mapPlaceholder = document.getElementById("map-consent-placeholder");

  if (!consentBanner || !consentStatus) {
    return;
  }

  function getCookieConsent() {
    const prefix = `${consentCookieName}=`;
    const cookie = document.cookie
      .split(";")
      .map((value) => value.trim())
      .find((value) => value.startsWith(prefix));
    return cookie ? cookie.slice(prefix.length) : "";
  }

  function saveCookieConsent(value) {
    const secure = window.location.protocol === "https:" ? "; Secure" : "";
    document.cookie = `${consentCookieName}=${value}; Max-Age=15552000; Path=/; SameSite=Lax${secure}`;
    return getCookieConsent() === value;
  }

  function loadContactMap() {
    if (!contactMap || !contactMap.dataset.mapSrc) {
      return;
    }
    contactMap.src = contactMap.dataset.mapSrc;
    contactMap.classList.remove("hidden");
    if (mapPlaceholder) {
      mapPlaceholder.hidden = true;
    }
  }

  function chooseCookieConsent(value) {
    const saved = saveCookieConsent(value);
    if (value === "accepted") {
      loadContactMap();
    } else if (contactMap) {
      contactMap.removeAttribute("src");
      contactMap.classList.add("hidden");
      if (mapPlaceholder) {
        mapPlaceholder.hidden = false;
      }
    }
    consentBanner.hidden = saved;
    consentStatus.textContent = saved
      ? ""
      : "Your choice applies for this visit, but your browser did not save it.";
  }

  const existingConsent = getCookieConsent();
  if (existingConsent === "accepted") {
    loadContactMap();
    consentBanner.hidden = true;
  } else if (existingConsent === "rejected") {
    consentBanner.hidden = true;
  }

  document
    .getElementById("accept-optional-content")
    .addEventListener("click", () => chooseCookieConsent("accepted"));
  document
    .getElementById("reject-optional-content")
    .addEventListener("click", () => chooseCookieConsent("rejected"));

  function openCookieSettings() {
    consentStatus.textContent = "";
    consentBanner.hidden = false;
    document.getElementById("accept-optional-content").focus();
  }

  document
    .getElementById("cookie-settings")
    .addEventListener("click", openCookieSettings);
  const mapCookieSettings = document.getElementById("map-cookie-settings");
  if (mapCookieSettings) {
    mapCookieSettings.addEventListener("click", openCookieSettings);
  }
})();
