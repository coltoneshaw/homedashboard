import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import type { TileSize } from '@/shared/ds';
import { NewsTile } from './NewsTile';
import type { NewsSettings } from './NewsTile';

const settings: NewsSettings = { source: 'local', count: 5, showAge: true };
// With no server the screen's clock stands at 10:05 on 14 December 2026, Chicago (16:05Z).
const headlines = [
  {
    title: 'Council confirms new library hours',
    topic: 'Town',
    publishedAt: '2026-12-14T15:53:00Z',
  },
  {
    title: 'Heavy snow expected by evening',
    topic: 'Weather',
    publishedAt: '2026-12-14T15:25:00Z',
  },
  { title: 'School term dates announced', topic: 'Schools', publishedAt: '2026-12-14T14:05:00Z' },
  { title: 'Bus routes changed', topic: 'Travel', publishedAt: '2026-12-14T13:05:00Z' },
  { title: 'Young inventors win the fair', topic: 'Schools', publishedAt: '2026-12-14T11:05:00Z' },
  { title: 'Farmers market moves indoors', topic: 'Town' },
];
const answer = (list = headlines) => ({
  'GET /news/headlines': () => ({
    connected: true,
    source: 'local',
    headlines: list,
    stale: false,
  }),
});

describe('NewsTile', () => {
  it('shows two headlines and +N more when one cell tall', async () => {
    stubApi(answer());
    renderUi(<NewsTile settings={settings} size="2x1" />);
    expect(await screen.findByText('Council confirms new library hours')).toBeVisible();
    expect(screen.getAllByRole('listitem')).toHaveLength(2);
    expect(screen.getByText('+4 more')).toBeVisible();
    expect(screen.getByText('12 min ago')).toBeVisible();
  });

  it.each<[TileSize, number]>([
    ['1x1', 2],
    ['1x2', 4],
    ['2x2', 4],
    ['3x2', 5],
    ['4x1', 2],
  ])('shows the rows that fit at %s', async (size, rows) => {
    stubApi(answer());
    renderUi(<NewsTile settings={settings} size={size} />);
    expect(await screen.findByText('Council confirms new library hours')).toBeVisible();
    expect(screen.getAllByRole('listitem')).toHaveLength(rows);
  });

  it.each<[TileSize, number, string]>([
    ['1x1', 1, '3'],
    ['1x1', 2, '2'],
    ['2x1', 1, '2'],
  ])('lets the headline wrap at %s with %i story to %s lines', async (size, count, lines) => {
    stubApi(answer());
    renderUi(<NewsTile settings={{ ...settings, count }} size={size} />);
    const headline = await screen.findByText('Council confirms new library hours');
    expect(headline.style.getPropertyValue('--text-line-clamp')).toBe(lines);
  });

  it('drops the age when asked and never names a provider', async () => {
    stubApi(answer());
    renderUi(<NewsTile settings={{ ...settings, showAge: false }} size="2x2" />);
    expect(await screen.findByText('Council confirms new library hours')).toBeVisible();
    expect(screen.queryByText(/min ago/)).toBeNull();
    expect(screen.getAllByText('Town').length).toBeGreaterThan(0);
    // The header names the feed once; a row never repeats it.
    expect(screen.queryByText(/ · /)).toBeNull();
  });

  it('says it is loading', () => {
    stubApi(answer());
    renderUi(<NewsTile settings={settings} size="2x1" />);
    expect(screen.getByText('Loading')).toBeVisible();
  });

  it('says there is nothing when the source has no headlines', async () => {
    stubApi(answer([]));
    renderUi(<NewsTile settings={settings} size="2x1" />);
    expect(await screen.findByText('No headlines right now')).toBeVisible();
  });

  it('says it did not load, with Try again', async () => {
    stubApi({ 'GET /news/headlines': () => refuse(500, 'News is down') });
    renderUi(<NewsTile settings={settings} size="2x1" />);
    expect(await screen.findByText('This did not load')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });
});
