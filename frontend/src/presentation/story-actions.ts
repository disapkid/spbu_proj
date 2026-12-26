import type { Application, ApplicationStatus } from "../domain/application.js";
import type { AchievementCategory } from "../domain/achievement-category.js";
import { statusLabels } from "./application-status.js";
import { getElement } from "./dom.js";

export interface StoryActions {
  searchCategories(query: string): Promise<readonly AchievementCategory[]>;
  downloadAchievementDocument(documentId: number): Promise<Blob>;
  changeStatus(id: number, status: ApplicationStatus, revision: string): Promise<Application>;
}

export function mountStoryActions(actions: StoryActions, onSaved: (app: Application) => void) {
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
    const options: ApplicationStatus[] = [];
    if (admin && app.status === "submitted") options.push("on_work");
    if (admin && (app.status === "submitted" || app.status === "on_work")) options.push("approved", "rejected");
    status.replaceChildren(...options.map(value => new Option(statusLabels[value], value)));
    review.hidden = options.length === 0;
  }

  const button = review.querySelector("button")!;
  review.addEventListener("submit", async event => {
    event.preventDefault();
    if (!current || button.disabled) return;
    const version = revision;
    button.disabled = true;
    feedback.textContent = "Сохраняем…";
    try {
      const updated = await actions.changeStatus(current.id, status.value as ApplicationStatus, current.revision);
      onSaved(updated);
    } catch (error) {
      if (version === revision) feedback.textContent = error instanceof Error ? error.message : "Не удалось сохранить.";
    } finally {
      button.disabled = false;
    }
  });
  return { select };
}
