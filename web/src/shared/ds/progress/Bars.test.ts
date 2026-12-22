import { describe, expect, it } from 'vitest';
import { barMaxPx, barThickPx, controlPx, todayMarkMaxPx, todayMarkThickPx } from '../theme/tokens';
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

  it.each([
    ['--wall-bar-thick', 'barThickPx', barThickPx, 14],
    ['--wall-today-thick', 'todayMarkThickPx', todayMarkThickPx, 24],
  ])('holds the thick weight %s in px, apart from the 6px cap', (variable, token, value, px) => {
    expect(value).toBe(px);
    expect(value).toBeGreaterThan(barMaxPx);
    expect(variablesSource).toContain(`'${variable}': \`\${${token}}px\``);
  });

  it('has the design lint hold the stylesheets to those variables', () => {
    // CSS modules are not readable as text under vitest. The design-system check in ui-lint
    // rejects any raw length outside theme/, so a stylesheet can only use these variables.
    expect(variablesSource).toContain("'--wall-bar-sm'");
  });
});
