import { Group } from '@mantine/core';
import { IconChevronLeft, IconChevronRight } from '@tabler/icons-react';
import { Button } from '../base/Button';
import { IconButton } from '../base/IconButton';

interface StepNavProperties {
  /**
  What one step is, for the arrows' names: "week" gives "Last week" and "Next week".
  */
  unit: 'day' | 'week' | 'month';
  /**
  Steps back (-1) or on (1).
  */
  onStep: (by: -1 | 1) => void;
  /**
  Comes home to today. Left out while already there: Today is drawn, and off.
  */
  onToday?: () => void;
}

const names = {
  day: { back: 'Previous day', next: 'Next day' },
  week: { back: 'Last week', next: 'Next week' },
  month: { back: 'Last month', next: 'Next month' },
} as const;

/**
Quiet back and next arrows with Today between them, to step a calendar a
week or a month at a time and come home.
*/
export function StepNav({ unit, onStep, onToday }: StepNavProperties) {
  return (
    <Group gap="xs" wrap="nowrap">
      <IconButton
        kind="ghost"
        label={names[unit].back}
        icon={IconChevronLeft}
        onClick={() => {
          onStep(-1);
        }}
      />
      <Button kind="quiet" size="compact-sm" disabled={!onToday} onClick={onToday}>
        Today
      </Button>
      <IconButton
        kind="ghost"
        label={names[unit].next}
        icon={IconChevronRight}
        onClick={() => {
          onStep(1);
        }}
      />
    </Group>
  );
}
