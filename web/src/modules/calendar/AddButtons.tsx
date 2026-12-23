import { IconPlus } from '@tabler/icons-react';
import { Button, Icon } from '@/shared/ds';

/**
Adding an event, drawn as a board tile draws its actions: for the week's own
tile and the opened week, which are not board tiles.
*/
export function AddButtons({
  actions,
}: {
  actions: readonly { label: string; onRun: () => void }[];
}) {
  return actions.map((action) => (
    <Button
      key={action.label}
      size="compact-sm"
      kind="quiet"
      leftSection={<Icon of={IconPlus} size="sm" />}
      onClick={(event) => {
        // The tile opens the week when pressed; the add is its own.
        event.stopPropagation();
        action.onRun();
      }}
    >
      {action.label}
    </Button>
  ));
}
