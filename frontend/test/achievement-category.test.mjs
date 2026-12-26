import assert from "node:assert/strict";
import test from "node:test";
import { achievementCategories, searchAchievementCategories } from "../.build/domain/achievement-category.js";

function matchingCodes(query) {
  return searchAchievementCategories(query).map(category => category.code);
}

test("a blank query lists all categories in catalog order", () => {
  assert.deepEqual(matchingCodes("  \t"), [
    "10051", "10053", "60011", "60017", "70073", "7006.1", "7006.2",
    "7006.3", "7006.4", "7006.5", "7006.6", "7006.7", "1005", "1025",
  ]);
  assert.deepEqual(searchAchievementCategories(""), achievementCategories);
  for (const category of achievementCategories) assert.ok(category.hint.trim());
});

test("category codes retain the dot and descriptions remain separate from names", () => {
  assert.deepEqual(matchingCodes("7006.1"), ["7006.1"]);
  const [teaching] = searchAchievementCategories("1025");
  assert.equal(teaching.name, "Учебная работа");
  assert.match(teaching.hint, /^Перечень учебных дисциплин, .* номер протокола заседания ГЭК\.$/);
});

test("the unnamed category is searchable by its description hint", () => {
  const matches = searchAchievementCategories("вкр");
  assert.equal(matches.length, 1);
  assert.equal(matches[0].code, "1005");
  assert.equal(matches[0].name, "");
  assert.match(matches[0].hint, /^Ссылка на официально опубликованное положение о конкурсе/);
});

test("all search terms must match across code, name and hint regardless of case, order and ё", () => {
  assert.deepEqual(matchingCodes("СЕМИНАР"), ["10053"]);
  assert.deepEqual(matchingCodes("учЁных"), ["7006.1", "7006.2"]);
  assert.deepEqual(matchingCodes("  учЁных  7006\tсрочность "), ["7006.2"]);
  assert.deepEqual(matchingCodes("7006.1 срочность"), []);
});
