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

  const faqChatToggle = document.getElementById("faq-chat-toggle");
  const faqChatPanel = document.getElementById("faq-chat-panel");
  const faqChatClose = document.getElementById("faq-chat-close");
  const faqChatNew = document.getElementById("faq-chat-new");
  const faqChatBackdrop = document.getElementById("faq-chat-backdrop");
  const faqChatForm = document.getElementById("faq-chat-form");
  const faqChatInput = document.getElementById("faq-chat-input");
  const faqChatMessages = document.getElementById("faq-chat-messages");
  const faqChatWelcome = document.getElementById("faq-chat-welcome");
  const faqChatSuggestions = document.getElementById("faq-chat-suggestions");

  if (
    faqChatToggle &&
    faqChatPanel &&
    faqChatClose &&
    faqChatNew &&
    faqChatBackdrop &&
    faqChatForm &&
    faqChatInput &&
    faqChatMessages &&
    faqChatWelcome &&
    faqChatSuggestions
  ) {
    const faqHistoryKey = "nexgen-faq-chat-history";
    const faqOpenKey = "nexgen-faq-chat-open";
    const faqChatStatus = document.getElementById("faq-chat-status");
    let faqChatHistory = [];

    function showFaqChatStatus(message) {
      if (!faqChatStatus) {
        return;
      }
      faqChatStatus.textContent = message;
      faqChatStatus.classList.toggle("hidden", !message);
    }

    function isValidFaqChatMessage(entry) {
      return (
        entry &&
        typeof entry.text === "string" &&
        entry.text.length <= 5000 &&
        (entry.sender === "user" || entry.sender === "assistant")
      );
    }

    function loadFaqChatHistory() {
      try {
        const savedHistory = sessionStorage.getItem(faqHistoryKey);
        if (!savedHistory) {
          return [];
        }

        const parsedHistory = JSON.parse(savedHistory);
        if (!Array.isArray(parsedHistory)) {
          throw new TypeError("Saved FAQ chat history is not a list.");
        }
        const validHistory = parsedHistory.filter(isValidFaqChatMessage);
        if (validHistory.length !== parsedHistory.length) {
          showFaqChatStatus(
            "Some saved chat messages could not be restored."
          );
        }
        return validHistory
          .slice(-80)
          .map(({ text, sender }) => ({ text, sender }));
      } catch (error) {
        console.error("Could not restore FAQ chat history:", error);
        showFaqChatStatus(
          "The saved conversation could not be restored."
        );
        return [];
      }
    }

    function saveFaqChatHistory() {
      try {
        sessionStorage.setItem(faqHistoryKey, JSON.stringify(faqChatHistory));
      } catch (error) {
        console.error("Could not save FAQ chat history:", error);
        showFaqChatStatus(
          "This browser could not save the conversation for the next page."
        );
      }
    }

    function setFaqChatOpen(open, focus = true) {
      faqChatPanel.classList.toggle("hidden", !open);
      faqChatPanel.classList.toggle("flex", open);
      faqChatPanel.setAttribute("aria-hidden", String(!open));
      faqChatToggle.setAttribute("aria-expanded", String(open));
      faqChatToggle.setAttribute(
        "aria-label",
        open ? "Close NexGen Guru assistant" : "Open NexGen Guru assistant"
      );
      faqChatBackdrop.classList.toggle("hidden", !open);
      faqChatBackdrop.setAttribute("aria-hidden", String(!open));
      if (focus) {
        try {
          sessionStorage.setItem(faqOpenKey, String(open));
        } catch (error) {
          console.error("Could not save FAQ chat visibility:", error);
          showFaqChatStatus(
            "This browser could not remember whether the chat was open."
          );
        }
      }
      if (focus) {
        if (open) {
          faqChatInput.focus();
        } else {
          faqChatToggle.focus();
        }
      }
    }

    function appendFaqChatInlineFormatting(element, text) {
      const formatting = /\*\*([^*\n]+)\*\*|`([^`\n]+)`|\*([^*\n]+)\*/g;
      let position = 0;
      let match;

      while ((match = formatting.exec(text)) !== null) {
        element.appendChild(
          document.createTextNode(text.slice(position, match.index))
        );
        const formatted = document.createElement(
          match[1] ? "strong" : match[2] ? "code" : "em"
        );
        formatted.textContent = match[1] || match[2] || match[3];
        if (match[2]) {
          formatted.className =
            "rounded bg-slate-100 px-1 font-mono text-[0.9em] dark:bg-slate-800";
        }
        element.appendChild(formatted);
        position = formatting.lastIndex;
      }

      element.appendChild(document.createTextNode(text.slice(position)));
    }

    function renderFaqChatText(container, text) {
      const lines = text.replace(/\r\n?/g, "\n").split("\n");
      let paragraphLines = [];
      let list = null;

      function flushParagraph() {
        if (paragraphLines.length === 0) {
          return;
        }
        const paragraph = document.createElement("p");
        paragraph.className = "my-2 first:mt-0 last:mb-0";
        appendFaqChatInlineFormatting(paragraph, paragraphLines.join(" "));
        container.appendChild(paragraph);
        paragraphLines = [];
      }

      function flushList() {
        list = null;
      }

      lines.forEach((line) => {
        const orderedItem = line.match(/^\s*\d+\.\s+(.+)$/);
        const unorderedItem = line.match(/^\s*[-*]\s+(.+)$/);
        const item = orderedItem || unorderedItem;

        if (item) {
          flushParagraph();
          const tagName = orderedItem ? "ol" : "ul";
          if (!list || list.tagName.toLowerCase() !== tagName) {
            list = document.createElement(tagName);
            list.className = orderedItem
              ? "my-2 list-decimal space-y-1 pl-6 first:mt-0 last:mb-0"
              : "my-2 list-disc space-y-1 pl-6 first:mt-0 last:mb-0";
            container.appendChild(list);
          }
          const listItem = document.createElement("li");
          appendFaqChatInlineFormatting(listItem, item[1]);
          list.appendChild(listItem);
          return;
        }

        flushList();
        if (line.trim() === "") {
          flushParagraph();
        } else {
          paragraphLines.push(line.trim());
        }
      });

      flushList();
      flushParagraph();
    }

    function renderFaqChatMessage(text, sender) {
      const row = document.createElement("div");
      row.dataset.chatEntry = "true";
      row.className =
        sender === "user"
          ? "flex justify-end"
          : "flex items-start gap-3";

      const message = document.createElement("div");
      message.className =
        sender === "user"
          ? "max-w-[88%] whitespace-pre-line rounded-2xl rounded-br-md bg-indigo-50 px-4 py-3 leading-6 text-slate-800 dark:bg-indigo-950/60 dark:text-slate-100"
          : "max-w-[90%] break-words py-1 leading-6 text-slate-700 dark:text-slate-200";

      if (sender !== "user") {
        const avatar = document.createElement("span");
        avatar.className =
          "flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-indigo-50 ring-1 ring-indigo-100 dark:bg-indigo-950 dark:ring-indigo-900";
        const logo = document.createElement("img");
        logo.src = "/static/logo.png";
        logo.alt = "";
        logo.className = "h-5 w-5 object-contain";
        avatar.appendChild(logo);
        row.appendChild(avatar);
      }

      const content = document.createElement(sender === "user" ? "p" : "div");
      if (sender === "user") {
        content.textContent = text;
      } else {
        renderFaqChatText(content, text);
      }
      message.appendChild(content);

      row.appendChild(message);
      faqChatMessages.appendChild(row);
      faqChatMessages.scrollTop = faqChatMessages.scrollHeight;
    }

    function updateFaqChatEmptyState() {
      const isEmpty = faqChatHistory.length === 0;
      faqChatWelcome.classList.toggle("hidden", !isEmpty);
      faqChatSuggestions.classList.toggle("hidden", !isEmpty);
    }

    faqChatHistory = loadFaqChatHistory();
    faqChatHistory.forEach(({ text, sender }) => {
      renderFaqChatMessage(text, sender);
    });
    updateFaqChatEmptyState();

    let restoreFaqChatOpen = false;
    try {
      restoreFaqChatOpen = sessionStorage.getItem(faqOpenKey) === "true";
    } catch (error) {
      console.error("Could not restore FAQ chat visibility:", error);
      showFaqChatStatus(
        "This browser could not restore whether the chat was open."
      );
    }
    setFaqChatOpen(restoreFaqChatOpen, false);

    function appendFaqChatMessage(text, sender) {
      const message = { text, sender };
      faqChatHistory.push(message);
      faqChatHistory = faqChatHistory.slice(-80);
      renderFaqChatMessage(message.text, message.sender);
      updateFaqChatEmptyState();
      saveFaqChatHistory();
    }

    let isSendingChatMessage = false;

    function setChatSending(sending) {
      isSendingChatMessage = sending;
      faqChatInput.disabled = sending;
      faqChatForm.querySelector('button[type="submit"]').disabled = sending;
      faqChatNew.disabled = sending;
      faqChatPanel.querySelectorAll("[data-faq-question]").forEach((button) => {
        button.disabled = sending;
      });
      if (sending) {
        const indicator = document.createElement("div");
        indicator.id = "faq-chat-thinking";
        indicator.className = "flex items-center gap-3 py-1 text-sm text-slate-500 dark:text-slate-400";
        indicator.setAttribute("role", "status");
        const label = document.createElement("span");
        label.textContent = "Assistant is thinking";
        const dots = document.createElement("span");
        dots.className = "animate-pulse tracking-[0.2em]";
        dots.textContent = "...";
        indicator.append(label, dots);
        faqChatMessages.appendChild(indicator);
        faqChatMessages.scrollTop = faqChatMessages.scrollHeight;
      } else {
        faqChatMessages.querySelector("#faq-chat-thinking")?.remove();
      }
    }

    async function submitFaqQuestion(question) {
      const trimmedQuestion = question.trim();
      if (!trimmedQuestion || isSendingChatMessage) {
        return;
      }

      showFaqChatStatus("");
      appendFaqChatMessage(trimmedQuestion, "user");
      const messages = faqChatHistory
        .slice(-12)
        .map(({ text, sender }) => ({ text, sender }));
      const latestMessage = messages.pop();
      while (messages[messages.length - 1]?.sender === "user") {
        messages.pop();
      }
      messages.push(latestMessage);
      while (messages[0]?.sender === "assistant") {
        messages.shift();
      }

      const controller = new AbortController();
      const timeout = window.setTimeout(() => controller.abort(), 35000);
      setChatSending(true);
      try {
        const response = await fetch("/api/chat", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ messages }),
          signal: controller.signal
        });
        const data = await response.json().catch(() => null);
        if (!response.ok) {
          throw new Error(
            data?.error || "The assistant could not reply. Please try again."
          );
        }
        if (typeof data?.reply !== "string" || !data.reply.trim()) {
          throw new Error("The assistant returned an empty reply. Please try again.");
        }
        appendFaqChatMessage(data.reply.trim(), "assistant");
        showFaqChatStatus("");
      } catch (error) {
        console.error("Chat request failed:", error);
        showFaqChatStatus(
          error.name === "AbortError"
            ? "The assistant took too long to respond. Please try again."
            : error instanceof TypeError
              ? "Could not connect to the assistant. Please check your connection and try again."
              : error.message || "The assistant could not reply. Please try again."
        );
      } finally {
        window.clearTimeout(timeout);
        setChatSending(false);
        faqChatInput.focus();
      }
    }

    faqChatToggle.addEventListener("click", () => {
      setFaqChatOpen(faqChatToggle.getAttribute("aria-expanded") !== "true");
    });
    faqChatClose.addEventListener("click", () => setFaqChatOpen(false));
    faqChatBackdrop.addEventListener("click", () => setFaqChatOpen(false));
    faqChatNew.addEventListener("click", () => {
      faqChatHistory = [];
      faqChatMessages.querySelectorAll("[data-chat-entry]").forEach((entry) => {
        entry.remove();
      });
      showFaqChatStatus("");
      updateFaqChatEmptyState();
      saveFaqChatHistory();
      faqChatInput.focus();
    });
    faqChatForm.addEventListener("submit", (event) => {
      event.preventDefault();
      const question = faqChatInput.value;
      faqChatInput.value = "";
      faqChatInput.style.height = "auto";
      void submitFaqQuestion(question);
    });
    faqChatInput.addEventListener("input", () => {
      faqChatInput.style.height = "auto";
      faqChatInput.style.height = `${Math.min(faqChatInput.scrollHeight, 128)}px`;
    });
    faqChatInput.addEventListener("keydown", (event) => {
      if (event.key === "Enter" && !event.shiftKey && !event.isComposing) {
        event.preventDefault();
        faqChatForm.requestSubmit();
      }
    });
    faqChatPanel.querySelectorAll("[data-faq-question]").forEach((button) => {
      button.addEventListener("click", () => {
        void submitFaqQuestion(button.dataset.faqQuestion);
      });
    });
    document.addEventListener("keydown", (event) => {
      if (
        event.key === "Escape" &&
        faqChatToggle.getAttribute("aria-expanded") === "true"
      ) {
        setFaqChatOpen(false);
      }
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
