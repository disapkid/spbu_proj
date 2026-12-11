import { createHash } from "node:crypto";
import { copyFileSync, mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL(".", import.meta.url));
const dist = join(root, "dist");
const source = join(root, "src");
const compiled = join(root, ".build");
const files = readdirSync(source, { recursive: true, withFileTypes: true })
  .filter(entry => entry.isFile() && entry.name.endsWith(".ts"))
  .map(entry => relative(source, join(entry.parentPath, entry.name)).replace(/\.ts$/, ".js"))
  .sort();
const assets = files.map(name => ({ name, path: join(compiled, name) }));
assets.push({ name: "styles.css", path: join(source, "styles.css") });

const hash = createHash("sha256");
for (const asset of assets) {
  hash.update(asset.name).update("\0").update(readFileSync(asset.path)).update("\0");
}
const prefix = "./assets/" + hash.digest("hex").slice(0, 16) + "/";
for (const asset of assets) {
  const target = join(dist, prefix, asset.name);
  mkdirSync(dirname(target), { recursive: true });
  copyFileSync(asset.path, target);
}
const html = readFileSync(join(root, "index.html"), "utf8")
  .replace('href="./styles.css"', `href="${prefix}styles.css"`)
  .replace('src="./main.js"', `src="${prefix}main.js"`);
writeFileSync(join(dist, "index.html"), html);
