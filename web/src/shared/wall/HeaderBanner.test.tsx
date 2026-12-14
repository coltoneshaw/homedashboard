import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { everydayTheme } from '@/shared/theme/presets';
import type { WallTheme } from '@/shared/theme/themeContext';
import { renderUi } from '@/test/renderUi';
import { HeaderBanner } from './HeaderBanner';

const christmas: WallTheme = {
  ...everydayTheme,
  key: 'christmas',
  name: 'Christmas',
  bannerBg: '#b3202a',
  bannerText: '#ffffff',
  greeting: 'Merry Christmas',
  decoration: 'lights',
};

describe('HeaderBanner', () => {
  it("shows the household's time and date, 12-hour without am or pm", () => {
    renderUi(<HeaderBanner />);
    expect(screen.getByRole('heading', { level: 1, name: '10:05' })).toBeInTheDocument();
    expect(screen.getByText('Monday, December 14')).toBeInTheDocument();
  });

  it('shows the weather, the status and the year', () => {
    renderUi(
      <HeaderBanner
        weatherText="34° and cloudy"
        statusText="18 stars · 2 of 22 jobs done"
        yearLabel="2027 · Intentional"
        yearTo="/goals/year"
      />,
    );
    expect(screen.getByText('34° and cloudy')).toBeInTheDocument();
    expect(screen.getByText('18 stars · 2 of 22 jobs done')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: '2027 · Intentional' })).toHaveAttribute(
      'href',
      '/goals/year',
    );
  });

  it('shows the year as plain text when it goes nowhere', () => {
    renderUi(<HeaderBanner yearLabel="2027 · Intentional" />);
    expect(screen.getByText('2027 · Intentional')).toBeInTheDocument();
    expect(screen.queryByRole('link')).not.toBeInTheDocument();
  });

  it("shows a theme's greeting in place of the status text", () => {
    renderUi(<HeaderBanner weatherText="34° and cloudy" statusText="18 stars" />, {
      wallTheme: christmas,
    });
    expect(screen.getByText('Merry Christmas')).toBeInTheDocument();
    expect(screen.queryByText('18 stars')).not.toBeInTheDocument();
    expect(screen.getByText('34° and cloudy')).toBeInTheDocument();
    expect(screen.getByRole('banner').firstElementChild).toHaveAttribute('data-banner', 'filled');
  });

  it('shows a greeting in a plain header too, when the theme has no banner', () => {
    renderUi(<HeaderBanner statusText="18 stars" />, {
      wallTheme: { ...everydayTheme, greeting: 'Happy birthday, Philip' },
    });
    expect(screen.getByText('Happy birthday, Philip')).toBeInTheDocument();
    expect(screen.queryByText('18 stars')).not.toBeInTheDocument();
    expect(screen.getByRole('banner').firstElementChild).toHaveAttribute('data-banner', 'plain');
  });

  it("follows the household's timezone, not the browser's", () => {
    renderUi(<HeaderBanner />, { session: { timezone: 'Europe/London' } });
    expect(screen.getByRole('heading', { level: 1, name: '4:05' })).toBeInTheDocument();
  });
});
