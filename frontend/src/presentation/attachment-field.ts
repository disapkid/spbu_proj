import { getElement } from "./dom.js";

export function attachmentField(id: string, label: string, accept: string, multiple = false): string {
  const hint = multiple ? "Перетащите файлы сюда" : "Перетащите файл сюда";
  return `<fieldset class="attachment-field" id="${id}">
    <legend id="${id}-label">${label}</legend>
    <div class="drop-zone" id="${id}-zone">
      <p id="${id}-hint">${hint}</p>
      <button class="pill pill-outline pill-sm" id="${id}-choose" type="button" aria-describedby="${id}-hint">
        ${multiple ? "Выбрать файлы" : "Выбрать файл"}
      </button>
      <input id="${id}-input" type="file" aria-labelledby="${id}-label" accept="${accept}" ${multiple ? "multiple" : ""} hidden>
    </div>
    <ul class="attachment-list" id="${id}-list" aria-live="polite"></ul>
  </fieldset>`;
}

export function mountAttachmentField(id: string, initial: readonly File[] = [], onChange?: (files: File[]) => void) {
  const field = getElement(id, HTMLFieldSetElement);
  const zone = getElement(id + "-zone", HTMLDivElement);
  const input = getElement(id + "-input", HTMLInputElement);
  const chooseButton = getElement(id + "-choose", HTMLButtonElement);
  const list = getElement(id + "-list", HTMLUListElement);

  let files = [...initial];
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
        onChange?.([...files]);
        render();
        chooseButton.focus();
      });

      item.append(name, remove);
      return item;
    }));
  }

  function select(selection: FileList): void {
    if (field.disabled || selection.length === 0) return;
    if (input.multiple) files.push(...selection);
    else files = [selection[0]];
    onChange?.([...files]);
    render();
  }

  function resetDrag(): void {
    dragDepth = 0;
    zone.classList.remove("is-dragging");
  }

  render();
  chooseButton.addEventListener("click", () => input.click());
  input.addEventListener("change", () => {
    if (input.files) select(input.files);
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
    select(event.dataTransfer.files);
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
