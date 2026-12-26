import { AchievementError, TitleError, type AchievementFields } from "../application/drafts.js";
import { evidenceFields, mountEvidence } from "./achievement-evidence.js";

const disclosureToggle = `
  <span class="disclosure-toggle">
    <span class="collapse-label">Свернуть</span>
    <span class="expand-label">Развернуть</span>
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"></path></svg>
  </span>`;

function setExpanded(button: HTMLButtonElement, expanded: boolean): void {
  const category = button.querySelector<HTMLElement>(".achievement-category");
  const height = category?.offsetHeight;
  button.setAttribute("aria-expanded", String(expanded));
  (button.nextElementSibling as HTMLElement).inert = !expanded;

  // A long category changes from two lines to its full height along with the card.
  if (!category || !height) return;
  category.getAnimations().forEach(animation => animation.cancel());
  category.classList.remove("resizing");
  if (!matchMedia("(prefers-reduced-motion: no-preference)").matches) return;
  const target = category.offsetHeight;
  if (target !== height) {
    // Clamp the text only after the last lines have slid out of view.
    category.classList.add("resizing");
    const resize = category.animate({ maxHeight: [`${height}px`, `${target}px`] }, {
      duration: expanded ? 260 : 200, easing: "ease-in-out",
    });
    const finish = () => {
      if (!category.getAnimations().length) category.classList.remove("resizing");
    };
    void resize.finished.then(finish, finish);
  }
}

export function mountDisclosure(button: HTMLButtonElement, expanded: boolean): void {
  setExpanded(button, expanded);
  button.addEventListener("click", () => setExpanded(button, button.getAttribute("aria-expanded") !== "true"));
}

export function achievementCard(index: number, code: string, name: string, open = false) {
  const card = document.createElement("div");
  card.className = "achievement";
  card.innerHTML = `
    <button type="button" class="disclosure-heading">
      <span class="achievement-number">Достижение № ${index + 1} <strong></strong></span>
      ${disclosureToggle}
      <span class="achievement-category"></span>
    </button>
    <div class="disclosure-content"><div><div class="achievement-body"></div></div></div>`;
  const summary = card.querySelector("button")!;
  summary.querySelector("strong")!.textContent = code || "—";
  summary.querySelector(".achievement-category")!.textContent = name;
  mountDisclosure(summary, open);
  const body = card.querySelector<HTMLDivElement>(".achievement-body")!;
  return { card, summary, body };
}

export function mountAchievementFields(
  body: HTMLElement, editor: AchievementFields, index: number, key: string,
  update: () => void, showToast: (message: string) => void, descriptionOpen = true, hint?: string,
): void {
  body.insertAdjacentHTML("beforeend", `
    <div class="achievement-description">
      <button type="button" class="disclosure-heading" id="description-section-${key}">
        <span id="description-label-${key}">Описание</span>
        ${disclosureToggle}
      </button>
      <div class="disclosure-content">
        <div class="field">
          <textarea id="description-${key}" placeholder="Опишите ваше достижение"
            aria-labelledby="description-label-${key}" aria-describedby="hint-${key}"></textarea>
          <div class="description-hint">
            <button type="button" class="disclosure-heading">
              Что указать в описании
              <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 9l6 6 6-6"></path></svg>
            </button>
            <div class="disclosure-content"><div><p id="hint-${key}"></p></div></div>
          </div>
        </div>
      </div>
    </div>
    ${evidenceFields(key)}`);
  mountDisclosure(body.querySelector<HTMLButtonElement>(".achievement-description > button")!, descriptionOpen);
  mountDisclosure(body.querySelector<HTMLButtonElement>(".description-hint > button")!, false);
  const description = body.querySelector("textarea")!;
  description.value = editor.achievements[index].description;
  description.addEventListener("input", () => {
    editor.describe(index, description.value);
    update();
  });
  body.querySelector<HTMLElement>(".description-hint")!.hidden = !hint;
  body.querySelector(".description-hint p")!.textContent = hint ?? "";
  mountEvidence(editor, index, key, update, showToast);
}

export function showFormError(error: unknown, message: HTMLElement, title: HTMLInputElement, list: HTMLElement): void {
  message.textContent = error instanceof Error ? error.message : "Не удалось сохранить изменения.";
  message.hidden = false;
  if (error instanceof TitleError) {
    title.after(message);
    title.focus();
  } else if (error instanceof AchievementError) {
    const card = list.children[error.index];
    const summary = card.querySelector("button")!;
    setExpanded(summary, true);
    setExpanded(card.querySelector<HTMLButtonElement>(".achievement-description > button")!, true);
    card.querySelector(".achievement-body")!.prepend(message);
    summary.focus();
  } else {
    list.after(message);
    message.focus();
  }
}
