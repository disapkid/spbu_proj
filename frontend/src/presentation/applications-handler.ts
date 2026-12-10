import type { Application, ApplicationStatus } from "../domain/application.js";
import { statusLabels } from "./application-status.js";
import { getElement } from "./dom.js";

type Filter = ApplicationStatus | "all";
const filters: Filter[] = ["all", "Approved", "Submitted", "In Review"];

const statusClasses: Record<ApplicationStatus, string> = {
  Approved: "tag-approved",
  Submitted: "tag-submitted",
  "In Review": "tag-review",
};

export function mountApplications(listApplications: () => Promise<readonly Application[]>) {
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

  let loading = false;
  let loadFailed = false;

  function showLoadError(): void {
    const retry = document.createElement("button");
    retry.type = "button";
    retry.className = "cell-title";
    retry.textContent = "Повторить";
    retry.addEventListener("click", () => void load());
    const cell = renderMessage("Не удалось загрузить заявки. ");
    cell.append(retry);
  }

  async function load(): Promise<void> {
    loading = true;
    renderTable();
    try {
      const loaded = await listApplications();
      const knownIds = new Set(applications.map((application) => application.id));
      applications.push(...loaded.filter((application) => !knownIds.has(application.id)));
      loadFailed = false;
    } catch {
      loadFailed = true;
    } finally {
      loading = false;
      renderTable();
    }
  }

  function showSubmitted(application: Application): void {
    applications = [application, ...applications.filter(({ id }) => id !== application.id)];
    setFilter("all");
    openStory(application);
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
    if (applications.length === 0 && loading) {
      renderMessage("Загружаем заявки…");
      return;
    }

    if (applications.length === 0 && loadFailed) {
      showLoadError();
      return;
    }

    const visibleApplications = applications.filter(
      (application) => activeFilter === "all" || application.status === activeFilter,
    );

    tbody.replaceChildren();

    if (visibleApplications.length === 0) {
      renderMessage("Нет заявок с таким статусом.");
      return;
    }

    visibleApplications.forEach((application, index) => {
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
      date.textContent = application.date;

      row.addEventListener("click", () => openStory(application));
    });

    updateSelection();
  }

  function openStory(application: Application): void {
    selectedId = application.id;
    storyTitle.textContent = application.title;
    storySummary.textContent = application.summary;
    const documents = application.documents ?? [];
    storyDocumentList.replaceChildren(...documents.map((documentInfo) => {
      const item = document.createElement("li");
      item.textContent = documentInfo.name;
      return item;
    }));
    storyDocuments.hidden = documents.length === 0;
    storyTimeline.replaceChildren(...application.story.map((step) => {
      const element = document.createElement("div");
      element.className = "story-step";
      element.classList.toggle("done", step.done);
      element.append(
        textDiv("step-date", step.date),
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
    storyPanel.classList.remove("open");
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

    const selected = applications.find((application) => application.id === selectedId);
    if (selected && filter !== "all" && selected.status !== filter) {
      closeStory();
    }
    renderTable();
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
