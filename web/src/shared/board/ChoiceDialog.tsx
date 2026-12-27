import { Group, Select, Stack } from '@mantine/core';
import type { ComboboxData } from '@mantine/core';
import { IconSearch } from '@tabler/icons-react';
import type { GoalChoice } from '@/lib/wire';
import { Button, Dialog, Icon, searchListTall, Title } from '@/shared/ds';
import classes from './ChoiceDialog.module.css';

/**
More choices than this and the dialog is one field to search with the choices
in a list under it: a real budget has dozens of categories, and that many
buttons are a wall.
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
A handful are buttons. Many are one field: type to narrow the list under it,
the server's groups its headings.
*/
export function ChoiceDialog({ opened, title, choices, onPick, onClose }: ChoiceDialogProperties) {
  const pickOne = (value: string) => {
    onPick(value);
    onClose();
  };
  return (
    <Dialog
      opened={opened}
      onClose={onClose}
      title={title}
      size="lg"
      centered={choices.length <= MOST_BUTTONS}
    >
      {choices.length > MOST_BUTTONS ? (
        <ChoiceField title={title} choices={choices} onPick={pickOne} />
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

function ChoiceField({
  title,
  choices,
  onPick,
}: {
  title: string;
  choices: readonly GoalChoice[];
  onPick: (value: string) => void;
}) {
  const data = grouped(choices).flatMap(([group, inGroup]): ComboboxData => {
    const items = inGroup.map((choice) => ({ value: choice.value, label: choice.label }));
    return group === '' ? items : [{ group, items }];
  });
  return (
    <Select
      aria-label={title}
      placeholder="Search"
      leftSection={<Icon of={IconSearch} size="sm" tone="quiet" />}
      data={data}
      value={null}
      searchable
      nothingFoundMessage="No match"
      // Inside the dialog under the field, above the keyboard on a phone; it scrolls inside itself.
      maxDropdownHeight={searchListTall}
      comboboxProps={{ withinPortal: false }}
      classNames={{ dropdown: classes['dropdown'] }}
      onChange={(value) => {
        if (value !== null) onPick(value);
      }}
    />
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
