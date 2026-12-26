import { InvalidDraftError, type LegacyDraft } from "../application/drafts.js";
import type { AchievementCategory } from "../domain/achievement-category.js";
import type { Achievement } from "../domain/application.js";

function parseDraft(raw: string, categories: readonly AchievementCategory[]): Achievement[] {
  let draft: unknown;
  try {
    draft = JSON.parse(raw);
  } catch {
    throw new InvalidDraftError("Сохранённый черновик повреждён.");
  }
  if (typeof draft !== "object" || draft === null || !("status" in draft) || draft.status !== "draft" ||
      !("achievements" in draft) || !Array.isArray(draft.achievements) || !draft.achievements.length ||
      !draft.achievements.every(item => typeof item?.description === "string" &&
        categories.some(category => category.code === item.categoryCode))) {
    throw new InvalidDraftError("Неверный формат сохранённого черновика.");
  }
  return draft.achievements.map(({ categoryCode, description }) => ({ categoryCode, description, links: [], documents: [] }));
}

// Only read drafts created before server-side storage became available.
export function legacyDraft(userId: string, storage?: Pick<Storage, "getItem" | "removeItem">): LegacyDraft {
  const key = `spbu.draft.${userId}`;
  let original: string | null = null;
  return {
    load(categories) {
      try {
        original = (storage ?? localStorage).getItem(key);
      } catch {
        throw new Error("Не удалось прочитать черновик из хранилища браузера.");
      }
      return original === null ? null : parseDraft(original, categories);
    },
    remove() {
      try {
        const store = storage ?? localStorage;
        if (original !== null && store.getItem(key) === original) store.removeItem(key);
      } catch {
        throw new Error("Не удалось удалить черновик из браузера.");
      }
    },
  };
}
