import { Box, Group, Stack } from '@mantine/core';
import { useState } from 'react';
import type { GoalChoice } from '@/lib/wire';
import { Button, Dialog, Filters, PressRow, Text, Title } from '@/shared/ds';

/**
More choices than this and the dialog is a list with a search box on top: a
real budget has dozens of categories, and that many buttons are a wall.
*/
const MOST_BUTTONS = 12;

interface ChoiceDialogProperties {
  opened: boolean;
  /**
  The question: "Which account?".
  */
  title: string;
  /**
  What may be picked, as the server sent them to this reader and in its order.
  */
  choices: readonly GoalChoice[];
  /**
  Called with the value of the one tapped. The dialog closes itself afterwards.
  */
  onPick: (value: string) => void;
  onClose: () => void;
}

/**
Asks which one of a number's choices a ready tile is for, as `WhoDialog` asks
which of you: under the group the server puts each in, one tap, and it closes.
A handful are buttons. Many are rows that scroll inside the dialog under a
search box that stays put, the groups the search empties hidden.
*/
export function ChoiceDialog({ opened, title, choices, onPick, onClose }: ChoiceDialogProperties) {
  const pickOne = (value: string) => {
    onPick(value);
    onClose();
  };
  return (
    <Dialog opened={opened} onClose={onClose} title={title} size="lg" centered>
      {choices.length > MOST_BUTTONS ? (
        <ChoiceList choices={choices} onPick={pickOne} />
      ) : (
        <Stack gap="lg">
          {grouped(choices).map(([group, inGroup]) => (
            <Stack key={group} gap="xs">
              {group === '' ? null : <Title order={5}>{group}</Title>}
              <Group gap="xs">
                {inGroup.map((choice) => (
                  <Button
                    key={choice.value}
                    kind="soft"
                    onClick={() => {
                      pickOne(choice.value);
                    }}
                  >
                    {choice.label}
                  </Button>
                ))}
              </Group>
            </Stack>
          ))}
        </Stack>
      )}
    </Dialog>
  );
}

function ChoiceList({
  choices,
  onPick,
}: {
  choices: readonly GoalChoice[];
  onPick: (value: string) => void;
}) {
  const [search, setSearch] = useState('');
  const words = search.trim().toLocaleLowerCase();
  const shown = grouped(
    choices.filter(
      (choice) =>
        choice.label.toLocaleLowerCase().includes(words) ||
        choice.group.toLocaleLowerCase().includes(words),
    ),
  );
  return (
    <Stack gap="md" flex={1} mih={0}>
      <Filters
        fields={[{ kind: 'search', key: 'search', label: 'Search' }]}
        value={{ search }}
        onChange={(_, value) => {
          setSearch(typeof value === 'string' ? value : '');
        }}
      />
      <Box flex={1} mih={0} style={{ overflowY: 'auto' }}>
        {shown.length === 0 ? (
          <Text tone="quiet">No match</Text>
        ) : (
          <Stack gap="lg">
            {shown.map(([group, inGroup]) => (
              <Stack key={group} gap={0} role="group" aria-label={group || undefined}>
                {group === '' ? null : (
                  <Text kind="label" component="h3" m={0}>
                    {group}
                  </Text>
                )}
                {inGroup.map((choice) => (
                  <PressRow
                    key={choice.value}
                    onClick={() => {
                      onPick(choice.value);
                    }}
                  >
                    <Text>{choice.label}</Text>
                  </PressRow>
                ))}
              </Stack>
            ))}
          </Stack>
        )}
      </Box>
    </Stack>
  );
}

/**
The choices under their groups, both in the server's order.
*/
function grouped(choices: readonly GoalChoice[]): [string, GoalChoice[]][] {
  const groups = new Map<string, GoalChoice[]>();
  for (const choice of choices)
    groups.set(choice.group, [...(groups.get(choice.group) ?? []), choice]);
  return [...groups];
}
