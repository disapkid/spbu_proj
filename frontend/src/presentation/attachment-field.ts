import { getElement } from "./dom.js";

export function mountAttachmentField() {
  const field = getElement("attachment-field", HTMLFieldSetElement);
  const zone = getElement("document-drop-zone", HTMLDivElement);
  const input = getElement("application-documents", HTMLInputElement);
  const chooseButton = getElement("choose-documents", HTMLButtonElement);
  const list = getElement("attachment-list", HTMLUListElement);

  let files: File[] = [];
  let dragDepth = 0;

  function render(): void {
    list.replaceChildren(...files.map((file, index) => {
      const item = document.createElement("li");
      const name = document.createElement("span");
      name.textContent = file.name;

      const remove = document.createElement("button");
      remove.className = "attachment-remove";
      remove.type = "button";
      remove.textContent = "Удалить";
      remove.setAttribute("aria-label", `Удалить файл ${file.name}`);
      remove.addEventListener("click", () => {
        files.splice(index, 1);
        render();
        chooseButton.focus();
      });

      item.append(name, remove);
      return item;
    }));
  }

  function resetDrag(): void {
    dragDepth = 0;
    zone.classList.remove("is-dragging");
  }

  chooseButton.addEventListener("click", () => input.click());
  input.addEventListener("change", () => {
    if (input.files && !field.disabled) {
      files.push(...input.files);
      render();
    }
    input.value = "";
  });

  zone.addEventListener("dragenter", (event) => {
    if (!event.dataTransfer?.types.includes("Files")) {
      return;
    }
    event.preventDefault();
    if (!field.disabled) {
      dragDepth++;
      zone.classList.add("is-dragging");
    }
  });

  zone.addEventListener("dragover", (event) => {
    if (!event.dataTransfer?.types.includes("Files")) {
      return;
    }
    event.preventDefault();
    event.dataTransfer.dropEffect = field.disabled ? "none" : "copy";
  });

  zone.addEventListener("dragleave", () => {
    dragDepth = Math.max(0, dragDepth - 1);
    if (dragDepth === 0) {
      resetDrag();
    }
  });

  zone.addEventListener("drop", (event) => {
    if (!event.dataTransfer?.types.includes("Files")) {
      return;
    }
    event.preventDefault();
    resetDrag();
    if (!field.disabled) {
      files.push(...event.dataTransfer.files);
      render();
    }
  });

  return {
    getFiles: () => [...files],
    setDisabled(disabled: boolean): void {
      field.disabled = disabled;
      if (disabled) {
        resetDrag();
      }
    },
    clear(): void {
      files = [];
      render();
    },
  };
}
