import { Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { useNow, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { ListRow, RowList, rowsForSize, Text, tileSpan, useDropsWhenCut } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import type { NewsHeadline } from '@/lib/wire';
import { ageOf, sourceName } from './newsSources';
import { useHeadlines } from './useFeeds';

/**
What a parent sets on a news tile.
*/
export interface NewsSettings {
  source: string;
  count: number;
  showAge: boolean;
}

/**
How many headlines the tile has room for: two when one cell tall, five when
taller (four when one across), and every one asked for on a phone, where the
tile grows to fit.
*/
function useFit(size: TileSize, count: number): number {
  const isPhone = useMediaQuery('(max-width: 48em)');
  if (isPhone) return count;
  const { cols, rows } = tileSpan(size);
  const fit = rowsForSize(size, [2, 5]);
  // Two across and narrower wrap a headline onto a second line: one row fewer.
  return Math.max(1, Math.min(count, rows > 1 && cols <= 2 ? Math.min(fit, 4) : fit));
}

function NewsFace({
  headlines,
  size,
  settings,
  now,
}: {
  headlines: readonly NewsHeadline[];
  size: TileSize;
  settings: NewsSettings;
  now: number;
}) {
  const fit = useFit(size, settings.count);
  const asked = headlines.slice(0, fit);
  // A tile with less height than its rows give up the last rows whole, one at a time.
  const { ref, level } = useDropsWhenCut<HTMLDivElement>(
    `${asked.map((line) => line.title).join('|')}/${String(settings.showAge)}`,
    Math.max(0, asked.length - 1),
  );
  const shown = asked.slice(0, asked.length - level);
  const { cols, rows } = tileSpan(size);
  // One cell showing one story has room for a third line before the ellipsis.
  const lineClamp = cols === 1 && rows === 1 && shown.length === 1 ? 3 : 2;
  let bodySize: 'md' | 'lg' | 'xl' = 'md';
  if (cols >= 3 && rows >= 2) bodySize = 'xl';
  else if (cols >= 3) bodySize = 'lg';
  return (
    <Stack ref={ref} gap="xs" flex={1} mih={0}>
      <RowList label="Headlines" total={headlines.length} isRuled>
        {shown.map((line) => (
          <ListRow
            key={line.title}
            // The header names the feed: the row says only its section, and is never cut.
            name={
              line.topic === undefined || line.topic === ''
                ? sourceName(settings.source)
                : line.topic
            }
            nameWraps
            value={
              settings.showAge && line.publishedAt ? (
                <Text size="xs" tone="quiet">
                  {ageOf(line.publishedAt, now)}
                </Text>
              ) : undefined
            }
          >
            <Text kind="strong" size={bodySize} lineClamp={lineClamp}>
              {line.title}
            </Text>
          </ListRow>
        ))}
      </RowList>
    </Stack>
  );
}

/**
The news tile: the newest headlines from one source. More fit as it grows.
*/
export function NewsTile({ settings, size }: WidgetProperties<NewsSettings>) {
  const query = useHeadlines(settings.source, settings.count);
  const { at } = useNow();
  return (
    <WidgetTile
      label="News"
      hint={sourceName(settings.source)}
      query={query}
      isEmpty={(news) => news.headlines.length === 0}
      emptyTitle="No headlines right now"
      emptyDetail="The source has nothing new. Check back soon."
    >
      {(news) => <NewsFace headlines={news.headlines} size={size} settings={settings} now={at} />}
    </WidgetTile>
  );
}

const previewAt = Date.UTC(2026, 11, 14, 16, 0);
const previewRows: readonly (readonly [string, string, string])[] = [
  ['Council confirms new library hours from January', 'Town', '2026-12-14T15:48:00Z'],
  ['Heavy snow expected across the region by evening', 'Weather', '2026-12-14T15:20:00Z'],
  ['School term dates for next year are announced', 'Schools', '2026-12-14T14:55:00Z'],
  ['Bus routes changed while the bridge is repaired', 'Travel', '2026-12-14T13:50:00Z'],
  ['Young inventors win the county science fair', 'Schools', '2026-12-14T12:45:00Z'],
];
const previewHeadlines: NewsHeadline[] = previewRows.map(([title, topic, publishedAt]) => ({
  title,
  topic,
  publishedAt,
}));

/**
The news tile with made-up headlines, for the gallery.
*/
export function NewsPreview({ size = '2x2' }: { size?: TileSize }) {
  return (
    <WidgetTile label="News" hint="Local">
      <NewsFace
        headlines={previewHeadlines}
        size={size}
        settings={{ source: 'local', count: 5, showAge: true }}
        now={previewAt}
      />
    </WidgetTile>
  );
}
