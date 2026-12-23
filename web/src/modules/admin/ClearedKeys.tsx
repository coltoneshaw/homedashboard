import { Callout } from '@/shared/ds';

/**
Said once after an address change that forgot typed keys.
*/
export function ClearedKeys({ labels }: { labels: readonly string[] }) {
  if (labels.length === 0) return null;
  const them = labels.length === 1 ? 'it' : 'them';
  return (
    <Callout kind="info" title="Type the key again">
      {`${labels.join(' and ')} cleared. Type ${them} again for the new address.`}
    </Callout>
  );
}
