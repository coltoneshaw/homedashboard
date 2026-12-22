import { Badge } from '@/shared/ds';
import { ordinal } from './ordinal';

/**
Where a person stands in the week's star race: "1st · 9 ★". With no place yet it is only the stars, and with no stars sent (the race is hidden from this reader) it draws nothing.
*/
export function PlaceBadge({
  place,
  stars,
}: {
  place?: number | undefined;
  stars?: number | undefined;
}) {
  if (stars === undefined) return null;
  const words = place === undefined ? `${stars} ★` : `${ordinal(place)} · ${stars} ★`;
  return <Badge tone={place === 1 ? 'family' : 'plain'}>{words}</Badge>;
}
