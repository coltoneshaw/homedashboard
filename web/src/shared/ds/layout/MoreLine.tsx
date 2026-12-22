import { UnstyledButton } from '@mantine/core';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';

/**
The last place in a list that did not all fit: how many were left out.
It is always drawn when something is left out; with `onOpen` it is a button to what holds the rest.
*/
export function MoreLine({ count, onOpen }: { count: number; onOpen?: () => void }) {
  const line = (
    <Panel kind="lane" radius="sm" px="sm" py="calc(var(--mantine-spacing-xs) / 4)">
      <Text size="sm" tone="quiet">{`+${count} more`}</Text>
    </Panel>
  );
  return onOpen ? (
    <UnstyledButton data-more onClick={onOpen}>
      {line}
    </UnstyledButton>
  ) : (
    <div data-more>{line}</div>
  );
}
