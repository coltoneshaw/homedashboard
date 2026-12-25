import { Box, Group, Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { IconArrowDownRight, IconArrowUpRight } from '@tabler/icons-react';
import { WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Figure, Icon, MoreLine, Text, tileSpan, useDropsWhenCut } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { formatDollars } from '@/lib/money';
import type { StockQuote } from '@/lib/wire';
import classes from './StocksTile.module.css';
import { symbolsOf } from './symbolsOf';
import { useQuotes } from './useFeeds';

/**
What a parent sets on a stocks tile: one symbol on each line.
*/
export interface StocksSettings {
  symbols: string;
  showPrice: boolean;
}

const dollars = (value: number) => formatDollars(value, { cents: true });
const signed = (value: number, text: string) => `${value < 0 ? '-' : '+'}${text}`;
const percent = (value: number) => signed(value, `${Math.abs(value).toFixed(1)}%`);
const amount = (value: number) => signed(value, dollars(Math.abs(value)));

/**
Today's line: a small drawing of the price through the day. It takes the
color of the text round it.
*/
function Line({
  points,
  isUp,
  width,
}: {
  points: readonly number[];
  isUp: boolean;
  width: number;
}) {
  if (points.length < 2) return <Box w={width} />;
  const low = Math.min(...points);
  const span = Math.max(...points) - low || 1;
  const step = width / (points.length - 1);
  const path = points
    .map((point, at) => `${at === 0 ? 'M' : 'L'}${at * step},${36 - ((point - low) / span) * 32}`)
    .join(' ');
  return (
    <Text component="span" tone={isUp ? 'plain' : 'attention'} lh={0}>
      <svg
        width={width}
        height={40}
        viewBox={`0 0 ${width} 40`}
        role="img"
        aria-label={isUp ? 'Rising today' : 'Falling today'}
      >
        <path
          d={path}
          fill="none"
          stroke="currentColor"
          strokeWidth={3}
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </svg>
    </Text>
  );
}

function StocksFace({
  quotes,
  size,
  settings,
}: {
  quotes: readonly StockQuote[];
  size: TileSize;
  settings: StocksSettings;
}) {
  const isPhone = useMediaQuery('(max-width: 48em)');
  const span = tileSpan(size);
  const cols = isPhone ? 1 : span.cols;
  const rows = span.rows;
  const isRich = rows >= 2 && cols >= 2;
  const isDetail = cols >= 3 && rows >= 2;
  const hasPrice = settings.showPrice && cols >= 2;
  let limit = 6;
  if (isRich || rows === 1) limit = 4;
  let columns = hasPrice ? classes['priced'] : classes['plain'];
  let heads: string[] = [];
  if (isDetail) {
    columns = classes['detail'];
    heads = ['Symbol', 'Today', 'Price', 'Change', 'Day range'];
  } else if (isRich) {
    columns = classes['rich'];
    heads = ['Symbol', 'Today', 'Price', 'Change'];
  }
  const asked = quotes.slice(0, isPhone ? 6 : limit);
  // A tile with less height than its rows give up the last rows whole, one at a time.
  const { ref, level } = useDropsWhenCut<HTMLDivElement>(
    `${asked.map((quote) => quote.symbol).join(',')}/${columns ?? ''}/${String(isRich)}`,
    Math.max(0, asked.length - 1),
  );
  const shown = asked.slice(0, asked.length - level);
  return (
    <Stack ref={ref} gap={0} flex={1} mih={0} role="table" aria-label="Stock prices">
      {heads.length > 0 ? (
        <Box role="row" pb="xs" className={`${classes['table']} ${columns}`}>
          {heads.map((head, at) => (
            <Text
              key={head}
              role="columnheader"
              size="xs"
              tone="quiet"
              ta={at === 2 || at === 3 ? 'right' : 'left'}
            >
              {head}
            </Text>
          ))}
        </Box>
      ) : null}
      {shown.map((quote, at) => {
        const isUp = quote.change >= 0;
        return (
          <Box
            key={quote.symbol}
            role="row"
            py="xs"
            className={`${classes['table']} ${columns} ${at > 0 || heads.length > 0 ? classes['ruled'] : ''}`}
          >
            <Stack gap={0} role="cell">
              <Text kind="strong" size={isRich ? 'xl' : 'md'}>
                {quote.symbol}
              </Text>
              {isRich ? (
                <Text size="sm" tone="quiet" truncate="end">
                  {quote.name}
                </Text>
              ) : null}
            </Stack>
            {isRich ? (
              <Box role="cell">
                <Line points={quote.line} isUp={isUp} width={isDetail ? 56 : 80} />
              </Box>
            ) : null}
            {hasPrice ? (
              <Text
                role="cell"
                size={isRich && !isDetail ? 'lg' : 'md'}
                ta="right"
                {...(isRich ? { kind: 'strong' as const } : {})}
              >
                <Figure value={dollars(quote.price)} />
              </Text>
            ) : null}
            <Stack gap={0} align="flex-end" role="cell">
              <Group gap="xs" wrap="nowrap" justify="flex-end">
                <Icon
                  of={isUp ? IconArrowUpRight : IconArrowDownRight}
                  label={isUp ? 'up' : 'down'}
                />
                <Text
                  kind="strong"
                  size={isRich && !isDetail ? 'lg' : 'md'}
                  tone={isUp ? 'plain' : 'attention'}
                >
                  <Figure value={percent(quote.changePercent)} />
                </Text>
              </Group>
              {isRich ? (
                <Text size={isDetail ? 'xs' : 'sm'} tone="quiet" className={classes['cell']}>
                  <Figure value={amount(quote.change)} /> today
                </Text>
              ) : null}
            </Stack>
            {isDetail ? (
              <Stack gap={0} role="cell">
                <Text size="xs" className={classes['cell']}>
                  <Figure value={dollars(quote.low)} /> – <Figure value={dollars(quote.high)} />
                </Text>
                <Text size="xs" tone="quiet" className={classes['cell']}>
                  Yesterday <Figure value={dollars(quote.previous)} />
                </Text>
              </Stack>
            ) : null}
          </Box>
        );
      })}
      {quotes.length > shown.length ? (
        <MoreLine
          count={quotes.length - shown.length}
          total={quotes.length}
          noun="stocks"
          singular="stock"
        />
      ) : null}
      {isRich ? (
        <Text size="xs" tone="quiet" mt="auto" pt="xs">
          Prices can be a few minutes behind. Closed markets show the last close.
        </Text>
      ) : null}
    </Stack>
  );
}

/**
The stocks tile: a few symbols, each with its price and how far it moved
today, in a ruled table.
*/
export function StocksTile({ settings, size }: WidgetProperties<StocksSettings>) {
  const query = useQuotes(symbolsOf(settings.symbols));
  return (
    <WidgetTile
      label="Stocks"
      hint="Today"
      query={query}
      isEmpty={(stocks) => stocks.quotes.length === 0}
      emptyTitle="No symbols yet"
      emptyDetail="A parent adds a few symbols in the tile settings."
    >
      {(stocks) => <StocksFace quotes={stocks.quotes} size={size} settings={settings} />}
    </WidgetTile>
  );
}

const previewQuotes: StockQuote[] = [
  ['AAPL', 'Apple', 241.3, 238.44, [4, 5, 4, 6, 7, 6, 8, 9]],
  ['MSFT', 'Microsoft', 438.15, 439.92, [8, 7, 8, 6, 6, 5, 5, 4]],
  ['VTI', 'Total market fund', 289.02, 287.01, [3, 4, 4, 5, 5, 6, 7, 7]],
  ['NVDA', 'Nvidia', 134.77, 130.85, [2, 3, 3, 5, 6, 8, 8, 9]],
].map(([symbol, name, price, previous, line]) => {
  const change = (price as number) - (previous as number);
  return {
    symbol: symbol as string,
    name: name as string,
    price: price as number,
    previous: previous as number,
    change,
    changePercent: (change / (previous as number)) * 100,
    low: (previous as number) - 1,
    high: (price as number) + 1,
    line: line as number[],
  };
});

/**
The stocks tile with made-up prices, for the gallery.
*/
export function StocksPreview({ size = '2x2' }: { size?: TileSize }) {
  return (
    <WidgetTile label="Stocks" hint="Today">
      <StocksFace quotes={previewQuotes} size={size} settings={{ symbols: '', showPrice: true }} />
    </WidgetTile>
  );
}
