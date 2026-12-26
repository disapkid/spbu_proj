import { mountStoryActions, type StoryActions } from "./story-actions.js";
import { achievementCard } from "./achievement-card.js";
import { mountApplicationEdit } from "./application-edit.js";
import type { EditRepository } from "../application/drafts.js";
import { renderDocument } from "./document.js";
import { isRegistrationNumber, isWebLink } from "../domain/evidence.js";
import type { Application, ApplicationStatus, Achievement } from "../domain/application.js";
import { statusLabels } from "./application-status.js";
import { getElement } from "./dom.js";

type Filter = ApplicationStatus | "all";
const filters: Filter[] = ["all", "approved", "submitted", "on_work", "rejected"];
const dayAndMonth = new Intl.DateTimeFormat("ru-RU", {
  day: "numeric", month: "long", timeZone: "UTC",
});

export function formatApplicationDate(isoDate: string | null): string {
  if (isoDate === null) return "—";
  const date = new Date(isoDate);
  return `${dayAndMonth.format(date)} ${date.getUTCFullYear()}`;
}

export function applicationLabel(application: Application, isAdmin: boolean): string {
  const number = `Заявка № ${application.id}`;
  return !isAdmin && application.title ? `${application.title} · № ${application.id}` : number;
}

export function applicationRowDelay(index: number): number {
  return Math.min(index * 40, 160);
}

const statusClasses: Record<ApplicationStatus, string> = {
  approved: "tag-approved",
  submitted: "tag-submitted",
  rejected: "portal-tag-error",
  on_work: "tag-review",
};

