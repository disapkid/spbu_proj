import { searchAchievementCategories, type AchievementCategory } from "../domain/achievement-category.js";
import { mountDialog } from "./dialog.js";
import { getElement } from "./dom.js";

export function mountCategoryPicker(onSelect: (category: AchievementCategory, index?: number) => void) {
  const dialog = mountDialog(getElement("category-dialog", HTMLDialogElement));
  const search = getElement("category-query", HTMLInputElement);
  const results = getElement("category-results", HTMLDivElement);
  const feedback = getElement("category-feedback", HTMLSpanElement);
  let editingIndex: number | undefined;

  function showMatches(): void {
    const matches = searchAchievementCategories(search.value);
    feedback.textContent = matches.length
      ? `Найдено категорий — ${matches.length}`
      : "Категорий не найдено. Попробуйте другой запрос.";
    results.replaceChildren(...matches.map(category => {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "category-option";
      const code = document.createElement("strong");
      code.textContent = category.code;
      button.append(code, category.name);
      button.addEventListener("click", () => dialog.close(() => onSelect(category, editingIndex)));
      return button;
    }));
    results.scrollTop = 0;
  }

  search.addEventListener("input", showMatches);
  search.addEventListener("keydown", event => {
    if (event.isComposing) return;
    const first = results.querySelector("button");
    if (event.key === "ArrowDown") {
      event.preventDefault();
      first?.focus();
    } else if (event.key === "Enter" && results.childElementCount === 1) {
      event.preventDefault();
      first?.click();
    }
  });

  return function openPicker(index?: number): void {
    editingIndex = index;
    search.value = "";
    showMatches();
    dialog.open();
  };
}
