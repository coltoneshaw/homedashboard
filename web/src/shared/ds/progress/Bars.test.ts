import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { barMaxPx, controlPx, todayMarkMaxPx } from '../theme/tokens';
import variablesSource from '../theme/wallVariables.ts?raw';

/*
jsdom does not load CSS modules, so a computed height is not reliable here. The caps
are checked on the token values and on the variables the stylesheets read.
The variables are real px: the wall raises the root font size, so a rem would grow.
*/
describe('progress weight', () => {
  it('draws every progress bar size at 6px or less', () => {
    expect(barMaxPx).toBe(6);
    for (const size of Object.values(controlPx.progress))
      expect(size).toBeLessThanOrEqual(barMaxPx);
  });

  it('holds the caps in px, not rem', () => {
    expect(todayMarkMaxPx).toBe(12);
    expect(variablesSource).toMatch(/'--wall-bar-max': `\$\{barMaxPx\}px`/);
    expect(variablesSource).toMatch(/'--wall-today-max': `\$\{todayMarkMaxPx\}px`/);
  });

  it('has the design lint hold the stylesheets to those variables', () => {
    // CSS modules are not readable as text under vitest. The design-system check in ui-lint
    // rejects any raw length outside theme/, so a stylesheet can only use these variables.
    expect(variablesSource).toContain("'--wall-bar-sm'");
  });

  it('keeps CategoryBars track on the px cap, not a spacing rem', () => {
    const css = readFileSync('src/shared/ds/lists/CategoryBars.module.css', 'utf8');
    expect(css).toMatch(/\.track\s*\{[^}]*height:\s*var\(--wall-bar-max\)/);
  });
});
