window.NexGenChatFormatting = (() => {
  function appendInlineFormatting(element, text) {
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

  function renderText(container, text) {
    const lines = text.replace(/\r\n?/g, "\n").split("\n");
    let paragraphLines = [];
    let list = null;

    function flushParagraph() {
      if (paragraphLines.length === 0) {
        return;
      }
      const paragraph = document.createElement("p");
      paragraph.className = "my-2 first:mt-0 last:mb-0";
      appendInlineFormatting(paragraph, paragraphLines.join(" "));
      container.appendChild(paragraph);
      paragraphLines = [];
    }

    function flushList() {
      list = null;
    }

    lines.forEach((line) => {
      const heading = line.match(/^\s{0,3}(#{1,4})\s+(.+?)\s*#*\s*$/);
      const orderedItem = line.match(/^\s*\d+[.)]\s+(.+)$/);
      const unorderedItem = line.match(/^\s*[-*+]\s+(.+)$/);
      const item = orderedItem || unorderedItem;

      if (heading) {
        flushParagraph();
        flushList();
        const element = document.createElement(`h${Math.min(heading[1].length + 1, 6)}`);
        element.className = "mb-1 mt-3 first:mt-0 text-sm font-bold text-slate-900 dark:text-white";
        appendInlineFormatting(element, heading[2]);
        container.appendChild(element);
        return;
      }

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
        appendInlineFormatting(listItem, item[1]);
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

  return { renderText };
})();
