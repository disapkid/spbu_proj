import { getElement } from "./dom.js";

const views = ["applications", "form", "account"] as const;
type View = typeof views[number];

const viewTitles: Record<View, string> = {
  applications: "Заявки",
  form: "Новая заявка",
  account: "Личный кабинет",
};

export function mountShell() {
  const topbarTitle = getElement("topbar-title", HTMLDivElement);
  const topbarCta = document.querySelector<HTMLButtonElement>("#topbar-cta");
  const sections = document.querySelectorAll<HTMLElement>(".view");
  const navButtons = document.querySelectorAll<HTMLButtonElement>(".nav-btn");
  const toast = getElement("toast", HTMLDivElement);
  let toastTimeout: number | undefined;

  function showView(view: View, focusHeading = true): void {
    sections.forEach((section) => section.classList.toggle("active", section.id === `view-${view}`));
    navButtons.forEach((button) => {
      const active = button.dataset.nav === view;
      button.classList.toggle("active", active);
      if (active) {
        button.setAttribute("aria-current", "page");
      } else {
        button.removeAttribute("aria-current");
      }
    });

    topbarTitle.textContent = viewTitles[view];
    if (topbarCta) topbarCta.hidden = view === "form";
    if (focusHeading) getElement(`heading-${view}`, HTMLHeadingElement).focus();
  }

  for (const view of views) {
    document.querySelectorAll(`[data-nav="${view}"]`).forEach((control) => {
      control.addEventListener("click", (event) => {
        event.preventDefault();
        showView(view);
      });
    });
  }
  topbarCta?.addEventListener("click", () => showView("form"));

  function showToast(message: string): void {
    toast.textContent = message;
    toast.classList.add("show");
    window.clearTimeout(toastTimeout);
    toastTimeout = window.setTimeout(() => toast.classList.remove("show"), 2600);
  }

  return { showView, showToast };
}
