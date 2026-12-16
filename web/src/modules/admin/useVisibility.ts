import { useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { Visibility, VisibilityInput, VisibilityRule, VisibleThing } from '@/lib/wire';

/**
Who besides the parents sees a thing: the whole family, the children named, or nobody.
*/
export type Audience = Pick<VisibilityRule, 'audience' | 'personIds'>;

/**
True when two answers let the same people see.
*/
export function isSameAudience(one: Audience, other: Audience): boolean {
  return (
    one.audience === other.audience &&
    (one.audience !== 'people' ||
      (one.personIds.length === other.personIds.length &&
        one.personIds.every((id) => other.personIds.includes(id))))
  );
}

/**
Everything the modules keep that can be shown to some of the family, and
who sees each. The server works out the same answer for every reader
(`kit.Sees`): the nearest rule above a thing decides, and with none, the
thing's own `isOpen`.
*/
export function useVisibility() {
  const query = useQuery({
    queryKey: qk.visibility.list(),
    queryFn: () => api('GET /visibility'),
    retry: false,
    staleTime: 30_000,
  });
  const things = query.data?.things ?? [];
  const rules = query.data?.rules ?? [];
  const ruleFor = (id: string) => rules.find((rule) => rule.thing === id);
  /**
  Who sees a thing with no rule of its own: who sees the thing it is in, or
  at the top, whoever its module says.
  */
  const inherited = (thing: VisibleThing): Audience => {
    const parent = things.find((each) => each.id === thing.parent);
    if (parent) return ruleFor(parent.id) ?? inherited(parent);
    return { audience: thing.isOpen ? 'everyone' : 'parents', personIds: [] };
  };
  return {
    query,
    things,
    ruleFor,
    inherited,
    seen: (thing: VisibleThing): Audience => ruleFor(thing.id) ?? inherited(thing),
    /**
    Who sees the thing a thing is in; the parents alone, above the top.
    */
    above: (thing: VisibleThing): Audience => {
      const parent = things.find((each) => each.id === thing.parent);
      return parent
        ? (ruleFor(parent.id) ?? inherited(parent))
        : { audience: 'parents', personIds: [] };
    },
  };
}

/**
Says who sees a thing. An answer that is what the thing would have anyway
is kept as no rule at all, so it goes on following what it is in. This
screen shows the answer at once and the server's follows.
*/
export function useSetVisibility() {
  const client = useQueryClient();
  const put = useChange(
    'PUT /visibility/{thing}',
    ({ thing, ...body }: VisibilityInput & { thing: string }) => ({ path: { thing }, body }),
  );
  const forget = useChange('DELETE /visibility/{thing}', (thing: string) => ({
    path: { thing },
  }));
  return {
    give: (thing: string, { audience, personIds }: Audience, isSameAsInherited: boolean) => {
      const held = client.getQueryData<Visibility>(qk.visibility.list());
      const rules = held?.rules ?? [];
      const rest = rules.filter((rule) => rule.thing !== thing);
      if (held)
        client.setQueryData<Visibility>(qk.visibility.list(), {
          ...held,
          rules: isSameAsInherited ? rest : [...rest, { thing, audience, personIds }],
        });
      if (!isSameAsInherited) put.mutate({ thing, audience, personIds: [...personIds] });
      else if (rest.length !== rules.length) forget.mutate(thing);
    },
    error: put.error ?? forget.error,
  };
}
