import { InvalidDraftError, TitleError, type createDraftEditor, type DraftAchievement } from "../application/drafts.js";
import { achievementCard, mountAchievementFields, showFormError } from "./achievement-card.js";
import { mountCategoryPicker } from "./category-picker.js";
import { mountConfirmation } from "./dialog.js";
import { getElement } from "./dom.js";

export function mountApplicationForm(
  editor: ReturnType<typeof createDraftEditor>, showToast: (message: string) => void, onSubmitted: () => void,
): void {
  const form = getElement("application-form", HTMLFormElement);
  const title = getElement("application-title", HTMLInputElement);
  const list = getElement("achievements", HTMLDivElement);
  const count = getElement("achievement-count", HTMLSpanElement);
  const add = getElement("add-achievement", HTMLButtonElement);
  const save = getElement("save-draft", HTMLButtonElement);
  const submit = getElement("submit-application", HTMLButtonElement);
  const retry = getElement("retry-draft", HTMLButtonElement);
  const discard = getElement("discard-draft", HTMLButtonElement);
  const status = getElement("draft-status", HTMLSpanElement);
  const errorMessage = getElement("application-error", HTMLParagraphElement);
  const topbar = getElement("topbar-cta", HTMLButtonElement);
  const confirmDiscard = mountConfirmation(getElement("discard-draft-dialog", HTMLDialogElement));
  const confirmRemove = mountConfirmation(getElement("remove-achievement-dialog", HTMLDialogElement));
  const removeMessage = getElement("remove-message", HTMLParagraphElement);
  const cards = new WeakMap<Readonly<DraftAchievement>, ReturnType<typeof achievementCard>>();

  function showError(error: unknown): void {
    showFormError(error, errorMessage, title, list);
  }

  function updateStatus(): void {
    const changed = editor.hasUnsavedChanges;
    errorMessage.hidden = true;
    discard.hidden = !editor.hasSavedDraft;
    const action = editor.hasSavedDraft || changed ? "Продолжить черновик" : "+ Новая заявка";
    if (topbar.textContent !== action) topbar.textContent = action;
    const message = editor.imported ? "Сохраните черновик из браузера на сервере" :
      changed ? "Есть несохранённые изменения" : editor.hasSavedDraft ? "Черновик сохранён" : "";
    const text = [message, editor.notice].filter(Boolean).join(". ");
    if (status.textContent !== text) status.textContent = text;
  }

  const openPicker = mountCategoryPicker(editor.searchCategories, editor.category, (category, index) => {
    editor.selectCategory(category, index);
    render();
    updateStatus();
    if (index === undefined) {
      cards.get(editor.achievements[editor.achievements.length - 1])!.summary.focus();
      return;
    }
    const section = getElement(`description-section-${index}`, HTMLButtonElement);
    if (section.getAttribute("aria-expanded") === "true") getElement(`description-${index}`, HTMLTextAreaElement).focus();
    else section.focus();
  });

  function render(): void {
    title.value = editor.title;
    count.textContent = String(editor.achievements.length);
    list.replaceChildren();
    editor.achievements.forEach((item, index) => {
      const category = editor.category(item.categoryCode);
      const previous = cards.get(item);
      const open = previous?.summary.getAttribute("aria-expanded") === "true";
      const view = achievementCard(index, item.categoryCode, category?.name ?? "Выберите категорию", open);
      cards.set(item, view);
      const descriptionOpen = previous?.body.querySelector(".achievement-description > button")?.getAttribute("aria-expanded") !== "false";
      view.body.innerHTML = `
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
        </div>`;
      list.append(view.card);
      mountAchievementFields(view.body, editor, index, String(index), updateStatus, showToast, descriptionOpen, category?.descriptionHint);
      getElement(`change-${index}`, HTMLButtonElement).addEventListener("click", () => openPicker(index));
      getElement(`remove-${index}`, HTMLButtonElement).addEventListener("click", () => {
        const code = category ? ` (категория ${category.code})` : "";
        removeMessage.textContent = `Достижение № ${index + 1}${code}, его описание, ссылки и документы будут удалены из заявки.`;
        confirmRemove(() => {
          editor.removeAchievement(index);
          render();
          updateStatus();
          const next = Math.min(index, editor.achievements.length - 1);
          if (next < 0) add.focus();
          else cards.get(editor.achievements[next])!.summary.focus();
        });
      });
    });
  }

  function setBusy(message: string): void {
    title.disabled = list.inert = add.disabled = save.disabled = submit.disabled = discard.disabled = Boolean(message);
    retry.hidden = true;
    errorMessage.hidden = true;
    status.textContent = message;
  }

  async function restore(): Promise<void> {
    setBusy("Загружаем черновик…");
    try {
      await editor.restore();
      setBusy("");
      render();
      updateStatus();
    } catch (error) {
      status.textContent = "";
      showError(error);
      discard.disabled = false;
      discard.hidden = !(error instanceof InvalidDraftError);
      retry.hidden = !discard.hidden;
    }
  }

  async function change(operation: "save" | "submit" | "discard"): Promise<void> {
    if (discard.disabled || (save.disabled && operation !== "discard")) return;
    const damaged = save.disabled;
    setBusy({ save: "Сохраняем…", submit: "Подаём заявку…", discard: "Удаляем…" }[operation]);
    try {
      await editor[operation]();
      setBusy("");
      render();
      updateStatus();
      if (operation === "submit") onSubmitted();
      else if (operation === "discard") add.focus();
      const result = { save: "Черновик сохранён", submit: "Заявка подана", discard: "Черновик удалён" }[operation];
      showToast(editor.notice ? `${result}. ${editor.notice}` : result);
    } catch (error) {
      if (damaged) {
        discard.disabled = false;
        status.textContent = "";
        showError(error);
        return;
      }
      // Submission can fail after the server has already accepted the new files.
      setBusy("");
      render();
      updateStatus();
      showError(error);
      if (!editor.achievements.length && error instanceof Error && !(error instanceof TitleError)) add.focus();
    }
  }

  title.addEventListener("input", () => {
    editor.setTitle(title.value);
    updateStatus();
  });
  add.addEventListener("click", () => openPicker());
  retry.addEventListener("click", () => void restore());
  form.addEventListener("submit", event => {
    event.preventDefault();
    void change("save");
  });
  submit.addEventListener("click", () => void change("submit"));
  discard.addEventListener("click", () => confirmDiscard(() => void change("discard")));
  void restore();
}
