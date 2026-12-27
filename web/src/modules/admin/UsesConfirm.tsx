import { List, Stack } from '@mantine/core';
import type { Uses } from '@/lib/wire';
import { ConfirmDialog, Text } from '@/shared/ds';
import { usesLine } from './uses';

/**
At most this many goals are named; the rest are "and N more".
*/
const namedGoals = 5;

/**
What happens to them: a module switched off pauses its goals; a thing
hidden leaves them as they are (the owner's choice C on issue 1343).
*/
const effects = {
  off: () => 'Goals pause. Tiles keep their place and say it is off.',
  hide: (goalCount: number) =>
    goalCount === 1
      ? 'This goal still uses it and still shows to whoever it is shared with.'
      : 'These goals still use it and still show to whoever they are shared with.',
} as const;

interface UsesConfirmProperties {
  opened: boolean;
  title: string;
  uses: Uses;
  effect: keyof typeof effects;
  confirmLabel: string;
  onConfirm: () => unknown;
  onClose: () => void;
}

/**
The question before a parent switches a module off or hides a thing that
goals or tiles use.
*/
export function UsesConfirm({
  opened,
  title,
  uses,
  effect,
  confirmLabel,
  onConfirm,
  onClose,
}: UsesConfirmProperties) {
  const named = uses.goals.slice(0, namedGoals);
  const more = uses.goals.length - named.length + uses.hiddenGoals;
  const hasGoals = uses.goals.length + uses.hiddenGoals > 0;
  return (
    <ConfirmDialog
      opened={opened}
      title={title}
      confirmLabel={confirmLabel}
      cancelLabel="Cancel"
      onConfirm={onConfirm}
      onClose={onClose}
    >
      <Stack gap="xs">
        <Text kind="strong">{usesLine(uses)}</Text>
        {hasGoals ? (
          <List aria-label="Goals" size="sm" spacing="xs">
            {named.map((goal) => (
              <List.Item key={goal.id}>{goal.title}</List.Item>
            ))}
            {more > 0 ? <List.Item>{`and ${String(more)} more`}</List.Item> : null}
          </List>
        ) : null}
        {hasGoals || effect === 'off' ? (
          <Text size="sm">{effects[effect](uses.goals.length + uses.hiddenGoals)}</Text>
        ) : null}
      </Stack>
    </ConfirmDialog>
  );
}
