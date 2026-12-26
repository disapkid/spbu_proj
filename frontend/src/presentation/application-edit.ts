import { createApplicationEditor, type EditRepository } from "../application/drafts.js";
import type { Application } from "../domain/application.js";
import { achievementCard, mountAchievementFields, showFormError } from "./achievement-card.js";
import { mountConfirmation, mountDialog } from "./dialog.js";
import { getElement } from "./dom.js";
import type { StoryActions } from "./story-actions.js";

export function mountApplicationEdit(
  actions: StoryActions & EditRepository, onSaved: (app: Application) => void,
) {
  const button = getElement("edit-application", HTMLButtonElement);
  const element = getElement("application-edit", HTMLDialogElement);
  const form = getElement("edit-form", HTMLFormElement);
  const heading = getElement("edit-heading", HTMLHeadingElement);
  const title = getElement("edit-title", HTMLInputElement);
  const list = getElement("edit-achievements", HTMLDivElement);
  const save = getElement("save-edit", HTMLButtonElement);
  const error = getElement("edit-error", HTMLParagraphElement);
  let changed = false;
  const confirmLeave = mountConfirmation(getElement("leave-edit-dialog", HTMLDialogElement));
  const dialog = mountDialog(element, () => {
    if (form.inert) return false;
    if (!changed) return true;
    confirmLeave(() => dialog.close());
    return false;
  });

  function markChanged(): void {
    changed = true;
    error.hidden = true;
  }
  title.addEventListener("input", markChanged);

  function open(app: Application): void {
    const editor = createApplicationEditor(app, actions);
    heading.textContent = `Редактирование заявки № ${app.id}`;
    title.value = app.title ?? "";
    error.hidden = true;
    changed = false;
    list.replaceChildren();
    const views = editor.achievements.map((item, index) => {
      const view = achievementCard(index, item.categoryCode, "");
      list.append(view.card);
      mountAchievementFields(view.body, editor, index, `edit-${index}`, markChanged, message => {
        showFormError(new Error(message), error, title, list);
      });
      return view;
    });
    void actions.searchCategories("").then(categories => {
      views.forEach(({ summary, body }, index) => {
        const category = categories.find(item => item.code === editor.achievements[index].categoryCode);
        if (!category) return;
        summary.querySelector(".achievement-category")!.textContent = category.name;
        body.querySelector(".description-hint p")!.textContent = category.descriptionHint;
        body.querySelector<HTMLElement>(".description-hint")!.hidden = false;
      });
    }).catch(() => { /* Editing still works with category codes alone. */ });

    form.onsubmit = async event => {
      event.preventDefault();
      if (form.inert) return;
      form.inert = true;
      save.textContent = "Сохраняем…";
      error.hidden = true;
      try {
        const updated = await editor.save(title.value);
        dialog.close(() => onSaved(updated));
      } catch (reason) {
        form.inert = false;
        showFormError(reason, error, title, list);
      } finally {
        form.inert = false;
        save.textContent = "Сохранить изменения";
      }
    };
    dialog.open();
    element.scrollTop = 0;
    title.focus();
  }

  return (app: Application) => {
    button.hidden = app.status === "approved" || app.title === undefined;
    button.onclick = () => open(app);
  };
}
