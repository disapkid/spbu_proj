export interface Registration {
  login: string;
  password: string;
  name: string;
  surname: string;
  email: string;
}

export class LoginTakenError extends Error {}

export function validPersonName(value: string): boolean {
  const name = value.normalize("NFC");
  return /^\p{L}+$/u.test(name) && /^[\p{Script=Latin}\p{Script=Cyrillic}]+$/u.test(name);
}

export function validWorkEmail(value: string): boolean {
  return /^[^\s@]+@[^\s@.]+(?:\.[^\s@.]+)+$/u.test(value);
}

const passwordRules = [
  { pattern: /\p{Lu}/u, label: "заглавную букву" },
  { pattern: /\p{Ll}/u, label: "строчную букву" },
  { pattern: /\p{Nd}/u, label: "цифру" },
  { pattern: /[\p{P}\p{S}]/u, label: "спецсимвол" },
];

const minPasswordLength = 8;
export const passwordRequirements = `Минимум ${minPasswordLength} символов. Добавьте ` + passwordRules.map(rule => rule.label).join(", ") + " (например, ! или #).";

export function passwordProblem(value: string): string {
  const missing = passwordRules.filter(rule => !rule.pattern.test(value));
  const problems: string[] = [];
  if ([...value].length < minPasswordLength) problems.push(`Введите не менее ${minPasswordLength} символов.`);
  if (missing.length) problems.push("Добавьте " + missing.map(rule => rule.label).join(", ") + ".");
  return problems.join(" ");
}