export function mountApplications(
  listApplications: (filter: ApplicationStatus | "") => Promise<readonly Application[]>,
  isAdmin: boolean, actions: StoryActions & EditRepository, showToast: (message: string) => void,
) {
  const tbody = getElement("applications-tbody", HTMLTableSectionElement);
  const storyPanel = getElement("story-panel", HTMLDivElement);
  const storyTitle = getElement("story-title", HTMLDivElement);
  const storySummary = getElement("story-sub", HTMLDivElement);
  const storyTimeline = getElement("story-timeline", HTMLDivElement);
  const storyAchievements = getElement("story-achievements", HTMLDivElement);
  const closeStoryButton = getElement("close-story", HTMLButtonElement);

  let applications: Application[] = [];
  let activeFilter: Filter = "all";
  let selectedId: number | null = null;
  const filterButtons = document.querySelectorAll<HTMLButtonElement>("[data-filter]");

  function renderMessage(message: string): HTMLTableCellElement {
    tbody.replaceChildren();
    const cell = tbody.insertRow().insertCell();
    cell.colSpan = 4;
    cell.textContent = message;
    return cell;
  }

  let revision = 0;
  function onSaved(updated: Application): void {
    showToast("Изменения сохранены");
    void load(selectedId === updated.id ? updated.id : undefined);
  }
  const storyActions = mountStoryActions(actions, onSaved);
  const selectForEdit = isAdmin ? undefined : mountApplicationEdit(actions, onSaved);

  async function load(openId?: number): Promise<void> {
    const current = ++revision;
    closeStory();
    applications = [];
    renderMessage("Загружаем заявки…").classList.add("applications-loading");
    try {
      const loaded = await listApplications(activeFilter === "all" ? "" : activeFilter);
      if (revision !== current) return;
      applications = [...loaded];
      renderTable();
      const selected = applications.find(row => row.id === openId);
      if (selected) openStory(selected);
    } catch (error) {
      if (revision !== current) return;
      const cell = renderMessage(error instanceof Error ? error.message : "Не удалось загрузить заявки.");
      const retry = document.createElement("button");
      retry.type = "button";
      retry.className = "cell-title";
      retry.textContent = "Повторить";
      retry.onclick = () => void load();
      cell.append(" ", retry);
    }
  }

  function textDiv(className: string, text: string): HTMLDivElement {
    const element = document.createElement("div");
    element.className = className;
    element.textContent = text;
    return element;
  }

  function updateSelection(): void {
    tbody.querySelectorAll<HTMLTableRowElement>("tr[data-id]").forEach((row) => {
      const selected = Number(row.dataset.id) === selectedId;
      row.classList.toggle("selected", selected);
      row.querySelector("button")?.setAttribute("aria-expanded", String(selected));
    });
  }

  function renderTable(): void {
    tbody.replaceChildren();

    if (applications.length === 0) {
      renderMessage("Нет заявок с таким статусом.");
      return;
    }

    applications.forEach((application, index) => {
      const row = tbody.insertRow();
      row.dataset.id = String(application.id);
      row.style.animationDelay = `${applicationRowDelay(index)}ms`;

      const title = document.createElement("button");
      title.type = "button";
      title.className = "cell-title";
      title.textContent = applicationLabel(application, isAdmin);
      title.setAttribute("aria-controls", storyPanel.id);
      row.insertCell().append(title);

      const profile = row.insertCell();
      profile.className = "cell-muted";
      profile.textContent = isAdmin ? application.authorName : application.department;
      if (isAdmin && application.department) profile.append(textDiv("cell-muted", application.department));

      const status = document.createElement("span");
      status.className = `tag ${statusClasses[application.status]}`;
      status.textContent = statusLabels[application.status];
      row.insertCell().append(status);

      const date = row.insertCell();
      date.className = "cell-mono";
      date.textContent = formatApplicationDate(application.date);

      row.addEventListener("click", () => openStory(application));
    });

    updateSelection();
  }

  function renderAchievement(item: Achievement, index: number): HTMLElement {
    const { card, body } = achievementCard(index, item.categoryCode, "", true);
    body.classList.add("story-documents");
    const description = document.createElement("p");
    description.textContent = item.description;
    body.append(description);
    const materials = document.createElement("ul");
    for (const value of item.links) {
      const row = document.createElement("li");
      if (isWebLink(value)) {
        const link = document.createElement("a");
        link.textContent = link.href = value;
        link.target = "_blank";
        link.rel = "noopener noreferrer";
        row.append(link);
      } else {
        row.textContent = isRegistrationNumber(value) ? `РК в СЭД «Дело» — ${value}` : value;
      }
      materials.append(row);
    }
    for (const file of item.documents) {
      materials.append(renderDocument(file.name, () => actions.downloadAchievementDocument(file.id), showToast));
    }
    if (materials.childElementCount) body.append(materials);
    return card;
  }

  function openStory(application: Application): void {
    selectedId = application.id;
    storyActions.select(application, isAdmin);
    selectForEdit?.(application);
    storyTitle.textContent = applicationLabel(application, isAdmin);
    const { achievements } = application;
    storySummary.textContent = [isAdmin ? application.authorName : "", `Достижений — ${achievements.length}`].filter(Boolean).join(" · ");
    storyAchievements.replaceChildren(...achievements.map(renderAchievement));
    const headings = storyAchievements.querySelectorAll(".achievement-category");
    void actions.searchCategories("").then(categories => {
      headings.forEach((heading, index) => {
        const name = categories.find(category => category.code === achievements[index].categoryCode)?.name;
        if (name) heading.textContent = name;
      });
    }).catch(() => { /* The category codes remain visible without the catalog. */ });
    storyTimeline.replaceChildren(...application.story.map((step) => {
      const element = document.createElement("div");
      element.className = "story-step";
      element.classList.toggle("done", step.done);
      element.append(
        textDiv("step-date", formatApplicationDate(step.date)),
        textDiv("step-label", step.label),
        textDiv("step-note", step.note),
      );
      return element;
    }));
    storyPanel.inert = false;
    updateSelection();
  }

  function closeStory(): void {
    selectedId = null;
    storyPanel.inert = true;
    storyActions.select(null, false);
    updateSelection();
  }

  closeStoryButton.addEventListener("click", () => {
    const selectedButton = tbody.querySelector<HTMLButtonElement>(".selected button");
    closeStory();
    selectedButton?.focus();
  });

  function setFilter(filter: Filter): void {
    activeFilter = filter;
    filterButtons.forEach((button) => {
      const active = button.dataset.filter === filter;
      button.classList.toggle("active", active);
      button.setAttribute("aria-pressed", String(active));
    });

    void load();
  }

  filterButtons.forEach((button) => {
    const filter = filters.find((value) => value === button.dataset.filter);
    if (filter) {
      button.addEventListener("click", () => setFilter(filter));
    }
  });

  void load();
  return () => setFilter("all");
}
