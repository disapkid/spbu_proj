import { InvalidDraftError, type DraftRepository } from "../application/drafts.js";
import { achievementCategories } from "../domain/achievement-category.js";
import type { ApplicationDraft, DraftAchievement } from "../domain/application.js";

function isAchievement(value: unknown): value is DraftAchievement {
  return typeof value === "object" && value !== null &&
    "description" in value && typeof value.description === "string" &&
    "categoryCode" in value && achievementCategories.some(({ code }) => code === value.categoryCode);
}

function copyAchievement({ categoryCode, description }: DraftAchievement): DraftAchievement {
  return { categoryCode, description };
}

function parseDraft(raw: string): ApplicationDraft {
  let draft: unknown;
  try {
    draft = JSON.parse(raw);
  } catch {
    throw new InvalidDraftError("Сохранённый черновик повреждён.");
  }
  if (typeof draft !== "object" || draft === null || !("status" in draft) || draft.status !== "draft" ||
      !("achievements" in draft) || !Array.isArray(draft.achievements) ||
      !draft.achievements.length || !draft.achievements.every(isAchievement)) {
    throw new InvalidDraftError("Неверный формат сохранённого черновика.");
  }
  return { status: draft.status, achievements: draft.achievements.map(copyAchievement) };
}

export function createLocalDraftRepository(
  userId: string,
  storage?: Pick<Storage, "getItem" | "setItem" | "removeItem">,
): DraftRepository {
  const key = `spbu.draft.${userId}`;
  return {
    load() {
      let raw: string | null;
      try {
        raw = (storage ?? localStorage).getItem(key);
      } catch {
        throw new Error("Не удалось прочитать черновик из хранилища браузера.");
      }
      return raw === null ? null : parseDraft(raw);
    },
    save(draft) {
      const achievements = draft.achievements.map(copyAchievement);
      try {
        (storage ?? localStorage).setItem(key, JSON.stringify({ status: draft.status, achievements }));
      } catch {
        throw new Error("Не удалось сохранить черновик в браузере.");
      }
    },
    remove() {
      try {
        (storage ?? localStorage).removeItem(key);
      } catch {
        throw new Error("Не удалось удалить черновик из браузера.");
      }
    },
  };
}
