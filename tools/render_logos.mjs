// Rasterise assets/logos/*.svg to internal/assets/logos/*.png (transparent
// background, 320x320, logo centred with a small margin).
//
// Usage: node tools/render_logos.mjs
// Needs Playwright with a Chromium browser (`npm i playwright` elsewhere if
// it is not already available globally).
import { readdirSync, readFileSync, mkdirSync } from "node:fs";
import { join, dirname, basename } from "node:path";
import { fileURLToPath } from "node:url";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const { chromium } = require("playwright");

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const src = join(root, "assets", "logos");
const out = join(root, "internal", "assets", "logos");
const SIZE = 320;
const MARGIN = 10;

mkdirSync(out, { recursive: true });
const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: SIZE, height: SIZE } });
for (const f of readdirSync(src).filter((f) => f.endsWith(".svg")).sort()) {
  const svg = readFileSync(join(src, f), "utf8");
  await page.setContent(
    `<html><body style="margin:0;background:transparent">` +
      `<div style="width:${SIZE}px;height:${SIZE}px;display:flex;align-items:center;justify-content:center">` +
      `<div style="width:${SIZE - 2 * MARGIN}px;height:${SIZE - 2 * MARGIN}px">${svg.replace(
        "<svg ",
        '<svg width="100%" height="100%" ',
      )}</div></div></body></html>`,
  );
  const name = basename(f, ".svg") + ".png";
  await page.screenshot({ path: join(out, name), omitBackground: true });
  console.log("rendered", name);
}
await browser.close();
