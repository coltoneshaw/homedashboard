import { MoreForParents } from '@/shared/ds';
import { useAskParent } from './useAskParent';

interface MoreForParentsLineProperties {
  /**
  The flag a list answer carried: something was left out for this reader.
  The server sends it false to a parent, so the part reads no role.
  */
  isMore: boolean;
  form?: 'line' | 'tile';
}

/**
The quiet line that says there is more for the parents. Drawn only when the
list said something was left out. A tap asks for a parent's PIN, as the key
at the top of the wall does; signing in reads everything again, and the list
then answers without the flag, so the line goes by itself.
*/
export function MoreForParentsLine({ isMore, form }: MoreForParentsLineProperties) {
  const parent = useAskParent('see what is for the parents');
  if (!isMore) return null;
  return (
    <>
      <MoreForParents
        onAsk={() => {
          parent.ask(() => undefined);
        }}
        {...(form === undefined ? {} : { form })}
      />
      {parent.gate}
    </>
  );
}
