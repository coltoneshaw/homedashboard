import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { useFrame, useSession } from '@/shared/board';
import { moneyKeys } from './useBudget';

/**
The cache key of a kid's Money answer, by who it is about and who asked (0:
nobody). One reader's answer is never drawn for the next: a kid who signs in
over another, or over a parent, starts at Loading, not at what they were sent.
*/
export function kidMoneyKey(reads: number, by: number) {
  return moneyKeys.sub('kid', { reads, by });
}

/**
What the server sends for a kid's Money tiles: their own goal, their own
spending money and the family's goals, as shares, counts and words. Every kid
tile reads this one answer, so it is fetched once. What the server sent is
drawn as it came: the screen never hides or filters any of it.

Anyone signed in names whose board this is, so a parent on a kid's page
reads that kid, and a kid on another kid's page is refused by the server
(403) and is never shown their own figures there. With no board owner, a kid
is read as themselves. The server says who may. The kid's page, which has
no board frame around it, names the kid itself (`about`).
*/
export function useKidMoney(about?: number) {
  const framed = useFrame()?.personId;
  const owner = about ?? framed;
  const session = useSession();
  const signedIn = session.data?.personId;
  const personId = signedIn === undefined ? undefined : owner;
  // Who the answer is about: the page's owner when one is named, else whoever is signed in.
  const reads = personId ?? signedIn ?? 0;
  return useQuery({
    // Who reads decides what is asked: nothing is asked while the session is on its way. A session that failed names nobody.
    enabled: !session.isPending,
    queryKey: kidMoneyKey(reads, signedIn ?? 0),
    queryFn: () => api('GET /money/kid', personId === undefined ? {} : { query: { personId } }),
    staleTime: 30_000,
  });
}
