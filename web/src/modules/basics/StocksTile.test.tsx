import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { NumbersHiddenContext } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { stockQuotes } from '@/test/wireFixtures';
import { StocksTile } from './StocksTile';
import { symbolsOf } from './symbolsOf';
import type { StocksSettings } from './StocksTile';

const settings: StocksSettings = { symbols: 'AAPL\nMSFT', showPrice: true };
const quote = (symbol: string, name: string, price: number, previous: number) => ({
  symbol,
  name,
  price,
  previous,
  change: price - previous,
  changePercent: ((price - previous) / previous) * 100,
  low: previous - 1,
  high: price + 1,
  line: [1, 2, 3, 2, 4],
});
const quotes = [quote('AAPL', 'Apple', 241.3, 238.44), quote('MSFT', 'Microsoft', 438.15, 439.92)];
/**
Matches the element that reads `words` as a whole, when its figures are drawn
apart from the words round them.
*/
const reading = (words: string) => (_: string, element: Element | null) =>
  element?.textContent === words &&
  [...element.children].every((child) => child.textContent !== words);
const answer = (list = quotes) => ({
  'GET /stocks/quotes': () => ({ connected: true, quotes: list, stale: false }),
});

describe('symbolsOf', () => {
  it('tidies, de-duplicates and keeps six', () => {
    expect(symbolsOf(' aapl\n\nmsft, AAPL\nvti\na\nb\nc\nd')).toEqual([
      'AAPL',
      'MSFT',
      'VTI',
      'A',
      'B',
      'C',
    ]);
  });
});

describe('StocksTile', () => {
  it('is symbol and change when one across, with a sign and an arrow', async () => {
    stubApi(answer());
    renderUi(<StocksTile settings={settings} size="1x1" />);
    expect(await screen.findByText('AAPL')).toBeVisible();
    expect(screen.getByText('+1.2%')).toBeVisible();
    expect(screen.getByText('-0.4%')).toBeVisible();
    expect(screen.getByLabelText('down')).toBeVisible();
    expect(screen.queryByText('$241.30')).toBeNull();
  });

  it('adds the dollar price at 2 across', async () => {
    stubApi(answer());
    renderUi(<StocksTile settings={settings} size="2x1" />);
    expect(await screen.findByText('$241.30')).toBeVisible();
    expect(screen.getByText('$438.15')).toBeVisible();
  });

  it('lists the symbols with their changes at 1 across and 2 down', async () => {
    stubApi(answer());
    renderUi(<StocksTile settings={settings} size="1x2" />);
    expect(await screen.findByText('AAPL')).toBeVisible();
    expect(screen.getByText('+1.2%')).toBeVisible();
  });

  it('leaves the price out when asked', async () => {
    stubApi(answer());
    renderUi(<StocksTile settings={{ ...settings, showPrice: false }} size="2x1" />);
    expect(await screen.findByText('AAPL')).toBeVisible();
    expect(screen.queryByText('$241.30')).toBeNull();
  });

  it.each<TileSize>(['2x2', '3x2'])('is a ruled table with names and lines at %s', async (size) => {
    stubApi(answer());
    renderUi(<StocksTile settings={settings} size={size} />);
    expect(await screen.findByText('Apple')).toBeVisible();
    expect(screen.getByRole('columnheader', { name: 'Today' })).toBeVisible();
    expect(screen.getAllByRole('img', { name: /today/ })).toHaveLength(2);
    expect(screen.getByText(reading('+$2.86 today'))).toBeVisible();
  });

  it('adds the day range and yesterday at 3 across and 2 down', async () => {
    stubApi(answer());
    renderUi(<StocksTile settings={settings} size="3x2" />);
    expect(await screen.findByText(reading('Yesterday $238.44'))).toBeVisible();
    expect(screen.getByRole('columnheader', { name: 'Day range' })).toBeVisible();
  });

  it('hides its prices and changes when the numbers are hidden', async () => {
    stubApi(answer());
    renderUi(
      <NumbersHiddenContext value={true}>
        <StocksTile settings={settings} size="3x2" />
      </NumbersHiddenContext>,
    );
    expect(await screen.findByText('Apple')).toBeVisible();
    expect(screen.queryByText(/\$|%/)).toBeNull();
    expect(screen.getAllByRole('img', { name: 'Hidden' }).length).toBeGreaterThan(0);
  });

  it('asks for the symbols typed', async () => {
    let asked = '';
    stubApi({
      'GET /stocks/quotes': (request) => {
        asked = request.query.get('symbols') ?? '';
        return stockQuotes({ quotes });
      },
    });
    renderUi(<StocksTile settings={settings} size="2x1" />);
    await screen.findByText('AAPL');
    expect(asked).toBe('AAPL,MSFT');
  });

  it('says it is loading', () => {
    stubApi(answer());
    renderUi(<StocksTile settings={settings} size="2x1" />);
    expect(screen.getByText('Loading')).toBeVisible();
  });

  it('says there are no symbols when none came back', async () => {
    stubApi(answer([]));
    renderUi(<StocksTile settings={settings} size="2x1" />);
    expect(await screen.findByText('No symbols yet')).toBeVisible();
  });

  it('says it did not load, with Try again', async () => {
    stubApi({ 'GET /stocks/quotes': () => refuse(500, 'Prices are down') });
    renderUi(<StocksTile settings={settings} size="2x1" />);
    expect(await screen.findByText('This did not load')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });
});
