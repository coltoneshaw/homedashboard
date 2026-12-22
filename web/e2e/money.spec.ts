import { expect } from "@playwright/test";
import type { MoneyBudget } from "../src/lib/wire";
import { test } from "./wall";

// Money on the real binary: the page is the parents' alone, and what it
// shows is shares and words, never an amount. A component test answers with
// fixtures; only here is the real server's answer (an empty budget, a year
// with nothing kept) drawn. Screenshots go to test-results for the board
// check at wall, laptop and phone size.

const sizes = [
  { name: "wall", width: 1920, height: 1080 },
  { name: "laptop", width: 1366, height: 768 },
  { name: "phone", width: 390, height: 844 },
] as const;

test("a wall with nobody signed in is not given the budget", async ({
  page,
}) => {
  const budget = await page.request.get("/api/v1/money/budget");
  expect(budget.ok()).toBe(true);
  // A category is the parents' alone until one of them says. The seed gives
  // the Emergency fund to everyone, and nothing else.
  const body = (await budget.json()) as MoneyBudget;
  expect(body.categories.map((c) => c.name)).toEqual(["Emergency fund"]);
});

for (const size of sizes) {
  test(`a parent opens Money at ${size.name} size and no amount is shown`, async ({
    page,
    asParent,
  }, info) => {
    expect(asParent).toBeUndefined();
    await page.setViewportSize({ width: size.width, height: size.height });
    await page.goto("/money");
    await expect(page.getByRole("heading", { name: /^Money/ })).toBeVisible();
    await page.screenshot({
      path: info.outputPath(`money-${size.name}.png`),
      fullPage: true,
    });
    // Percentages and words only: no currency sign, no figure with cents.
    const text = await page.locator("body").innerText();
    expect(text).not.toMatch(/[$£€]\s?\d/);
    expect(text).not.toMatch(/\d[\d,]*\.\d{2}\b/);
  });
}

test("the wall with nobody signed in reads the budget as shares, never an amount", async ({
  page,
}) => {
  const budget = await page.request.get("/api/v1/money/budget");
  expect(budget.ok()).toBe(true);
  expect(JSON.stringify(await budget.json())).not.toMatch(
    /amounts|milli|cents/i,
  );
});

test("a parent reads the budget with its amounts", async ({
  page,
  asParent,
}) => {
  expect(asParent).toBeUndefined();
  const budget = await page.request.get("/api/v1/money/budget");
  expect(budget.ok()).toBe(true);
  const body = (await budget.json()) as MoneyBudget;
  expect(body.month).toMatch(/^\d{4}-\d{2}-01$/);
  expect(body.day).toBeGreaterThan(0);
  expect(body.days).toBeGreaterThanOrEqual(28);
  expect(body.gone).toBe(Math.floor((body.day * 100) / body.days));
  expect(body.spending[0]).toHaveProperty("spentCents");
  // Signed out again, the same wall is back to shares.
  const out = await page.request.delete("/api/v1/session/pin");
  expect(out.ok()).toBe(true);
  const after = await page.request.get("/api/v1/money/budget");
  expect(JSON.stringify(await after.json())).not.toMatch(
    /amounts|milli|cents/i,
  );
});
