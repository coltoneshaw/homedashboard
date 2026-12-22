/// <reference types="node" />
import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { presets } from './presets';
import { phoneTypePx } from './tokens';
import { wallVariables } from './wallVariables';
import { createWallTheme } from './wallTheme';

const source = (file: string) => readFileSync(new URL(file, import.meta.url), 'utf8');
const phoneTypeCss = source('./phoneType.module.css');
const textCss = source('./components/Text.module.css');

/**
Each role, the variable that carries its token, and the rule that draws it.
*/
const roles = {
  pageTitle: {
    variable: '--wall-type-page-title',
    css: phoneTypeCss,
    selector: '.pageTitle.pageTitle',
  },
  itemName: {
    variable: '--wall-type-item-name',
    css: phoneTypeCss,
    selector: '.itemName.itemName',
  },
  bigNumber: {
    variable: '--wall-type-big-number',
    css: phoneTypeCss,
    selector: '.bigNumber.bigNumber',
  },
  body: { variable: '--wall-type-body', css: phoneTypeCss, selector: '.body.body' },
  label: { variable: '--wall-type-label', css: textCss, selector: ".root[data-variant='label']" },
} as const;

describe('phone type scale', () => {
  const [preset] = presets;
  if (!preset) throw new Error('no presets');
  const theme = createWallTheme(preset);
  const resolved = wallVariables({ other: { preset } } as never);

  for (const [role, { variable, css, selector }] of Object.entries(roles)) {
    it(`draws ${role} at its token below the phone breakpoint`, () => {
      const px = phoneTypePx[role as keyof typeof phoneTypePx];
      expect((resolved as { variables: Record<string, string> }).variables[variable]).toBe(
        `calc(${px / 16}rem * var(--mantine-scale))`,
      );
      const media = css.slice(css.indexOf('@media (max-width: 48em)'));
      expect(media).toContain(selector);
      const rule = media.slice(media.indexOf(selector));
      expect(rule.slice(0, rule.indexOf('}'))).toContain(`font-size: var(${variable})`);
    });
  }

  it('leaves the wall sizes alone above the breakpoint', () => {
    expect(theme.headings?.sizes?.h1?.fontSize).toContain('3.5rem');
  });
});
