import type { AchievementCategory } from "../domain/achievement-category.js";
import type { Achievement, Application, ApplicationDraft } from "../domain/application.js";
import { documentExtensions, evidenceLinks, isEvidenceLink, maxDocumentBytes, maxTotalBytes } from "../domain/evidence.js";

export interface DraftAchievement extends Achievement {
  files: File[];
}

export interface DraftRepository {
  searchCategories(query: string): Promise<readonly AchievementCategory[]>;
  loadDraft(): Promise<ApplicationDraft | null>;
  saveDraft(revision: string, title: string, achievements: readonly DraftAchievement[]): Promise<ApplicationDraft>;
  deleteDraft(revision: string): Promise<void>;
  submitDraft(revision: string): Promise<Application>;
  downloadAchievementDocument(id: number): Promise<Blob>;
}

export interface LegacyDraft {
  load(categories: readonly AchievementCategory[]): Achievement[] | null;
  remove(): void;
}

export class InvalidDraftError extends Error {}
export class DraftConflictError extends Error {
  constructor(message = "Черновик изменился в другом окне.") {
    super(`${message} Скопируйте свои правки перед обновлением страницы.`);
  }
}

export class AchievementError extends Error {
  constructor(readonly index: number, message: string) {
    super(`Достижение № ${index + 1}. ${message}`);
  }
}

export class TitleError extends Error {}

function validate(title: string, achievements: readonly DraftAchievement[], submitting: boolean): void {
  if (submitting && !title.trim()) throw new TitleError("Укажите название заявки.");
  if (/[\r\n\x00]/.test(title)) throw new TitleError("Введите название в одну строку.");
  if (!achievements.length) throw new Error("Добавьте хотя бы одно достижение.");
  let total = 0;
  for (const [index, item] of achievements.entries()) {
    if (submitting && !item.categoryCode) throw new AchievementError(index, "Выберите категорию.");
    if (submitting && !item.description.trim()) throw new AchievementError(index, "Добавьте описание.");
    const links = item.links.map(link => link.trim());
    for (const [position, link] of links.entries()) {
      if (link && !isEvidenceLink(link)) {
        throw new AchievementError(index, `В поле № ${position + 1} укажите ссылку с http:// или https:// либо РК в СЭД «Дело» (от трёх знаков, цифры, дефисы и точки, хотя бы одна цифра).`);
      }
    }
    if (submitting && !links.some(Boolean) && !item.documents.length && !item.files.length) {
      throw new AchievementError(index, "Добавьте ссылку, РК в СЭД «Дело» или документ.");
    }
    for (const file of item.files) {
      if (!documentExtensions.some(ext => file.name.toLowerCase().endsWith(ext))) {
        throw new AchievementError(index, "Допустимые форматы документов — JPEG, PNG, PDF, DOC и DOCX.");
      }
      if (file.size <= 0 || file.size > maxDocumentBytes) {
        throw new AchievementError(index, "Файл не должен быть пустым или превышать 10 МиБ.");
      }
    }
    for (const file of [...item.documents, ...item.files]) total += file.size;
  }
  if (total > maxTotalBytes) throw new Error("Общий размер документов заявки не должен превышать 25 МиБ.");
}

export interface EditRepository {
  updateApplication(id: number, revision: string, title: string, items: readonly DraftAchievement[]): Promise<Application>;
  downloadAchievementDocument(id: number): Promise<Blob>;
}

function editableItem(item: Achievement): DraftAchievement {
  return { ...item, links: [...item.links], documents: [...item.documents], files: [] };
}

function achievementFields(achievements: DraftAchievement[], repository: Pick<EditRepository, "downloadAchievementDocument">) {
  return {
    achievements: achievements as readonly Readonly<DraftAchievement>[],
    describe(index: number, description: string): void {
      achievements[index].description = description;
    },
    setLinks(index: number, links: string[]): void {
      achievements[index].links = links;
    },
    setFiles(index: number, files: File[]): void {
      achievements[index].files = files;
    },
    removeDocument(index: number, position: number): void {
      achievements[index].documents.splice(position, 1);
    },
    downloadDocument: (id: number) => repository.downloadAchievementDocument(id),
  };
}

export type AchievementFields = ReturnType<typeof achievementFields>;

