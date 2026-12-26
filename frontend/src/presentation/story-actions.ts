import type { Application, ApplicationStatus } from "../domain/application.js";
import { statusLabels } from "./application-status.js";
import { getElement } from "./dom.js";

export interface StoryActions {
  downloadDocument(applicationId: number, documentId: number): Promise<Blob>;
  edit(id: number, title: string, summary: string): Promise<Application>;
  changeStatus(id: number, status: ApplicationStatus): Promise<Application>;
}

export function mountStoryActions(actions: StoryActions, onSaved: (app: Application) => void) {
  const start = getElement("start-edit", HTMLButtonElement);
  const edit = getElement("edit-application", HTMLFormElement);
  const title = getElement("edit-title", HTMLInputElement);
  const summary = getElement("edit-summary", HTMLTextAreaElement);
  const review = getElement("review-application", HTMLFormElement);
  const status = getElement("next-status", HTMLSelectElement);
  const feedback = getElement("story-feedback", HTMLParagraphElement);
  let current: Application | null = null;
  let revision = 0;

  function select(app: Application | null, admin: boolean) {
    current = app;
    revision++;
    // Keep the panel intact while it fades out. The next selection replaces its content.
    if (!app) return;
    feedback.textContent = "";
    start.hidden = admin;
    edit.hidden = true;
    const options: ApplicationStatus[] = [];
    if (admin && app.status === "submitted") options.push("on_work");
    if (admin && (app.status === "submitted" || app.status === "on_work")) options.push("approved", "rejected");
    status.replaceChildren(...options.map(value => new Option(statusLabels[value], value)));
    review.hidden = options.length === 0;
  }
  start.addEventListener("click", () => {
    if (!current) return;
    title.value = current.title;
    summary.value = current.summary;
    start.hidden = true;
    edit.hidden = false;
    title.focus();
  });
  for (const form of [edit, review]) {
    const button = form.querySelector("button")!;
    form.addEventListener("submit", async event => {
      event.preventDefault();
      if (!current || button.disabled) return;
      if (form === edit && (!title.value.trim() || !summary.value.trim())) {
        feedback.textContent = "Введите название и описание заявки.";
        return;
      }
      const version = revision;
      button.disabled = true;
      feedback.textContent = "Сохраняем…";
      try {
        const updated = form === edit ? await actions.edit(current.id, title.value.trim(), summary.value.trim()) :
          await actions.changeStatus(current.id, status.value as ApplicationStatus);
        onSaved(updated);
      } catch (error) {
        if (version === revision) feedback.textContent = error instanceof Error ? error.message : "Не удалось сохранить.";
      } finally {
        button.disabled = false;
      }
    });
  }
  return { select };
}
