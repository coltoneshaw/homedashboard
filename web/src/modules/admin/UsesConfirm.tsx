import { List, Stack } from '@mantine/core';
import { ConfirmDialog, Text } from '@/shared/ds';

/**
What uses a module or a thing, as the server counts it: the goals that
read it, named when the asker may see them and counted when not, and how
many tiles follow it.
*/
export interface Uses {
  goals: readonly { id: number; title: string }[];
  hiddenGoals: number;
  tiles: number;
}

/**
At most this many goals are named; the rest are "and N more".
*/
const namedGoals = 5;

function counted(count: number, one: string, many: string) {
  return `${String(count)} ${count === 1 ? one : many}`;
}

/**
The count line: "3 goals and 2 tiles use this". Empty when nothing does.
*/
export function usesLine({ goals, hiddenGoals, tiles }: Uses) {
  const goalCount = goals.length + hiddenGoals;
  const parts = [
    goalCount > 0 ? counted(goalCount, 'goal', 'goals') : '',
    tiles > 0 ? counted(tiles, 'tile', 'tiles') : '',
  ].filter(Boolean);
  if (parts.length === 0) return '';
  const isOne = goalCount + tiles === 1;
  return `${parts.join(' and ')} ${isOne ? 'uses' : 'use'} this`;
}

/**
Whether anything uses it, so there is something to ask.
*/
export function isUsed(uses: Uses) {
  return uses.goals.length + uses.hiddenGoals + uses.tiles > 0;
}

/**
What happens to them: a module switched off pauses its goals; a thing
hidden leaves them as they are (the owner's choice C on issue 1343).
*/
const effects = {
  off: 'Goals pause. Tiles keep their place and say it is off.',
  hide: 'These goals still use it and still show to whoever they are shared with.',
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
          <List aria-label="Goals" size="sm" spacing={2}>
            {named.map((goal) => (
              <List.Item key={goal.id}>{goal.title}</List.Item>
            ))}
            {more > 0 ? <List.Item>{`and ${String(more)} more`}</List.Item> : null}
          </List>
        ) : null}
        {hasGoals || effect === 'off' ? <Text size="sm">{effects[effect]}</Text> : null}
      </Stack>
    </ConfirmDialog>
  );
}
