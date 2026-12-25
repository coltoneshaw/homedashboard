import { IconLock } from '@tabler/icons-react';
import { Icon } from '../base/Icon';
import { Button } from '../base/Button';

interface MoreForParentsProperties {
  /**
  Called when someone taps it. The part does not know what asking means.
  */
  onAsk: () => void;
  /**
  line: one quiet line at the foot of a list. tile: a little larger, for a tile of its own.
  */
  form?: 'line' | 'tile';
}

/**
"More for parents · PIN": one quiet control that says there is more, and
nothing about what. It takes no count and no names, and has no prop that
could carry either. A module passes it the one bit its list answer carried.
*/
export function MoreForParents({ onAsk, form = 'line' }: MoreForParentsProperties) {
  return (
    <Button
      kind="bare"
      size={form === 'tile' ? 'md' : 'xs'}
      leftSection={<Icon of={IconLock} size={form === 'tile' ? 'md' : 'sm'} tone="quiet" />}
      onClick={onAsk}
      h="auto"
      mih={form === 'tile' ? 40 : undefined}
      styles={{ label: { whiteSpace: 'normal', textAlign: 'center' } }}
    >
      More for parents · PIN
    </Button>
  );
}
