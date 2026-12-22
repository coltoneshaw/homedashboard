import { Box, Stack } from '@mantine/core';
import { WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import {
  Figure,
  limitFill,
  limitMark,
  ListRow,
  RowList,
  rowsForSize,
  Text,
  tileSpan,
} from '@/shared/ds';
import type { MoneyBudget, MoneyCategory } from '@/lib/wire';
import { amountWords } from './amounts';
import { categoryWords, limitCounts } from './budgetFacts';
import { byAttention } from './budgetWords';
import { Big, ThinBar } from './parts';
import { useBudget } from './useBudget';

const SCALE = 120;

function CategoryRow({
  category,
  gone,
  withWords,
}: {
  category: MoneyCategory;
  gone: number;
  withWords: boolean;
}) {
  const amounts = amountWords(category.amounts);
  return (
    <ListRow
      name={category.name}
      {...(withWords ? { detail: categoryWords(category.percent, gone) } : {})}
      value={
        <Text size="md" kind="strong">
          {amounts === undefined ? `${category.percent}%` : <Figure value={amounts} />}
        </Text>
      }
    >
      <Box pt="xs">
        <ThinBar
          value={category.percent}
          scale={SCALE}
          color={limitFill(category.percent)}
          marks={[
            { at: gone, color: 'currentColor' },
            { at: 100, color: limitMark },
          ]}
          label={`${category.name}: ${category.percent} percent of its limit`}
        />
      </Box>
    </ListRow>
  );
}

function Worst({ data, worst }: { data: MoneyBudget; worst: MoneyCategory }) {
  const worstAmounts = amountWords(worst.amounts);
  const { over, close } = limitCounts(data.categories);
  return (
    <Stack flex={1} gap="xs" justify="space-between" mih={0}>
      <Text size="md" kind="strong">
        {worst.name}
      </Text>
      <Big value={`${worst.percent}%`} small="of limit" />
      <Text size="sm" kind="strong" tone={worst.percent >= 100 ? 'attention' : 'quiet'}>
        {worstAmounts === undefined ? (
          categoryWords(worst.percent, data.gone)
        ) : (
          <Figure value={worstAmounts} />
        )}
      </Text>
      <Text size="sm">{`${over} over · ${close} close`}</Text>
    </Stack>
  );
}

/**
Each limit against how much of the month has gone. The smallest size is the
one in the worst state and how many are over or close; the wide one adds the
three nearest their limit as thin bars; the big one counts them in a line and
lists them all with what each means in words.
*/
export function BudgetTile({ size }: WidgetProperties<unknown>) {
  const budget = useBudget();
  const { cols, rows } = tileSpan(size);
  return (
    <WidgetTile
      label="Against the limits"
      query={budget}
      isEmpty={(data) => byAttention(data.categories).length === 0}
      emptyTitle="No budget to show"
      emptyDetail="A parent connects the budget in Admin, and says who sees each part of it under Visibility."
      info="On each bar the dark mark is today and the coral mark is the limit. A bar turns coral as it nears its limit, and strongest when over."
    >
      {(data) => {
        const categories = byAttention(data.categories);
        const worst = categories[0];
        if (cols === 1 && worst) return <Worst data={data} worst={worst} />;
        const shown = categories.slice(0, rowsForSize(size, [3, 5]));
        const { over, close, onTrack } = limitCounts(data.categories);
        if (rows === 1) {
          return (
            <RowList label="Budget by category" total={categories.length} isSpread>
              {shown.map((category) => (
                <CategoryRow
                  key={category.id}
                  category={category}
                  gone={data.gone}
                  withWords={false}
                />
              ))}
            </RowList>
          );
        }
        // The summary line and the rows are one list so they space out evenly.
        return (
          <Stack
            flex={1}
            gap="xs"
            justify="space-between"
            role="list"
            aria-label="Budget by category"
          >
            <Box role="listitem">
              <Text
                size="md"
                kind="strong"
              >{`${over} over · ${close} close · ${onTrack} on track`}</Text>
            </Box>
            {shown.map((category) => (
              <CategoryRow key={category.id} category={category} gone={data.gone} withWords />
            ))}
            {categories.length > shown.length ? (
              <Text size="sm" tone="quiet">{`And ${categories.length - shown.length} more`}</Text>
            ) : null}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
