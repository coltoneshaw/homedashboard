import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Banner } from './Banner';
import { everydayTheme } from './presets';
import type { WallTheme } from './themeContext';

const christmas: WallTheme = {
  ...everydayTheme,
  key: 'christmas',
  shadow: '#0b3d1e',
  bannerBg: '#b3202a',
  bannerText: '#ffffff',
  greeting: 'Merry Christmas',
};

describe('Banner', () => {
  it('leaves the wall header plain on an everyday day', () => {
    renderUi(<Banner size="header">10:05</Banner>);
    const banner = screen.getByText('10:05');
    expect(banner).toHaveAttribute('data-banner', 'plain');
    expect(banner.style.getPropertyValue('--banner-bg')).toBe('');
  });

  it("fills the wall header with the active theme's banner", () => {
    renderUi(<Banner size="header">10:05</Banner>, { wallTheme: christmas });
    const banner = screen.getByText('10:05');
    expect(banner).toHaveAttribute('data-banner', 'filled');
    expect(banner.style.getPropertyValue('--banner-bg')).toBe('#b3202a');
    expect(banner.style.getPropertyValue('--banner-text')).toBe('#ffffff');
  });

  it('previews a given theme in Admin, with its own shadow', () => {
    renderUi(
      <Banner size="preview" theme={christmas}>
        Merry Christmas
      </Banner>,
      { theme: 'admin' },
    );
    const banner = screen.getByText('Merry Christmas');
    expect(banner).toHaveAttribute('data-banner', 'filled');
    expect(banner.style.getPropertyValue('--banner-bg')).toBe('#b3202a');
    expect(banner.style.getPropertyValue('--banner-shadow')).toBe('#0b3d1e');
  });

  it("previews a theme with no banner on the theme's ground", () => {
    renderUi(
      <Banner size="preview" theme={everydayTheme}>
        Everyday
      </Banner>,
      { theme: 'admin' },
    );
    const banner = screen.getByText('Everyday');
    expect(banner).toHaveAttribute('data-banner', 'filled');
    expect(banner.style.getPropertyValue('--banner-bg')).toBe('#f2f0fa');
  });
});
