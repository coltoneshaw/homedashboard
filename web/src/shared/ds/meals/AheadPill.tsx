import { Group } from '@mantine/core';
import { IconCheck, IconLock } from '@tabler/icons-react';
import { Icon } from '../base/Icon';
import { Badge } from '../base/Badge';
import { pick } from '../internal/pick';
import classes from './AheadPill.module.css';

interface AheadPillProperties {
  /**
  What to do ahead: "Start by 9 am", "Buy buns".
  */
  note: string;
  isDone: boolean;
  /**
  Ticks it off. Without it the pill is only a label.
  */
  onToggle?: (isDone: boolean) => void;
  /**
  This reader may not tick it: drawn quiet with a small lock, the opposite of something to do.
  */
  isLocked?: boolean;
}

/**
Something to do ahead of a meal, small and in coral because it needs doing.
Tapping it ticks it off, and a ticked one goes quiet.
*/
export function AheadPill({ note, isDone, onToggle, isLocked = false }: AheadPillProperties) {
  if (isLocked) {
    return (
      <Badge
        size="sm"
        tone="plain"
        leftSection={
          <Group gap="xs" wrap="nowrap">
            {isDone ? <Icon of={IconCheck} size="sm" tone="quiet" label="Done" /> : null}
            <Icon of={IconLock} size="sm" tone="quiet" label="Locked" />
          </Group>
        }
        classNames={{
          root: pick(classes, 'grow'),
          label: `${pick(classes, 'words')} ${isDone ? pick(classes, 'struck') : ''}`,
        }}
      >
        {note}
      </Badge>
    );
  }
  if (!onToggle) {
    return (
      <Badge
        size="sm"
        tone="attention"
        classNames={{ root: pick(classes, 'grow'), label: pick(classes, 'words') }}
      >
        {note}
      </Badge>
    );
  }
  return (
    <Badge
      size="sm"
      component="button"
      role="checkbox"
      aria-checked={isDone}
      classNames={{
        root: `${pick(classes, 'grow')} ${pick(classes, 'pill')}`,
        label: pick(classes, 'words'),
      }}
      {...(isDone
        ? { variant: 'default', leftSection: <Icon of={IconCheck} size="sm" /> }
        : { color: 'coral' })}
      onClick={() => {
        onToggle(!isDone);
      }}
    >
      {note}
    </Badge>
  );
}
