import assert from "node:assert/strict";
import test from "node:test";
import { LoginTakenError, passwordProblem, validPersonName, validWorkEmail } from "../.build/domain/registration.js";
import { authApi } from "../.build/infrastructure/api.js";

test("names allow only Latin and Cyrillic letters", () => {
  for (const name of ["Zoë", "Şule", "Ёлкин", "Әлия"]) assert.ok(validPersonName(name));
  for (const name of ["", "Иван2", "Jean-Luc", "Ли 李", "A B", "🙂"]) assert.equal(validPersonName(name), false);
});

test("work email requires one @ and a domain with a suffix", () => {
  assert.ok(validWorkEmail("anna+work@dept.company.ru"));
  for (const email of ["annacompany.ru", "anna@", "@domain.ru", "anna@domain", "a@@b.ru", "a@b..ru"]) {
    assert.equal(validWorkEmail(email), false);
  }
});

test("password requires both letter cases, a digit and punctuation or a symbol", () => {
  for (const password of ["Abcd1!🙂я", "Пароль٣№", "a".repeat(90) + "Б2#"]) assert.equal(passwordProblem(password), "");
  for (const [password, missing] of [["lower1!", "заглавную"], ["UPPER1.", "строчную"],
    ["Upper!", "цифру"], ["Abcd1!🙂", "8 символов"], ["Ab3 ", "спецсимвол"]]) assert.ok(passwordProblem(password).includes(missing));
});

test("both availability and registration conflicts identify the login field", async t => {
  t.mock.method(globalThis, "fetch", async () => Response.json({message: "Такой логин уже занят"}, {status: 409}));
  await assert.rejects(authApi.checkLogin("alice"), LoginTakenError);
  await assert.rejects(authApi.register({login: "alice"}), LoginTakenError);
});
