import { IconArrowLeft } from '@tabler/icons-react';
import { Link } from 'react-router';
import { BoardPage, useFamily } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { Button, Icon, PersonAvatar } from '@/shared/ds';

/**
What a kid's Money screen starts with, as drawn: their goal as a ring, their
spending money, how long a streak is, the days left, the climb and what was
kept, the family's goals, and the smaller counts.
*/
const defaults: readonly Placement[] = [
  { id: 'money.kid.goal', widget: 'money.kid.goal', size: '2x2' },
  { id: 'money.kid.spending', widget: 'money.kid.spending', size: '2x1' },
  { id: 'money.kid.streak', widget: 'money.kid.streak', size: '1x1' },
  { id: 'money.kid.days', widget: 'money.kid.days', size: '1x1' },
  { id: 'money.kid.climb', widget: 'money.kid.climb', size: '2x1' },
  { id: 'money.kid.kept', widget: 'money.kid.kept', size: '2x1' },
  { id: 'money.kid.family', widget: 'money.kid.family', size: '4x1' },
  { id: 'money.kid.buys', widget: 'money.kid.buys', size: '1x1' },
  { id: 'money.kid.last', widget: 'money.kid.last', size: '1x1' },
];

/**
A kid's own Money screen: only their own saving goal and spending money and
the family's shared goals, in percentages and words. The server decides what
is sent; this page draws all of it and hides none.
*/
export function KidMoneyPage({ personId }: { personId: number }) {
  const { people } = useFamily();
  const kid = people.find((person) => person.id === personId);
  return (
    <BoardPage
      key={personId}
      board={`money.kid.${String(personId)}`}
      defaults={defaults}
      title={`${kid?.name ?? 'My'}'s money`}
      {...(kid ? { lead: <PersonAvatar name={kid.name} color={kid.color} size="xl" /> } : {})}
      actions={
        <Button component={Link} to="/today" kind="quiet" leftSection={<Icon of={IconArrowLeft} />}>
          Back to everyone
        </Button>
      }
      personId={personId}
    />
  );
}
