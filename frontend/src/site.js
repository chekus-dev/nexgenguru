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
  const faqChatForm = document.getElementById("faq-chat-form");
  const faqChatInput = document.getElementById("faq-chat-input");
  const faqChatMessages = document.getElementById("faq-chat-messages");

  if (
    faqChatToggle &&
    faqChatPanel &&
    faqChatClose &&
    faqChatForm &&
    faqChatInput &&
    faqChatMessages
  ) {
    const faqHistoryKey = "nexgen-faq-chat-history";
    const faqOpenKey = "nexgen-faq-chat-open";
    const faqAllowedLinks = new Set([
      "/",
      "/about",
      "/blog",
      "/courses",
      "/apply",
      "/for-schools",
      "/contact",
      "/testimonials",
      "/testimonials#submit"
    ]);
    const faqChatStorageWarning = document.getElementById(
      "faq-chat-storage-warning"
    );
    const faqKnowledge = document.getElementById("faq-chat-knowledge");
    const faqFact = (name) =>
      faqKnowledge
        ?.querySelector(`[data-faq-fact="${name}"]`)
        ?.textContent.trim() || "";
    const faqApproach = Array.from(
      faqKnowledge?.querySelectorAll("[data-faq-approach]") || []
    ).map((item) => item.textContent.trim());
    const faqDelivery = Array.from(
      faqKnowledge?.querySelectorAll("[data-faq-delivery]") || []
    ).map((item) => ({
      title:
        item.querySelector("[data-faq-delivery-title]")?.textContent.trim() ||
        "",
      blurb:
        item.querySelector("[data-faq-delivery-blurb]")?.textContent.trim() ||
        ""
    }));
    const faqSocials = Array.from(
      faqKnowledge?.querySelectorAll("[data-faq-social]") || []
    ).map((item) => ({
      name:
        item.querySelector("[data-faq-social-name]")?.textContent.trim() || "",
      url:
        item.querySelector("[data-faq-social-url]")?.textContent.trim() || ""
    }));
    const faqCourses = Array.from(
      faqKnowledge?.querySelectorAll("[data-faq-course]") || []
    ).map((item) => ({
      title:
        item.querySelector("[data-faq-course-title]")?.textContent.trim() || "",
      description:
        item
          .querySelector("[data-faq-course-description]")
          ?.textContent.trim() || "",
      project:
        item
          .querySelector("[data-faq-course-project]")
          ?.textContent.trim() || "",
      topics: Array.from(
        item.querySelectorAll("[data-faq-course-topic]")
      ).map((topic) => topic.textContent.trim())
    }));
    let faqChatHistory = [];

    if (!faqKnowledge) {
      console.error("FAQ chat knowledge source is missing from the page.");
      showFaqChatStorageWarning(
        "Some assistant information could not be loaded. Refresh the page to try again."
      );
    }

    function showFaqChatStorageWarning(message) {
      if (!faqChatStorageWarning) {
        return;
      }
      faqChatStorageWarning.textContent = message;
      faqChatStorageWarning.classList.toggle("hidden", !message);
    }

    function isValidFaqChatMessage(entry) {
      return (
        entry &&
        typeof entry.text === "string" &&
        entry.text.length <= 5000 &&
        (entry.sender === "user" || entry.sender === "assistant") &&
        (entry.link === undefined ||
          (entry.link &&
            faqAllowedLinks.has(entry.link.href) &&
            typeof entry.link.label === "string" &&
            entry.link.label.length <= 100))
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
          showFaqChatStorageWarning(
            "Some saved chat messages could not be restored."
          );
        }
        return validHistory.slice(-80);
      } catch (error) {
        console.error("Could not restore FAQ chat history:", error);
        showFaqChatStorageWarning(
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
        showFaqChatStorageWarning(
          "This browser could not save the conversation for the next page."
        );
      }
    }

    function setFaqChatOpen(open, focus = true) {
      faqChatPanel.classList.toggle("hidden", !open);
      faqChatPanel.setAttribute("aria-hidden", String(!open));
      faqChatToggle.setAttribute("aria-expanded", String(open));
      faqChatToggle.setAttribute(
        "aria-label",
        open ? "Close FAQ chat" : "Open FAQ chat"
      );
      if (focus) {
        try {
          sessionStorage.setItem(faqOpenKey, String(open));
        } catch (error) {
          console.error("Could not save FAQ chat visibility:", error);
          showFaqChatStorageWarning(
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

    function renderFaqChatMessage(text, sender, link) {
      const row = document.createElement("div");
      row.className = sender === "user" ? "flex justify-end" : "flex items-end gap-2";

      const message = document.createElement("div");
      message.className =
        sender === "user"
          ? "max-w-[85%] rounded-2xl rounded-br-sm bg-indigo-600 px-3.5 py-2.5 leading-5 text-white shadow-sm"
          : "max-w-[88%] rounded-2xl rounded-bl-sm border border-slate-200 bg-white px-3.5 py-3 leading-5 text-slate-700 shadow-sm dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200";

      if (sender !== "user") {
        const avatar = document.createElement("span");
        avatar.className =
          "flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-white ring-1 ring-slate-200 dark:bg-slate-900 dark:ring-slate-700";
        const logo = document.createElement("img");
        logo.src = "/static/logo.png";
        logo.alt = "";
        logo.className = "h-5 w-5 object-contain";
        avatar.appendChild(logo);
        row.appendChild(avatar);
      }

      const content = document.createElement("p");
      content.textContent = text;
      message.appendChild(content);

      if (link) {
        const action = document.createElement("a");
        action.href = link.href;
        action.textContent = link.label;
        action.className =
          "mt-2 inline-flex text-sm font-bold text-indigo-700 underline hover:text-indigo-900 dark:text-indigo-300 dark:hover:text-indigo-200";
        message.appendChild(action);
      }

      row.appendChild(message);
      faqChatMessages.appendChild(row);
      faqChatMessages.scrollTop = faqChatMessages.scrollHeight;
    }

    faqChatHistory = loadFaqChatHistory();
    faqChatHistory.forEach(({ text, sender, link }) => {
      renderFaqChatMessage(text, sender, link);
    });

    let restoreFaqChatOpen = false;
    try {
      restoreFaqChatOpen = sessionStorage.getItem(faqOpenKey) === "true";
    } catch (error) {
      console.error("Could not restore FAQ chat visibility:", error);
      showFaqChatStorageWarning(
        "This browser could not restore whether the chat was open."
      );
    }
    setFaqChatOpen(restoreFaqChatOpen, false);

    function appendFaqChatMessage(text, sender, link) {
      const message = link ? { text, sender, link } : { text, sender };
      faqChatHistory.push(message);
      faqChatHistory = faqChatHistory.slice(-80);
      renderFaqChatMessage(message.text, message.sender, message.link);
      saveFaqChatHistory();
    }

    function getFaqAnswer(question) {
      const normalized = question
        .toLowerCase()
        .replace(/[^a-z0-9\s]/g, " ")
        .replace(/\s+/g, " ")
        .trim();

      if (!faqKnowledge) {
        return {
          text: "I couldn't load the latest site information. You can browse our courses or contact the NexGen Guru team for help.",
          link: { href: "/courses", label: "Browse courses" }
        };
      }

      if (/^(hi|hello|hey|good morning|good afternoon|good evening)\b/.test(normalized)) {
        return {
          text: `Hello! I can help with ${faqCourses.length} courses, school programs, applications, fees, and contact details.`,
          link: { href: "/courses", label: "Explore the courses" }
        };
      }

      if (/\b(vision)\b/.test(normalized)) {
        return {
          text: faqFact("vision"),
          link: { href: "/about", label: "About NexGen Guru" }
        };
      }
      if (/\b(mission)\b/.test(normalized)) {
        return {
          text: faqFact("mission"),
          link: { href: "/about", label: "About NexGen Guru" }
        };
      }
      if (/\b(tagline|slogan)\b/.test(normalized)) {
        return {
          text: `${faqFact("company")}'s tagline is "${faqFact("tagline")}" and its slogan is "${faqFact("slogan")}".`,
          link: { href: "/about", label: "About NexGen Guru" }
        };
      }
      if (
        /\b(who are you|who is nexgen|about nexgen|about the company|what does nexgen do|what is nexgen)\b/.test(
          normalized
        )
      ) {
        return {
          text: `${faqFact("company")}: ${faqFact("overview")}`,
          link: { href: "/about", label: "Learn about our mission" }
        };
      }
      if (/\b(testimonial|testimonials|review|reviews|feedback)\b/.test(normalized)) {
        if (/\b(share|submit|leave|write|give)\b/.test(normalized)) {
          return {
            text: "Learners can share feedback about a completed course using the testimonial form.",
            link: { href: "/testimonials#submit", label: "Share your experience" }
          };
        }
        return {
          text: "Read published learner stories on the testimonials page. If no stories are currently published, you can still submit your own experience.",
          link: { href: "/testimonials", label: "View testimonials" }
        };
      }
      if (/\b(blog|blogs|article|articles)\b/.test(normalized)) {
        return {
          text: "The NexGen journal shares practical insights on AI, digital creativity, and skills for creative work.",
          link: { href: "/blog", label: "Browse the journal" }
        };
      }
      if (/\b(newsletter|subscribe|subscription|updates)\b/.test(normalized)) {
        return {
          text: "You can sign up for course updates and tech tips with the newsletter form in the page footer.",
          link: { href: "/", label: "Go to the home page" }
        };
      }
      if (/\b(social media|instagram|facebook|tiktok|linkedin|youtube)\b/.test(normalized)) {
        return {
          text: `Follow NexGen Guru on ${faqSocials
            .map((social) => social.name)
            .join(", ")}. The contact page has the links to each account.`,
          link: { href: "/contact", label: "View social links" }
        };
      }
      if (/\b(school|schools|partnership|club)\b/.test(normalized)) {
        const delivery = faqDelivery
          .map((option) => `${option.title}: ${option.blurb}`)
          .join(" ");
        return {
          text: `We work with schools on practical programs in AI, creativity, and digital technology. Delivery options include: ${delivery}`,
          link: { href: "/for-schools", label: "Explore school programs" }
        };
      }
      if (/\b(online|remote|from home)\b/.test(normalized)) {
        const onlineOption = faqDelivery.find((option) =>
          option.title.toLowerCase().includes("online")
        );
        return {
          text: onlineOption
            ? `${onlineOption.title} is listed as a delivery option: ${onlineOption.blurb} Contact the team to confirm availability for a specific course.`
            : "Contact the team to confirm online availability for a specific course.",
          link: { href: "/contact", label: "Ask about online learning" }
        };
      }
      if (/\b(how much|fee|fees|price|pricing|cost|payment|tuition)\b/.test(normalized)) {
        return {
          text: `Course prices are not listed on the site (${faqFact("price-label")}). Contact the team for current fees and availability.`,
          link: { href: "/contact", label: "Ask about fees" }
        };
      }
      if (/\b(apply|application|enroll|enrol|register|registration|requirement|requirements|document|documents|sign up)\b/.test(normalized)) {
        return {
          text: "The application starts an enquiry, not a confirmed place or payment. You’ll need your name, email, phone number, age, city or area, course of interest, and a JPG or PNG profile picture up to 2 MB. The team will follow up about availability and next steps.",
          link: { href: "/apply", label: "Start an application" }
        };
      }
      if (/\b(age|eligibility|eligible|minimum age|maximum age)\b/.test(normalized)) {
        return {
          text: "The application form asks for your age, but the site does not publish an eligibility age range. Contact the team to check the requirements for a specific course.",
          link: { href: "/contact", label: "Ask about eligibility" }
        };
      }
      if (/\b(duration|length|schedule|timetable|class time|start date|opening hours|business hours|availability|when can i start|when does)\b/.test(normalized)) {
        return {
          text: "Course durations, start dates, and class schedules are not published on the site. Contact the team for current availability and timing.",
          link: { href: "/contact", label: "Ask about schedules" }
        };
      }
      if (/\b(address|location|located|office|visit|makurdi|where are you|where is nexgen)\b/.test(normalized)) {
        return {
          text: `${faqFact("company")} is based at ${faqFact("address")}.`,
          link: { href: "/contact", label: "View contact information" }
        };
      }
      if (/\b(contact|email|call|phone|whatsapp|message|talk|reach)\b/.test(normalized)) {
        return {
          text: `You can contact the team at ${faqFact("phone")} or ${faqFact("email")}, or use the contact form and WhatsApp link on the contact page.`,
          link: { href: "/contact", label: "Contact the team" }
        };
      }
      if (/\b(chat history|conversation|store my chat|save my chat|privacy)\b/.test(normalized)) {
        return {
          text: "The FAQ conversation is stored only in this browser tab so it can continue as you move between pages. It is not sent to NexGen Guru and is cleared when you close the tab."
        };
      }

      const stopWords = new Set([
        "a", "about", "and", "can", "class", "classes", "course", "courses",
        "details", "do", "does", "for", "give", "how", "i", "in", "include",
        "learn", "learning", "me", "more", "of", "offer", "offers", "please",
        "program", "programs", "programme", "programmes", "tell", "the", "to",
        "track", "tracks", "what", "which", "with", "you", "your"
      ]);
      const terms = normalized
        .split(" ")
        .filter((term) => (term.length > 2 || term === "ai") && !stopWords.has(term));
      const courseMatches = faqCourses
        .map((course) => {
          const titleWords = new Set(
            course.title.toLowerCase().replace(/[^a-z0-9\s]/g, " ").split(/\s+/)
          );
          const contentWords = new Set(
            `${course.description} ${course.project} ${course.topics.join(" ")}`
              .toLowerCase()
              .replace(/[^a-z0-9\s]/g, " ")
              .split(/\s+/)
          );
          const score = terms.reduce((total, term) => {
            if (titleWords.has(term)) {
              return total + 4;
            }
            return total + ([...contentWords].some((word) =>
              word === term || word.startsWith(term) || term.startsWith(word)
            ) ? 1 : 0);
          }, 0);
          return { course, score };
        })
        .filter((match) => match.score > 0)
        .sort((a, b) => b.score - a.score);
      if (courseMatches.length > 0) {
        const bestScore = courseMatches[0].score;
        const bestMatches = courseMatches.filter(
          (match) => match.score === bestScore
        );
        if (bestMatches.length > 1) {
          return {
            text: `These courses may match: ${bestMatches
              .map((match) => match.course.title)
              .join("; ")}. Tell me which one you mean for its topics and project.`,
            link: { href: "/courses", label: "Compare all courses" }
          };
        }
        const course = bestMatches[0].course;
        return {
          text: `${course.title}: ${course.description} Topics include ${course.topics.join("; ")}. Sample project: ${course.project}`,
          link: { href: "/courses", label: "View the course catalogue" }
        };
      }

      if (/\b(course|courses|class|classes|training|program|programme)\b/.test(normalized)) {
        return {
          text: `There are ${faqCourses.length} practical courses: ${faqCourses
            .map((course) => course.title)
            .join("; ")}.`,
          link: { href: "/courses", label: "Browse courses" }
        };
      }
      if (/\b(curriculum|skills|subjects|topics|teach|teaching|learn)\b/.test(normalized)) {
        const courseSummaries = faqCourses
          .map(
            (course) =>
              `${course.title}: ${course.topics.join(", ")}`
          )
          .join(" | ");
        return {
          text: `Across our ${faqCourses.length} courses, learners can study: ${courseSummaries}`,
          link: { href: "/courses", label: "See course descriptions and projects" }
        };
      }
      if (/\b(certificate|certification|portfolio|project based|practical|hands on|approach)\b/.test(normalized)) {
        return {
          text: `Our approach: ${faqApproach.join(", ")}. The courses are built around guided practice and projects.`,
          link: { href: "/about", label: "See how we teach" }
        };
      }
      return {
        text: `I couldn't find that detail in the published site information. I can help with ${faqCourses.length} courses, school delivery options, applications, fees, learning approach, testimonials, and contact details.`,
        link: { href: "/contact", label: "Ask our team" }
      };
    }

    function submitFaqQuestion(question) {
      const trimmedQuestion = question.trim();
      if (!trimmedQuestion) {
        return;
      }
      appendFaqChatMessage(trimmedQuestion, "user");
      const answer = getFaqAnswer(trimmedQuestion);
      appendFaqChatMessage(answer.text, "assistant", answer.link);
    }

    faqChatToggle.addEventListener("click", () => {
      setFaqChatOpen(faqChatToggle.getAttribute("aria-expanded") !== "true");
    });
    faqChatClose.addEventListener("click", () => setFaqChatOpen(false));
    faqChatForm.addEventListener("submit", (event) => {
      event.preventDefault();
      submitFaqQuestion(faqChatInput.value);
      faqChatInput.value = "";
      faqChatInput.focus();
    });
    faqChatPanel.querySelectorAll("[data-faq-question]").forEach((button) => {
      button.addEventListener("click", () => {
        submitFaqQuestion(button.dataset.faqQuestion);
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
