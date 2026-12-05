import { copyFileSync } from "node:fs";

copyFileSync(new URL("./index.html", import.meta.url), new URL("./dist/index.html", import.meta.url));
copyFileSync(new URL("./src/styles.css", import.meta.url), new URL("./dist/styles.css", import.meta.url));
