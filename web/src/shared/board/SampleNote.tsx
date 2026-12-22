import { Badge } from '@/shared/ds';

/**
The one line a page or tile that still runs on sample content carries, in
the words the House screen uses. A tick or a "Not now" on it does not stick,
and this says why.
*/
export function SampleNote() {
  return <Badge tone="plain">This is sample content</Badge>;
}
