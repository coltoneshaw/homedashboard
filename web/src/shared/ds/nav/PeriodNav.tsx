import { IconArrowLeft, IconArrowRight } from '@tabler/icons-react';
import { Button } from '../base/Button';
import { IconButton } from '../base/IconButton';
import { pick } from '../internal/pick';
import classes from './nav.module.css';

interface PeriodNavProperties {
  onBack: () => void;
  onToday: () => void;
  onForward: () => void;
  /**
  What the arrows do, for a screen reader, in the page's words: "Previous
  week" and "Next week". They change with the view, so the page says them.
  */
  backLabel: string;
  forwardLabel: string;
  /**
  The middle button's words. Defaults to "Today".
  */
  todayLabel?: string;
  /**
  The page is already on the current period, so "Today" has nowhere to go.
  */
  isOnToday?: boolean;
}

/**
Step through time: back, back to today, forward. Each is a full touch
target, tall and wide, so a thumb finds it.
*/
export function PeriodNav({
  onBack,
  onToday,
  onForward,
  backLabel,
  forwardLabel,
  todayLabel = 'Today',
  isOnToday = false,
}: PeriodNavProperties) {
  return (
    <div className={pick(classes, 'nav')} role="group" aria-label="Change period">
      <IconButton
        kind="quiet"
        size="lg"
        radius="xl"
        label={backLabel}
        icon={IconArrowLeft}
        className={pick(classes, 'step')}
        onClick={onBack}
      />
      <Button
        kind="quiet"
        radius="xl"
        className={pick(classes, 'today')}
        disabled={isOnToday}
        onClick={onToday}
      >
        {todayLabel}
      </Button>
      <IconButton
        kind="quiet"
        size="lg"
        radius="xl"
        label={forwardLabel}
        icon={IconArrowRight}
        className={pick(classes, 'step')}
        onClick={onForward}
      />
    </div>
  );
}
