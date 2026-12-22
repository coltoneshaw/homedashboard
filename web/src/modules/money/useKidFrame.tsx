import { IconArrowLeft } from '@tabler/icons-react';
import { Link } from 'react-router';
import { useFamily } from '@/shared/board';
import { Button, Icon } from '@/shared/ds';

/**
What the kid's Money page is framed with: their title and the way back. The PIN ask draws the same frame, with no tiles, behind it.
*/
export function useKidFrame(personId: number) {
  const { people } = useFamily();
  const kid = people.find((person) => person.id === personId);
  return {
    title: `${kid?.name ?? 'My'}'s money`,
    actions: (
      <Button component={Link} to="/today" kind="quiet" leftSection={<Icon of={IconArrowLeft} />}>
        Back to everyone
      </Button>
    ),
  };
}
