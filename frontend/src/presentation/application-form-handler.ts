import { InvalidDraftError, type createDraftEditor } from "../application/drafts.js";
import { achievementCategories } from "../domain/achievement-category.js";
import type { DraftAchievement } from "../domain/application.js";
import { mountCategoryPicker } from "./category-picker.js";
import { mountDialog } from "./dialog.js";
import { getElement } from "./dom.js";

export function mountApplicationForm(editor: ReturnType<typeof createDraftEditor>, showToast: (message: string) => void): void {
  const form = getElement("application-form", HTMLFormElement);
  const list = getElement("achievements", HTMLDivElement);
  const count = getElement("achievement-count", HTMLSpanElement);
  const add = getElement("add-achievement", HTMLButtonElement);
  const save = getElement("save-draft", HTMLButtonElement);
  const discard = getElement("discard-draft", HTMLButtonElement);
  const status = getElement("draft-status", HTMLSpanElement);
  const errorMessage = getElement("application-error", HTMLParagraphElement);
  const topbar = getElement("topbar-cta", HTMLButtonElement);
  const removeDialog = mountDialog(getElement("remove-achievement-dialog", HTMLDialogElement));
  const removeMessage = getElement("remove-message", HTMLParagraphElement);
  const confirmRemove = getElement("confirm-remove", HTMLButtonElement);
  const collapsed = new WeakSet<Readonly<DraftAchievement>>();

  function showError(error: unknown): void {
    errorMessage.textContent = error instanceof Error ? error.message : "Не удалось обновить черновик.";
    errorMessage.hidden = false;
  }

  function updateStatus(): void {
    const changed = editor.hasUnsavedChanges;
    errorMessage.hidden = true;
    discard.hidden = !editor.hasSavedDraft;
    const action = editor.hasSavedDraft || changed ? "Продолжить черновик" : "+ Новая заявка";
    if (topbar.textContent !== action) topbar.textContent = action;
    const message = changed ? "Есть несохранённые изменения" : editor.hasSavedDraft ? "Черновик сохранён" : "";
    if (status.textContent !== message) status.textContent = message;
  }

  const openPicker = mountCategoryPicker((category, index) => {
    editor.selectCategory(category, index);
    render();
    updateStatus();
    const position = index ?? editor.achievements.length - 1;
    const section = getElement(`description-section-${position}`, HTMLDetailsElement);
    if (section.open) getElement(`description-${position}`, HTMLTextAreaElement).focus();
    else section.querySelector("summary")!.focus();
  });

  function render(): void {
    count.textContent = String(editor.achievements.length);
    list.replaceChildren();
    editor.achievements.forEach((item, index) => {
      const category = achievementCategories.find(entry => entry.code === item.categoryCode)!;
      const card = document.createElement("fieldset");
      card.className = "achievement";
      card.innerHTML = `
        <legend>Достижение № ${index + 1}</legend>
        <div class="achievement-category">
          <strong></strong>
          <span></span>
        </div>
        <div class="achievement-actions">
          <button type="button" class="pill pill-secondary pill-sm" id="change-${index}" aria-haspopup="dialog">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M15 5l4 4M4 16L17 3a2.83 2.83 0 0 1 4 4L8 20l-5 1z"></path>
            </svg>
            Изменить категорию
          </button>
          <button type="button" class="pill pill-danger pill-sm" id="remove-${index}" aria-haspopup="dialog">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7m4-7v7"></path>
            </svg>
            Удалить достижение
          </button>
        </div>
        <details class="achievement-description" id="description-section-${index}" ${collapsed.has(item) ? "" : "open"}>
          <summary>
            <span id="description-label-${index}">Описание</span>
            <span class="description-toggle">
              <span class="collapse-label">Свернуть</span>
              <span class="expand-label">Развернуть</span>
              <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"></path></svg>
            </span>
          </summary>
          <div class="field">
            <textarea id="description-${index}" placeholder="Опишите ваше достижение"
              aria-labelledby="description-label-${index}" aria-describedby="hint-${index}"></textarea>
            <details class="description-hint">
              <summary>
                Что указать в описании
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"></path></svg>
              </summary>
              <p id="hint-${index}"></p>
            </details>
          </div>
        </details>`;
      card.querySelector("strong")!.textContent = category.code;
      card.querySelector(".achievement-category span")!.textContent = category.name;
      list.append(card);

      const section = getElement(`description-section-${index}`, HTMLDetailsElement);
      section.addEventListener("toggle", () => {
        if (section.open) collapsed.delete(item);
        else collapsed.add(item);
      });
      const description = getElement(`description-${index}`, HTMLTextAreaElement);
      description.value = item.description;
      getElement(`hint-${index}`, HTMLParagraphElement).textContent = category.hint;
      description.addEventListener("input", () => {
        editor.describe(index, description.value);
        updateStatus();
      });
      getElement(`change-${index}`, HTMLButtonElement).addEventListener("click", () => openPicker(index));
      getElement(`remove-${index}`, HTMLButtonElement).addEventListener("click", () => {
        removeMessage.textContent = `Достижение № ${index + 1} (категория ${category.code}) и его описание будут удалены из заявки.`;
        confirmRemove.onclick = () => removeDialog.close(() => {
          editor.removeAchievement(index);
          render();
          updateStatus();
          const next = Math.min(index, editor.achievements.length - 1);
          if (next < 0) add.focus();
          else getElement(`change-${next}`, HTMLButtonElement).focus();
        });
        removeDialog.open();
      });
    });
  }

  add.addEventListener("click", () => openPicker());
  form.addEventListener("submit", event => {
    event.preventDefault();
    try {
      editor.save();
      updateStatus();
      showToast("Черновик сохранён в этом браузере");
    } catch (error) {
      showError(error);
      if (!editor.achievements.length) add.focus();
    }
  });

  discard.addEventListener("click", () => {
    if (!window.confirm("Удалить черновик и все его достижения из этого браузера?")) return;
    try {
      editor.discard();
      save.disabled = false;
      add.disabled = false;
      render();
      updateStatus();
      add.focus();
      showToast("Черновик удалён");
    } catch (error) {
      showError(error);
    }
  });

  try {
    editor.restore();
    render();
    updateStatus();
  } catch (error) {
    showError(error);
    save.disabled = true;
    add.disabled = true;
    discard.hidden = !(error instanceof InvalidDraftError);
  }
}
