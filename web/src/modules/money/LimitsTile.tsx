import { Box, Stack } from '@mantine/core';
import { useOpenSheet, WidgetTile } from '@/shared/board';
import type { SheetProperties, WidgetProperties } from '@/shared/board';
import {
  Figure,
  FitList,
  limitFill,
  limitMark,
  ListRow,
  RowList,
  Sheet,
  Text,
  tileSpan,
} from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { MoneyBudget, MoneyCategory } from '@/lib/wire';
import { amountWords } from './amounts';
import { categoryWords, limitCounts } from './budgetFacts';
import { byAttention } from './budgetWords';
import { Big, ThinBar } from './parts';
import { useBudget } from './useBudget';

const SCALE = 120;

/**
The sheet that holds every limit, opened from the tile's "+N more".
*/
export const BUDGET_SHEET = 'money.budget';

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
  const { open } = useOpenSheet();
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
        const { over, close, onTrack } = limitCounts(data.categories);
        // As many whole rows as the tile has room for, packed from the top,
        // and "+N more" opens them all.
        const list = (
          <FitList
            label="Budget by category"
            items={categories}
            keyOf={(category) => category.id}
            noun="limits"
            signature={`${String(data.gone)} ${String(rows)}`}
            onMore={() => {
              open(BUDGET_SHEET);
            }}
          >
            {(category) => (
              <CategoryRow category={category} gone={data.gone} withWords={rows > 1} />
            )}
          </FitList>
        );
        if (rows === 1) return list;
        return (
          <Stack flex={1} gap="xs" mih={0}>
            <Text
              size="md"
              kind="strong"
            >{`${over} over · ${close} close · ${onTrack} on track`}</Text>
            {list}
          </Stack>
        );
      }}
    </WidgetTile>
  );
}

/**
Every limit, most urgent first, with what each means in words: what the
tile's "+N more" opens.
*/
export function BudgetSheet({ subject, onClose }: SheetProperties) {
  const budget = useBudget();
  return (
    <Sheet isOpen={subject !== undefined} onClose={onClose} title="Against the limits">
      <QueryState query={budget} errorTitle="Could not load the budget">
        {(data) => (
          <RowList label="Every limit">
            {byAttention(data.categories).map((category) => (
              <CategoryRow key={category.id} category={category} gone={data.gone} withWords />
            ))}
          </RowList>
        )}
      </QueryState>
    </Sheet>
  );
}
