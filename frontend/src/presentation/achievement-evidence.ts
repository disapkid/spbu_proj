import type { AchievementFields } from "../application/drafts.js";
import { documentExtensions } from "../domain/evidence.js";
import { attachmentField, mountAttachmentField } from "./attachment-field.js";
import { renderDocument } from "./document.js";
import { getElement } from "./dom.js";

export function evidenceFields(key: string): string {
  return `<div class="achievement-evidence">
    <div class="field" id="links-${key}"></div>
    <button type="button" class="pill pill-secondary pill-sm" id="add-link-${key}">
      <span aria-hidden="true">+</span> Добавить ссылку
    </button>
    ${attachmentField(`files-${key}`, "Документы · JPEG, PNG, PDF, DOC или DOCX", documentExtensions.join(","), true)}
    <p class="draft-note">До 10 МиБ на файл и до 25 МиБ на заявку.</p>
  </div>`;
}

export function mountEvidence(
  editor: AchievementFields, index: number, key: string, update: () => void, showToast: (message: string) => void,
): void {
  const item = editor.achievements[index];
  const links = getElement(`links-${key}`, HTMLDivElement);
  const add = getElement(`add-link-${key}`, HTMLButtonElement);

  function renderLinks(): void {
    links.replaceChildren();
    const values = item.links.length ? [...item.links] : [""];
    for (const [position, value] of values.entries()) {
      const label = document.createElement("label");
      label.htmlFor = `link-${key}-${position}`;
      label.textContent = `Ссылка или РК в СЭД «Дело» № ${position + 1}`;
      const row = document.createElement("div");
      row.className = "evidence-link";
      const input = document.createElement("input");
      input.id = label.htmlFor;
      input.placeholder = "https:// или 123-45.6";
      input.value = value;
      input.addEventListener("input", () => {
        values[position] = input.value;
        editor.setLinks(index, values);
        update();
      });
      row.append(input);
      if (values.length > 1) {
        const remove = document.createElement("button");
        remove.type = "button";
        remove.className = "attachment-remove";
        remove.textContent = "Удалить";
        remove.setAttribute("aria-label", `Удалить ссылку № ${position + 1}`);
        remove.onclick = () => {
          values.splice(position, 1);
          editor.setLinks(index, values);
          renderLinks();
          update();
          links.querySelectorAll("input")[Math.min(position, values.length - 1)].focus();
        };
        row.append(remove);
      }
      links.append(label, row);
    }
    add.onclick = () => {
      editor.setLinks(index, [...values, ""]);
      renderLinks();
      update();
      links.querySelectorAll("input")[values.length].focus();
    };
  }

  renderLinks();
  const id = `files-${key}`;
  mountAttachmentField(id, item.files, files => {
    editor.setFiles(index, files);
    update();
  });

  const saved = document.createElement("ul");
  saved.className = "attachment-list";
  getElement(`${id}-list`, HTMLUListElement).before(saved);
  function renderDocuments(): void {
    saved.replaceChildren(...item.documents.map((file, position) => {
      const row = renderDocument(file.name, () => editor.downloadDocument(file.id), showToast);
      const remove = document.createElement("button");
      remove.type = "button";
      remove.className = "attachment-remove";
      remove.textContent = "Удалить";
      remove.setAttribute("aria-label", `Удалить файл ${file.name}`);
      remove.onclick = () => {
        editor.removeDocument(index, position);
        renderDocuments();
        update();
        getElement(`${id}-choose`, HTMLButtonElement).focus();
      };
      row.append(remove);
      return row;
    }));
  }
  renderDocuments();
}
