import { mountStoryActions, type StoryActions } from "./story-actions.js";
import type { Application, ApplicationStatus } from "../domain/application.js";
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

const statusClasses: Record<ApplicationStatus, string> = {
  approved: "tag-approved",
  submitted: "tag-submitted",
  rejected: "portal-tag-error",
  on_work: "tag-review",
};

export function mountApplications(
  listApplications: (filter: ApplicationStatus | "") => Promise<readonly Application[]>,
  isAdmin: boolean, actions: StoryActions, showToast: (message: string) => void,
) {
  const tbody = getElement("applications-tbody", HTMLTableSectionElement);
  const storyPanel = getElement("story-panel", HTMLDivElement);
  const storyTitle = getElement("story-title", HTMLDivElement);
  const storySummary = getElement("story-sub", HTMLDivElement);
  const storyTimeline = getElement("story-timeline", HTMLDivElement);
  const storyDocuments = getElement("story-documents", HTMLDivElement);
  const storyDocumentList = getElement("story-document-list", HTMLUListElement);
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
  const storyActions = mountStoryActions(actions, updated => {
    showToast("Изменения сохранены");
    void load(selectedId === updated.id ? updated.id : undefined);
  });

  async function load(openId?: number): Promise<void> {
    const current = ++revision;
    closeStory();
    applications = [];
    renderMessage("Загружаем заявки…");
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

  function showSubmitted(application: Application): void {
    setFilter("all", application.id);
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
      row.style.animationDelay = `${index * 20}ms`;

      const title = document.createElement("button");
      title.type = "button";
      title.className = "cell-title";
      title.textContent = application.title;
      title.setAttribute("aria-controls", storyPanel.id);
      row.insertCell().append(title);

      const department = row.insertCell();
      department.className = "cell-muted";
      department.textContent = application.department;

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

  function renderDocument(applicationId: number, documentInfo: { id: number; name: string }): HTMLLIElement {
    const item = document.createElement("li");
    const row = document.createElement("div");
    row.className = "document-row";
    const name = document.createElement("span");
    name.textContent = documentInfo.name;
    const download = document.createElement("button");
    download.type = "button";
    download.className = "filter-chip";
    download.textContent = "Скачать";
    download.setAttribute("aria-label", `Скачать ${documentInfo.name}`);
    download.addEventListener("click", async () => {
      download.disabled = true;
      download.textContent = "Скачиваем…";
      try {
        const file = await actions.downloadDocument(applicationId, documentInfo.id);
        const url = URL.createObjectURL(file);
        const link = document.createElement("a");
        link.href = url;
        link.download = documentInfo.name;
        document.body.append(link);
        link.click();
        link.remove();
        window.setTimeout(() => URL.revokeObjectURL(url), 1000);
      } catch (error) {
        showToast(error instanceof Error ? error.message : "Не удалось скачать файл.");
      } finally {
        download.disabled = false;
        download.textContent = "Скачать";
      }
    });
    row.append(name, download);
    item.append(row);
    return item;
  }

  function openStory(application: Application): void {
    selectedId = application.id;
    storyActions.select(application, isAdmin);
    storyTitle.textContent = application.title;
    storySummary.textContent = application.summary;
    const documents = application.documents ?? [];
    storyDocumentList.replaceChildren(...documents.map(file => renderDocument(application.id, file)));
    storyDocuments.hidden = documents.length === 0;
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
    storyPanel.classList.add("open");
    updateSelection();
  }

  function closeStory(): void {
    selectedId = null;
    storyActions.select(null, false);
    storyPanel.classList.remove("open");
    updateSelection();
  }

  closeStoryButton.addEventListener("click", () => {
    const selectedButton = tbody.querySelector<HTMLButtonElement>(".selected button");
    closeStory();
    selectedButton?.focus();
  });

  function setFilter(filter: Filter, openId?: number): void {
    activeFilter = filter;
    filterButtons.forEach((button) => {
      const active = button.dataset.filter === filter;
      button.classList.toggle("active", active);
      button.setAttribute("aria-pressed", String(active));
    });

    void load(openId);
  }

  filterButtons.forEach((button) => {
    const filter = filters.find((value) => value === button.dataset.filter);
    if (filter) {
      button.addEventListener("click", () => setFilter(filter));
    }
  });

  void load();
  return { showSubmitted };
}