export function createApplicationEditor(app: Application, repository: EditRepository) {
  if (app.status === "approved" || app.title === undefined) throw new Error("Заявка недоступна для редактирования.");
  const items = app.achievements.map(editableItem);
  return {
    ...achievementFields(items, repository),
    async save(title: string) {
      validate(title, items, true);
      return repository.updateApplication(app.id, app.revision, title.trim(), items);
    },
  };
}

export function createDraftEditor(repository: DraftRepository, legacy: LegacyDraft) {
  let categories: readonly AchievementCategory[] = [];
  let saved: ApplicationDraft | null = null;
  let imported = false;
  let notice = "";
  let conflict: DraftConflictError | undefined;
  let title = "";
  const achievements: DraftAchievement[] = [];

  function changed(): boolean {
    const previous = saved?.achievements ?? [];
    return !!conflict || title !== (saved?.title ?? "") || achievements.length !== previous.length || achievements.some((item, index) => {
      const old = previous[index];
      const links = evidenceLinks(item.links);
      return item.categoryCode !== old.categoryCode || item.description !== old.description || item.files.length > 0 ||
        item.documents.length !== old.documents.length || item.documents.some((doc, i) => doc.id !== old.documents[i].id) ||
        links.length !== old.links.length || links.some((link, i) => link !== old.links[i]);
    });
  }

  async function write<T>(operation: () => Promise<T>): Promise<T> {
    if (conflict) throw conflict;
    try {
      return await operation();
    } catch (error) {
      if (error instanceof DraftConflictError) conflict = error;
      throw error;
    }
  }

  async function persist(): Promise<string> {
    const next = await repository.saveDraft(saved?.revision ?? "", title.trim(), achievements);
    saved = next;
    title = next.title;
    // Preserve the editor objects and their collapsed state, replacing uploads with server IDs.
    next.achievements.forEach((item, i) => {
      Object.assign(achievements[i], item, { links: [...item.links], documents: [...item.documents], files: [] });
    });
    if (imported) {
      imported = false;
      try {
        legacy.remove();
      } catch {
        notice = "Не удалось удалить прежнюю копию из браузера.";
      }
    }
    return next.revision;
  }

  function clear(): void {
    saved = null;
    imported = false;
    title = "";
    achievements.length = 0;
  }

  return {
    ...achievementFields(achievements, repository),
    get title() {
      return title;
    },
    setTitle(value: string) {
      title = value;
    },
    get hasSavedDraft(): boolean {
      return imported || saved !== null;
    },
    get hasUnsavedChanges(): boolean {
      return changed();
    },
    get imported(): boolean {
      return imported;
    },
    get notice(): string {
      return notice;
    },
    async restore(): Promise<void> {
      [categories, saved] = await Promise.all([repository.searchCategories(""), repository.loadDraft()]);
      let items = saved?.achievements;
      if (!saved) {
        try {
          items = legacy.load(categories) ?? [];
          imported = items.length > 0;
        } catch (error) {
          if (error instanceof InvalidDraftError) throw error;
          notice = "Не удалось проверить, есть ли в браузере прежний черновик.";
        }
      }
      title = saved?.title ?? "";
      achievements.length = 0;
      for (const item of items ?? []) achievements.push(editableItem(item));
    },
    category(code: string) {
      return categories.find(category => category.code === code);
    },
    searchCategories: (query: string) => query.trim() ? repository.searchCategories(query) : Promise.resolve(categories),
    selectCategory(category: AchievementCategory, index?: number): void {
      if (index === undefined) {
        achievements.push({ categoryCode: category.code, description: "", links: [], documents: [], files: [] });
      } else achievements[index].categoryCode = category.code;
    },
    removeAchievement(index: number): void {
      achievements.splice(index, 1);
    },
    save: () => write(async () => {
      validate(title, achievements, false);
      await persist();
    }),
    submit: () => write(async () => {
      validate(title, achievements, true);
      const revision = !saved || changed() ? await persist() : saved.revision;
      const application = await repository.submitDraft(revision);
      clear();
      return application;
    }),
    discard: () => write(async () => {
      if (saved) await repository.deleteDraft(saved.revision);
      else legacy.remove();
      clear();
    }),
  };
}
