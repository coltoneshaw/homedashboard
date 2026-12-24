import { Box } from '@mantine/core';
import { clampPercent } from '@/lib/math';
import { Figure } from '../base/Figure';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { barState } from './barState';
import { ListRow } from './ListRow';
import { RowList } from './RowList';
import classes from './CategoryBars.module.css';

interface CategoryBar {
  id: string;
  /**
  What the bar is for, in the caller's words: "Groceries".
  */
  name: string;
  /**
  How much of its limit is used. 100 is the limit; more is over.
  */
  percent: number;
  /**
  The amount, already formatted. Drawn only when given, as a `Figure`, so it
  hides with the screen's other numbers.
  */
  amount?: string;
}

interface CategoryBarsProperties {
  /**
  What the list is, for a screen reader.
  */
  label: string;
  categories: readonly CategoryBar[];
  /**
  The percent from which a bar turns to the warning color. Default 85.
  */
  closeAt?: number;
}

/**
A list of named bars, each showing how much of a limit is used: red at or over
the limit, orange when close, the normal color otherwise. Amounts show only
for rows that have one.
*/
export function CategoryBars({ label, categories, closeAt = 85 }: CategoryBarsProperties) {
  return (
    <RowList label={label} isSpread>
      {categories.map((category) => (
        <ListRow
          key={category.id}
          name={category.name}
          value={
            <Box ta="right">
              <Text kind="strong">{`${category.percent}%`}</Text>
              {category.amount === undefined ? null : (
                <Text size="sm" tone="quiet">
                  <Figure value={category.amount} />
                </Text>
              )}
            </Box>
          }
        >
          <Box
            className={pick(classes, 'track')}
            role="img"
            aria-label={`${category.name}: ${category.percent} percent used`}
          >
            <Box
              className={pick(classes, 'fill')}
              data-state={barState(category.percent, closeAt)}
              style={{ width: `${clampPercent(category.percent)}%` }}
            />
          </Box>
        </ListRow>
      ))}
    </RowList>
  );
}
