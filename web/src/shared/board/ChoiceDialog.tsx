import { Group, Stack } from '@mantine/core';
import type { GoalChoice } from '@/lib/wire';
import { Button, Dialog, Title } from '@/shared/ds';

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
which of you: one button each, under the group the server puts it in. One
question, one tap, and it closes.
*/
export function ChoiceDialog({ opened, title, choices, onPick, onClose }: ChoiceDialogProperties) {
  const groups = new Map<string, GoalChoice[]>();
  for (const choice of choices)
    groups.set(choice.group, [...(groups.get(choice.group) ?? []), choice]);
  return (
    <Dialog opened={opened} onClose={onClose} title={title} size="lg" centered>
      <Stack gap="lg">
        {[...groups].map(([group, inGroup]) => (
          <Stack key={group} gap="xs">
            {group === '' ? null : <Title order={5}>{group}</Title>}
            <Group gap="xs">
              {inGroup.map((choice) => (
                <Button
                  key={choice.value}
                  kind="soft"
                  onClick={() => {
                    onPick(choice.value);
                    onClose();
                  }}
                >
                  {choice.label}
                </Button>
              ))}
            </Group>
          </Stack>
        ))}
      </Stack>
    </Dialog>
  );
}
