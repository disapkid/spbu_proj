import type { FacultyProfile } from "../domain/faculty-profile.js";
import { getElement } from "./dom.js";

export function mountAccount(profile: FacultyProfile, signOut: () => void): void {
  for (const [field, value] of Object.entries(profile)) {
    document.querySelectorAll(`[data-profile="${field}"]`).forEach((element) => {
      element.textContent = value;
    });
  }

  const portrait = getElement("faculty-portrait", HTMLImageElement);
  portrait.addEventListener("load", () => {
    portrait.hidden = false;
  });
  portrait.hidden = portrait.naturalWidth === 0;

  getElement("signout-btn", HTMLButtonElement).addEventListener("click", signOut);
}
