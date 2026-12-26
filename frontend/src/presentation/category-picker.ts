import type { AchievementCategory } from "../domain/achievement-category.js";
import { mountDialog } from "./dialog.js";
import { getElement } from "./dom.js";

export function mountCategoryPicker(
  searchCategories: (query: string) => Promise<readonly AchievementCategory[]>,
  findCategory: (code: string) => AchievementCategory | undefined,
  onSelect: (category: AchievementCategory, index?: number) => void,
) {
  const dialog = mountDialog(getElement("category-dialog", HTMLDialogElement));
  const search = getElement("category-query", HTMLInputElement);
  const results = getElement("category-results", HTMLDivElement);
  const feedback = getElement("category-feedback", HTMLSpanElement);
  let editingIndex: number | undefined;
  let revision = 0;
  let pending: Promise<void>;

  async function showMatches(): Promise<void> {
    const current = ++revision;
    results.replaceChildren();
    feedback.textContent = "Ищем категории…";
    try {
      const matches = await searchCategories(search.value.trim());
      if (current !== revision) return;
      feedback.textContent = matches.length
        ? `Найдено категорий — ${matches.length}`
        : "Категорий не найдено. Попробуйте другой запрос.";
      for (const category of matches) {
        const button = document.createElement("button");
        button.type = "button";
        button.className = "category-option";
        const code = document.createElement("strong");
        code.textContent = category.code;
        button.append(code, category.name);
        button.addEventListener("click", () => dialog.close(() => onSelect(category, editingIndex)));
        results.append(button);
      }
      results.scrollTop = 0;
    } catch (error) {
      if (current === revision) feedback.textContent = error instanceof Error ? error.message : "Не удалось найти категорию.";
    }
  }

  search.addEventListener("input", () => { pending = showMatches(); });
  search.addEventListener("keydown", async event => {
    if (event.isComposing || (event.key !== "ArrowDown" && event.key !== "Enter")) return;
    event.preventDefault();
    const exact = event.key === "Enter" && findCategory(search.value.trim());
    if (exact) {
      revision++;
      dialog.close(() => onSelect(exact, editingIndex));
      return;
    }
    const current = revision;
    await pending;
    if (current !== revision || document.activeElement !== search) return;
    const first = results.querySelector("button");
    if (event.key === "ArrowDown") first?.focus();
    else if (results.childElementCount === 1) first?.click();
  });

  return function openPicker(index?: number): void {
    editingIndex = index;
    search.value = "";
    pending = showMatches();
    dialog.open();
  };
}
