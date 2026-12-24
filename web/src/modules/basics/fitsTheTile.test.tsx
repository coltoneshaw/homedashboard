import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { ClockTile } from './ClockTile';
import { StocksTile } from './StocksTile';

/*
jsdom has no layout, so the room a tile has is drawn here: a column is
`room` tall, and what it holds is as tall as what is drawn in it (`needs`).
A column that holds more than its room is cut, and gives something up.
*/
function layout(room: number, needs: (column: HTMLElement) => number) {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(room);
  vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return needs(this);
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

describe('a tile with less height than its face', () => {
  it.each([
    { room: 400, daylight: true, date: true },
    { room: 100, daylight: false, date: true },
    { room: 60, daylight: false, date: false },
  ])('the clock at room $room keeps daylight $daylight and date $date', async (expected) => {
    stubApi({
      'GET /sun': () => ({
        configured: true,
        sunrise: '2026-12-14T13:18:00Z',
        sunset: '2026-12-14T22:21:00Z',
      }),
    });
    layout(expected.room, (column) => {
      const words = column.textContent ?? '';
      return 40 + (words.includes('Monday') ? 40 : 0) + (words.includes('Daylight') ? 40 : 0);
    });
    renderUi(
      <ClockTile settings={{ hours: '12', showSeconds: false, showDate: true }} size="1x2" />,
    );
    expect(await screen.findByText('10:05')).toBeVisible();
    expect(screen.queryByText(/Daylight left/) !== null).toBe(expected.daylight);
    expect(screen.queryByText('Monday') !== null).toBe(expected.date);
  });

  it.each([
    { room: 1000, rows: 4 },
    { room: 130, rows: 3 },
    { room: 10, rows: 1 },
  ])('stocks at room $room draw $rows whole rows', async ({ room, rows }) => {
    const quote = (symbol: string) => ({
      symbol,
      name: symbol,
      price: 10,
      previous: 9,
      change: 1,
      changePercent: 11,
      low: 8,
      high: 11,
      line: [1, 2, 3],
    });
    stubApi({
      'GET /stocks/quotes': () => ({
        connected: true,
        quotes: ['AAPL', 'MSFT', 'VTI', 'NVDA'].map(quote),
        stale: false,
      }),
    });
    layout(room, (column) => column.querySelectorAll(':scope > [role="row"]').length * 40);
    renderUi(
      <StocksTile settings={{ symbols: 'AAPL\nMSFT\nVTI\nNVDA', showPrice: true }} size="2x1" />,
    );
    expect(await screen.findByText('AAPL')).toBeVisible();
    expect(screen.getAllByRole('row')).toHaveLength(rows);
  });
});
