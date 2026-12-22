import { Panel } from '../base/Panel';
import { Text } from '../base/Text';

/**
The last place in a list that did not all fit: how many were left out.
*/
export function MoreLine({ count }: { count: number }) {
  return (
    <Panel kind="lane" radius="sm" px="sm" py="xs" data-more>
      <Text tone="quiet">{`+${count} more`}</Text>
    </Panel>
  );
}
