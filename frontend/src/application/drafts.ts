import type { AchievementCategory } from "../domain/achievement-category.js";
import type { ApplicationDraft, DraftAchievement } from "../domain/application.js";

export interface DraftRepository {
  load(): ApplicationDraft | null;
  save(draft: ApplicationDraft): void;
  remove(): void;
}

export class InvalidDraftError extends Error {}

export function createDraftEditor(repository: DraftRepository) {
  let saved: ApplicationDraft | null = null;
  let achievements: DraftAchievement[] = [];

  function matchesSaved(items: readonly DraftAchievement[]): boolean {
    const previous = saved?.achievements ?? [];
    return items.length === previous.length && items.every((item, index) =>
      item.categoryCode === previous[index].categoryCode && item.description === previous[index].description);
  }

  function checkForChanges(): void {
    if (!matchesSaved(repository.load()?.achievements ?? [])) {
      throw new Error("Черновик изменился в другой вкладке. Скопируйте свои правки и обновите страницу.");
    }
  }

  return {
    get achievements(): readonly Readonly<DraftAchievement>[] {
      return achievements;
    },
    get hasSavedDraft(): boolean {
      return saved !== null;
    },
    get hasUnsavedChanges(): boolean {
      return !matchesSaved(achievements);
    },
    restore(): void {
      saved = repository.load();
      achievements = saved?.achievements.map(item => ({ ...item })) ?? [];
    },
    selectCategory(category: AchievementCategory, index?: number): void {
      if (index === undefined) achievements.push({ categoryCode: category.code, description: "" });
      else achievements[index].categoryCode = category.code;
    },
    describe(index: number, description: string): void {
      achievements[index].description = description;
    },
    removeAchievement(index: number): void {
      achievements.splice(index, 1);
    },
    save(): void {
      if (!achievements.length) throw new Error("Добавьте хотя бы одно достижение.");
      checkForChanges();
      const draft: ApplicationDraft = { status: "draft", achievements: achievements.map(item => ({ ...item })) };
      repository.save(draft);
      saved = draft;
    },
    discard(): void {
      try {
        checkForChanges();
      } catch (error) {
        if (saved || !(error instanceof InvalidDraftError)) throw error;
      }
      repository.remove();
      saved = null;
      achievements = [];
    },
  };
}
