document.addEventListener("DOMContentLoaded", () => {
  const sidebar = document.getElementById("sidebar");
  const backdrop = document.getElementById("mobile-sidebar-backdrop");
  const toggleButton = document.getElementById("mobile-sidebar-toggle");

  function toggleSidebar() {
    const isOpen = !sidebar.classList.toggle("-translate-x-full");
    backdrop.classList.toggle("hidden");
    toggleButton.setAttribute("aria-expanded", String(isOpen));
  }

  if (sidebar && backdrop && toggleButton) {
    toggleButton.addEventListener("click", toggleSidebar);
    backdrop.addEventListener("click", toggleSidebar);
  }

  const themeToggle = document.getElementById("theme-toggle");
  const themeIconLight = document.getElementById("theme-icon-light");
  const themeIconDark = document.getElementById("theme-icon-dark");

  if (themeToggle && themeIconLight && themeIconDark) {
    const updateThemeIcons = () => {
      const isDark = document.documentElement.classList.contains("dark");
      themeIconLight.classList.toggle("hidden", isDark);
      themeIconDark.classList.toggle("hidden", !isDark);
    };

    updateThemeIcons();
    themeToggle.addEventListener("click", () => {
      document.documentElement.classList.toggle("dark");
      const isDark = document.documentElement.classList.contains("dark");
      localStorage.setItem("theme", isDark ? "dark" : "light");
      updateThemeIcons();
    });
  }

  function setupMenu(buttonId, menuId) {
    const button = document.getElementById(buttonId);
    const menu = document.getElementById(menuId);
    if (!button || !menu) {
      return;
    }

    function closeMenu() {
      menu.classList.add("hidden");
      button.setAttribute("aria-expanded", "false");
    }

    button.addEventListener("click", () => {
      const isExpanded = button.getAttribute("aria-expanded") === "true";
      menu.classList.toggle("hidden", isExpanded);
      button.setAttribute("aria-expanded", String(!isExpanded));
    });

    document.addEventListener("click", (event) => {
      if (!menu.contains(event.target) && !button.contains(event.target)) {
        closeMenu();
      }
    });

    document.addEventListener("keydown", (event) => {
      if (event.key === "Escape" && button.getAttribute("aria-expanded") === "true") {
        closeMenu();
        button.focus();
      }
    });
  }

  setupMenu("admin-profile-menu-button", "admin-profile-menu");

  const currentPath = window.location.pathname;
  document.querySelectorAll(".sidebar-link").forEach((link) => {
    if (link.getAttribute("href") === currentPath) {
      link.classList.add("active");
      link.setAttribute("aria-current", "page");
    }
  });

  document
    .querySelectorAll(".bg-green-50, .bg-red-50, .bg-yellow-50")
    .forEach((alert) => {
      setTimeout(() => {
        alert.style.transition = "opacity 0.5s ease, transform 0.5s ease";
        alert.style.opacity = "0";
        alert.style.transform = "translateY(-10px)";
        setTimeout(() => alert.remove(), 500);
      }, 5000);
    });

  const confirmations = [
    [
      'form[action="/admin/testimonials/toggle"]',
      "Are you sure you want to toggle the visibility of this testimonial?"
    ],
    [
      'form[action="/admin/applications/delete"]',
      "Delete this application? It will be saved in Change History and can be restored."
    ],
    [
      'form[action="/admin/subscribers/delete"]',
      "Delete this newsletter subscriber? It will be saved in Change History and can be restored."
    ],
    [
      'form[action="/admin/messages/delete"]',
      "Remove this message? It will be saved in Change History and can be restored."
    ],
    [
      'form[action="/admin/history/restore"]',
      "Restore this saved version? The current version will also be saved to history."
    ],
    [
      'form[action="/admin/history/delete"]',
      "Permanently remove this history entry? The saved version will no longer be restorable."
    ]
  ];

  confirmations.forEach(([selector, message]) => {
    document.querySelectorAll(selector).forEach((form) => {
      form.addEventListener("submit", (event) => {
        if (!confirm(message)) {
          event.preventDefault();
        }
      });
    });
  });

  async function submitAdminEmailForm(form) {
    const response = await fetch(form.action, {
      method: "POST",
      body: new URLSearchParams(new FormData(form)),
      credentials: "same-origin",
      headers: { Accept: "application/json" }
    });
    if (response.redirected) {
      window.location.assign(response.url);
      throw new Error("Please sign in again.");
    }
    const payload = await response.json().catch(() => ({}));
    if (!response.ok) {
      throw new Error(payload.error || `Request failed (${response.status}).`);
    }
    return payload;
  }

  async function copyTextToClipboard(text) {
    let clipboardError;
    if (navigator.clipboard?.writeText) {
      try {
        await navigator.clipboard.writeText(text);
        return;
      } catch (error) {
        clipboardError = error;
      }
    }

    const textarea = document.createElement("textarea");
    textarea.value = text;
    textarea.setAttribute("readonly", "");
    textarea.style.position = "fixed";
    textarea.style.left = "-9999px";
    document.body.appendChild(textarea);
    textarea.focus();
    textarea.select();
    let copied;
    try {
      copied = document.execCommand("copy");
    } finally {
      textarea.remove();
    }
    if (!copied) {
      throw clipboardError || new Error("The browser could not copy the draft.");
    }
  }

  document.querySelectorAll("form[data-admin-ai-draft]").forEach((form) => {
    const assistant = form.closest("[data-admin-email-assistant]");
    const feedback = assistant?.querySelector("[data-admin-mail-feedback]");
    const button = form.querySelector('button[type="submit"]');
    if (!assistant || !feedback || !button) {
      return;
    }

    form.addEventListener("submit", async (event) => {
      event.preventDefault();
      const originalText = button.textContent;
      button.disabled = true;
      button.textContent = "Generating...";
      feedback.textContent = "Preparing a draft...";
      feedback.className = "mt-2 text-sm text-gray-500";
      try {
        const draft = await submitAdminEmailForm(form);
        const subject = assistant.querySelector("[data-draft-subject]");
        const body = assistant.querySelector("[data-draft-body]");
        if (typeof draft.subject === "string" && subject) {
          subject.value = draft.subject;
        }
        if (typeof draft.body !== "string" || !body) {
          throw new Error("The AI returned an incomplete draft. Please try again.");
        }
        body.value = draft.body;
        feedback.textContent = "Draft ready. Review, edit, and copy it to your email service.";
        feedback.className = "mt-2 text-sm text-emerald-700";
      } catch (error) {
        feedback.textContent = error.message || "Could not generate the draft. Please try again.";
        feedback.className = "mt-2 text-sm text-red-600";
      } finally {
        button.disabled = false;
        button.textContent = originalText;
      }
    });
  });

  document.querySelectorAll("[data-copy-admin-email-draft]").forEach((button) => {
    const assistant = button.closest("[data-admin-email-assistant]");
    const feedback = assistant?.querySelector("[data-admin-mail-feedback]");
    if (!assistant || !feedback) {
      return;
    }

    button.addEventListener("click", async () => {
      const subject = assistant.querySelector("[data-draft-subject]")?.value.trim();
      const body = assistant.querySelector("[data-draft-body]")?.value.trim();
      const draft = [subject ? `Subject: ${subject}` : "", body || ""]
        .filter(Boolean)
        .join("\n\n");
      if (!draft) {
        feedback.textContent = "Write or generate a draft before copying it.";
        feedback.className = "mt-2 text-sm text-red-600";
        return;
      }
      button.disabled = true;
      try {
        await copyTextToClipboard(draft);
        feedback.textContent = "Draft copied. Paste it into your email service to send.";
        feedback.className = "mt-2 text-sm text-emerald-700";
      } catch (error) {
        console.error("Could not copy email draft:", error);
        feedback.textContent = "Could not copy the draft. Select and copy it manually.";
        feedback.className = "mt-2 text-sm text-red-600";
      } finally {
        button.disabled = false;
      }
    });
  });

  document.querySelectorAll("form[data-admin-editor]").forEach((form) => {
    const feedback = form.querySelector("[data-editor-feedback]");
    const undoButton = form.querySelector(".admin-editor-undo");

    if (undoButton && feedback) {
      form.addEventListener("reset", () => {
        feedback.textContent = "Unsaved edits discarded.";
        feedback.className = "mt-3 text-right text-sm text-gray-500";
      });
    }

    form.addEventListener("submit", async (event) => {
      event.preventDefault();
      const submitButton = event.submitter;
      const isDelete =
        submitButton && submitButton.classList.contains("admin-editor-delete");
      if (
        isDelete &&
        !confirm("Delete this testimonial? You can restore it later from Change History.")
      ) {
        return;
      }

      const action =
        submitButton?.getAttribute("formaction") || form.action;
      const method =
        submitButton?.getAttribute("formmethod") || form.method;
      const originalButtonText = submitButton ? submitButton.textContent : "";
      if (submitButton) {
        submitButton.disabled = true;
        submitButton.textContent = isDelete ? "Deleting..." : "Saving...";
      }
      if (feedback) {
        feedback.textContent = isDelete
          ? "Deleting testimonial..."
          : "Saving changes...";
        feedback.className = "mt-3 text-right text-sm text-gray-500";
      }

      try {
        const response = await fetch(action, {
          method,
          body: new URLSearchParams(new FormData(form)),
          credentials: "same-origin",
          headers: { Accept: "application/json" }
        });
        if (response.ok && response.redirected) {
          window.location.assign(response.url);
          return;
        }
        const responseText = await response.text();
        let message = responseText.trim();
        try {
          const payload = JSON.parse(responseText);
          message = payload.error || message;
        } catch {
          // Non-JSON error responses are shown as returned.
        }
        throw new Error(
          message || `${isDelete ? "Delete" : "Save"} failed (${response.status}).`
        );
      } catch (error) {
        if (feedback) {
          feedback.textContent =
            error.message ||
            `Could not ${isDelete ? "delete" : "save"} changes. Please try again.`;
          feedback.className = "mt-3 text-right text-sm text-red-600";
        }
      } finally {
        if (submitButton) {
          submitButton.disabled = false;
          submitButton.textContent = originalButtonText;
        }
      }
    });
  });

  document.querySelectorAll(".stat-card .text-4xl").forEach((counter) => {
    const target = parseInt(counter.textContent, 10);
    if (Number.isNaN(target) || target === 0) {
      return;
    }
    let current = 0;
    const step = Math.ceil(target / 40);
    const interval = setInterval(() => {
      current += step;
      if (current >= target) {
        counter.textContent = target;
        clearInterval(interval);
      } else {
        counter.textContent = current;
      }
    }, 30);
  });

  const adminSearch = document.getElementById("admin-search");
  const searchableItems = Array.from(
    document.querySelectorAll("[data-admin-search-item]")
  );
  const adminMain = document.querySelector("main");
  if (adminSearch && adminMain && searchableItems.length > 0) {
    const noSearchResults = document.createElement("p");
    noSearchResults.className = "hidden mt-6 text-center text-sm text-gray-500";
    noSearchResults.setAttribute("role", "status");
    noSearchResults.textContent = "No matching results on this page.";
    adminMain.appendChild(noSearchResults);

    adminSearch.addEventListener("input", function () {
      const term = this.value.trim().toLocaleLowerCase();
      let visibleCount = 0;
      searchableItems.forEach((item) => {
        const matches = item.textContent.toLocaleLowerCase().includes(term);
        item.classList.toggle("hidden", !matches);
        if (matches) {
          visibleCount++;
        }
      });
      noSearchResults.classList.toggle(
        "hidden",
        term === "" || visibleCount > 0
      );
    });

    adminSearch.addEventListener("keydown", function (event) {
      if (event.key === "Escape") {
        this.value = "";
        this.dispatchEvent(new Event("input"));
      }
    });
  }

  document.querySelectorAll("td").forEach((cell) => {
    const text = cell.textContent.trim();
    if (text.includes("@") && text.includes(".")) {
      cell.style.cursor = "pointer";
      cell.title = "Click to copy";
      cell.addEventListener("click", () => {
        navigator.clipboard.writeText(text).then(() => {
          const original = cell.textContent;
          cell.textContent = "✓ Copied!";
          cell.classList.add("text-green-600", "font-bold");
          setTimeout(() => {
            cell.textContent = original;
            cell.classList.remove("text-green-600", "font-bold");
          }, 1500);
        });
      });
    }
  });

  document.querySelectorAll('button[type="submit"]').forEach((button) => {
    button.addEventListener("click", function () {
      if (this.form && this.form.action.includes("toggle")) {
        this.textContent = "Updating...";
        this.disabled = true;
      }
    });
  });

  const now = new Date();
  const options = { weekday: "long", year: "numeric", month: "long", day: "numeric" };
  document.querySelectorAll(".current-date").forEach((element) => {
    element.textContent = now.toLocaleDateString("en-US", options);
  });

  const adminAssistant = document.querySelector("[data-admin-assistant]");
  const adminAssistantForm = document.getElementById("admin-assistant-form");
  const adminAssistantInput = document.getElementById("admin-assistant-input");
  const adminAssistantMessages = document.getElementById("admin-assistant-messages");
  const adminAssistantStatus = document.getElementById("admin-assistant-status");
  const adminAssistantNew = document.getElementById("admin-assistant-new");
  const adminAssistantRetry = document.getElementById("admin-assistant-retry");
  const adminAssistantWelcome = document.getElementById("admin-assistant-welcome");
  const adminAssistantSend = adminAssistantForm?.querySelector('button[type="submit"]');
  if (
    adminAssistant &&
    adminAssistantForm &&
    adminAssistantSend &&
    adminAssistantInput &&
    adminAssistantMessages &&
    adminAssistantStatus &&
    adminAssistantNew &&
    adminAssistantRetry &&
    adminAssistantWelcome
  ) {
    const history = [];
    const sendButton = adminAssistantSend;
    let isSending = false;

    function renderAssistantMessage(text, sender) {
      const row = document.createElement("div");
      row.dataset.adminAssistantMessage = "true";
      row.className =
        sender === "user"
          ? "ml-auto max-w-[85%] rounded-2xl rounded-br-md bg-indigo-50 p-4 text-sm leading-6 text-slate-800 whitespace-pre-wrap break-words"
          : "max-w-[90%] rounded-2xl border border-gray-200 bg-white p-4 text-sm leading-6 text-gray-800 whitespace-pre-wrap break-words";
      row.setAttribute("aria-label", sender === "user" ? "You" : "Assistant");

      const label = document.createElement("p");
      label.className = "mb-1 text-xs font-bold uppercase tracking-wide text-gray-500";
      label.textContent = sender === "user" ? "You" : "Assistant";
      const content = document.createElement(sender === "user" ? "p" : "div");
      if (sender === "user") {
        content.textContent = text;
      } else {
        window.NexGenChatFormatting.renderText(content, text);
      }
      row.append(label, content);
      if (sender === "assistant") {
        const actions = document.createElement("div");
        actions.className = "mt-3 flex justify-end";
        const copyButton = document.createElement("button");
        copyButton.type = "button";
        copyButton.className =
          "rounded-md px-2 py-1 text-xs font-semibold text-gray-500 transition hover:bg-gray-100 hover:text-indigo-700 focus:outline-none focus:ring-2 focus:ring-indigo-500";
        copyButton.textContent = "Copy reply";
        copyButton.setAttribute("aria-label", "Copy assistant reply");
        copyButton.addEventListener("click", async () => {
          if (!navigator.clipboard?.writeText) {
            setAssistantStatus("Clipboard access is unavailable in this browser.", true);
            return;
          }
          try {
            await navigator.clipboard.writeText(text);
            copyButton.textContent = "Copied";
            setAssistantStatus("Reply copied.");
            window.setTimeout(() => {
              if (copyButton.isConnected) {
                copyButton.textContent = "Copy reply";
              }
            }, 1500);
          } catch (error) {
            console.error("Could not copy assistant reply:", error);
            setAssistantStatus("Could not copy the reply. Please try selecting the text.", true);
          }
        });
        actions.appendChild(copyButton);
        row.appendChild(actions);
      }
      adminAssistantMessages.appendChild(row);
      adminAssistantMessages.scrollTop = adminAssistantMessages.scrollHeight;
    }

    function setAssistantStatus(message, isError = false, canRetry = false) {
      adminAssistantStatus.textContent = message;
      adminAssistantStatus.className = isError
        ? "min-h-5 text-sm text-red-600"
        : "min-h-5 text-sm text-gray-600";
      adminAssistantRetry.classList.toggle("hidden", !canRetry);
      adminAssistantRetry.disabled = isSending;
    }

    adminAssistant.querySelectorAll("[data-admin-assistant-prompt]").forEach((button) => {
      button.addEventListener("click", () => {
        if (isSending) {
          return;
        }
        adminAssistantInput.value = button.dataset.adminAssistantPrompt || "";
        adminAssistantInput.focus();
      });
    });

    function clearAssistantChat() {
      if (isSending) {
        return;
      }
      history.length = 0;
      adminAssistantMessages
        .querySelectorAll("[data-admin-assistant-message]")
        .forEach((message) => message.remove());
      adminAssistantWelcome.classList.remove("hidden");
      adminAssistantInput.value = "";
      setAssistantStatus("");
      adminAssistantInput.focus();
    }

    function getAssistantRequestMessages() {
      const messages = history.slice(-12).map(({ sender, text }) => ({ sender, text }));
      const latestMessage = messages.pop();
      if (!latestMessage || latestMessage.sender !== "user") {
        return [];
      }
      while (messages[messages.length - 1]?.sender === "user") {
        messages.pop();
      }
      messages.push(latestMessage);
      while (messages[0]?.sender === "assistant") {
        messages.shift();
      }
      return messages;
    }

    async function requestAssistantReply() {
      if (isSending) {
        return;
      }
      const messages = getAssistantRequestMessages();
      if (messages.length === 0) {
        setAssistantStatus("Enter a message before asking for a reply.", true);
        return;
      }
      isSending = true;
      adminAssistantInput.disabled = true;
      sendButton.disabled = true;
      adminAssistantNew.disabled = true;
      adminAssistant.querySelectorAll("[data-admin-assistant-prompt]").forEach((button) => {
        button.disabled = true;
      });
      adminAssistantRetry.disabled = true;
      const originalSendLabel = sendButton.textContent;
      sendButton.textContent = "Sending...";
      setAssistantStatus("Assistant is preparing a reply...");

      try {
        const response = await fetch("/admin/assistant/chat", {
          method: "POST",
          credentials: "same-origin",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ messages })
        });
        if (response.redirected) {
          window.location.assign(response.url);
          return;
        }
        const payload = await response.json().catch(() => ({}));
        if (!response.ok) {
          throw new Error(payload.error || `Request failed (${response.status}).`);
        }
        if (typeof payload.reply !== "string" || !payload.reply.trim()) {
          throw new Error("The assistant returned an empty reply. Please try again.");
        }
        history.push({ sender: "assistant", text: payload.reply.trim() });
        if (history.length > 12) {
          history.shift();
        }
        renderAssistantMessage(payload.reply.trim(), "assistant");
        setAssistantStatus("");
      } catch (error) {
        console.error("Admin assistant request failed:", error);
        setAssistantStatus(
          error.message || "Could not reach the assistant. Please try again.",
          true,
          true
        );
      } finally {
        isSending = false;
        adminAssistantInput.disabled = false;
        sendButton.disabled = false;
        adminAssistantNew.disabled = false;
        adminAssistant.querySelectorAll("[data-admin-assistant-prompt]").forEach((button) => {
          button.disabled = false;
        });
        adminAssistantRetry.disabled = false;
        sendButton.textContent = originalSendLabel;
        adminAssistantInput.focus();
      }
    }

    adminAssistantNew.addEventListener("click", clearAssistantChat);
    adminAssistantRetry.addEventListener("click", requestAssistantReply);
    adminAssistantForm.addEventListener("submit", (event) => {
      event.preventDefault();
      const text = adminAssistantInput.value.trim();
      if (!text || isSending) {
        return;
      }
      history.push({ sender: "user", text });
      if (history.length > 12) {
        history.shift();
      }
      adminAssistantWelcome.classList.add("hidden");
      renderAssistantMessage(text, "user");
      adminAssistantInput.value = "";
      setAssistantStatus("");
      requestAssistantReply();
    });
  }

  const passwordInput = document.getElementById("admin-password");
  const togglePassword = document.getElementById("toggle-password");
  const eyeOpen = document.getElementById("eye-open");
  const eyeClosed = document.getElementById("eye-closed");
  if (togglePassword && passwordInput && eyeOpen && eyeClosed) {
    togglePassword.addEventListener("click", function () {
      const isPassword = passwordInput.type === "password";
      passwordInput.type = isPassword ? "text" : "password";
      eyeOpen.classList.toggle("hidden");
      eyeClosed.classList.toggle("hidden");
      this.setAttribute("aria-label", isPassword ? "Hide password" : "Show password");
    });
  }
});
