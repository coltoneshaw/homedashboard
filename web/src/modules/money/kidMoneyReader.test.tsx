import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderModule';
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
  // Whose page, who is signed in, and the personId the read names ('' for none).
  const rows = [
    {
      who: "a parent on Fi's page names Fi",
      at: '/fi',
      session: session({ kind: 'pin', canAdmin: true, role: 'parent', personId: 1 }),
      named: '3',
    },
    {
      who: "a parent on Wren's page names Wren",
      at: '/wren',
      session: session({ kind: 'pin', canAdmin: true, role: 'parent', personId: 1 }),
      named: '4',
    },
    {
      who: 'Fi on her own page names nobody',
      at: '/fi',
      session: session({ kind: 'pin', canAdmin: false, role: 'kid', personId: 3 }),
      named: '',
    },
    {
      who: "Fi on Wren's page names nobody: a kid is read as themselves",
      at: '/wren',
      session: session({ kind: 'pin', canAdmin: false, role: 'kid', personId: 3 }),
      named: '',
    },
  ] as const;

  it.each(rows)('$who', async ({ at, session: signedIn, named }) => {
    const asked: string[] = [];
    renderModule(host, {
      at,
      beside: [moneyModule],
      api: {
        'GET /session': () => signedIn,
        'GET /money/kid': ({ query }) => {
          asked.push(query.get('personId') ?? '');
          return moneyKid();
        },
      },
    });
    // The tile draws what the server sent, an error tile never.
    expect(await screen.findByText('A little behind')).toBeVisible();
    expect(asked.length).toBeGreaterThan(0);
    expect(new Set(asked)).toEqual(new Set([named]));
  });
});
