import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { moneyKid, session } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import { moneyModule } from './module';

// The seed family: Alex 1 and Jo 2 are parents, Fi 3 and Wren 4 are kids.
function KidBoard({ personId }: { personId: number }) {
  return (
    <BoardPage
      board={`me.${String(personId)}`}
      title="A kid's page"
      personId={personId}
      defaults={[{ id: 'money.kid.goal', widget: 'money.kid.goal', size: '2x2' }]}
    />
  );
}

const host = defineModule({
  id: 'kidhost',
  name: 'Kid host',
  routes: [
    { path: '/fi', Component: () => <KidBoard personId={3} /> },
    { path: '/wren', Component: () => <KidBoard personId={4} /> },
  ],
});

describe("a kid's Money tile, by who reads it", () => {
  // Whose page, who is signed in, the personId the read names ('' for none), and whether the server sends figures.
  const rows = [
    {
      who: "a parent on Fi's page names Fi",
      at: '/fi',
      session: session({ kind: 'pin', canAdmin: true, role: 'parent', personId: 1 }),
      named: '3',
      isShown: true,
    },
    {
      who: "a parent on Wren's page names Wren",
      at: '/wren',
      session: session({ kind: 'pin', canAdmin: true, role: 'parent', personId: 1 }),
      named: '4',
      isShown: true,
    },
    {
      who: 'Fi on her own page names herself',
      at: '/fi',
      session: session({ kind: 'pin', canAdmin: false, role: 'kid', personId: 3 }),
      named: '3',
      isShown: true,
    },
    {
      who: "Fi on Wren's page names Wren, is refused, and sees no figure",
      at: '/wren',
      session: session({ kind: 'pin', canAdmin: false, role: 'kid', personId: 3 }),
      named: '4',
      isShown: false,
    },
  ] as const;

  it.each(rows)('$who', async ({ at, session: signedIn, named, isShown }) => {
    const asked: string[] = [];
    renderModule(host, {
      at,
      beside: [moneyModule],
      api: {
        'GET /session': () => signedIn,
        // The server's rule: a kid may read only themselves; a parent must name a kid.
        'GET /money/kid': ({ query }) => {
          const named = query.get('personId') ?? '';
          asked.push(named);
          if (named !== '' && signedIn.role === 'kid' && named !== String(signedIn.personId))
            return refuse(403, 'That is not yours to see.');
          if (named === '' && signedIn.role === 'parent') return refuse(422, 'Name a kid.');
          return moneyKid();
        },
      },
    });
    // The tile draws what the server sent: the figures, or its refusal and no figure.
    if (isShown) expect(await screen.findByText('A little behind')).toBeVisible();
    else {
      await waitFor(() => {
        expect(asked.length).toBeGreaterThan(0);
      });
      await new Promise((resolve) => setTimeout(resolve, 200));
      expect(screen.queryByText('A little behind')).not.toBeInTheDocument();
      expect(screen.queryByText('Done around Jul')).not.toBeInTheDocument();
    }
    expect(asked.length).toBeGreaterThan(0);
    expect(new Set(asked)).toEqual(new Set([named]));
  });
});
