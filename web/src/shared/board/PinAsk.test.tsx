import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { ReactElement } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { person, personList, session } from '@/test/wireFixtures';
import { holdWrites } from '@/test/holdWrites';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { KidGate } from './KidGate';
import { ParentGate } from './ParentGate';
import { ParentOnly } from './ParentOnly';
import { PersonGate } from './PersonGate';

const gates: { name: string; gate: ReactElement; sends: object }[] = [
  {
    name: 'ParentGate',
    gate: <ParentGate isOpen onClose={vi.fn()} onUnlocked={vi.fn()} />,
    sends: { pin: '1234', parentOnly: true },
  },
  {
    name: 'PersonGate',
    gate: (
      <PersonGate
        person={{ id: 1, name: 'Alex', hasPin: true }}
        isOpen
        onClose={vi.fn()}
        onSignedIn={vi.fn()}
      />
    ),
    sends: { pin: '1234', personId: 1 },
  },
  {
    name: 'ParentOnly',
    gate: (
      <ParentOnly name="Admin">
        <p>inside</p>
      </ParentOnly>
    ),
    sends: { pin: '1234', parentOnly: true },
  },
  {
    name: 'KidGate',
    gate: (
      <KidGate personId={3} onClose={vi.fn()} purpose="your money">
        <p>inside</p>
      </KidGate>
    ),
    sends: { pin: '1234', personId: 3 },
  },
];

async function tapPin() {
  const pin = '1234';
  for (const digit of pin) await userEvent.click(screen.getByRole('button', { name: digit }));
  await userEvent.click(screen.getByRole('button', { name: 'OK' }));
}

describe('the PIN gates', () => {
  it.each(gates)('$name sends one sign-in for two fast entries', async ({ gate, sends }) => {
    const bodies: unknown[] = [];
    stubApi({
      'GET /session': () => session({ kind: 'device', canAdmin: false }),
      'GET /people': () => personList(),
      'POST /session/pin': (asked) => {
        bodies.push(asked.body);
        return refuse(401, 'Wrong PIN. 4 tries left.');
      },
    });
    const { release } = holdWrites();
    renderUi(gate);
    await screen.findByRole('button', { name: '1' });
    await tapPin();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: '1' })).toBeDisabled();
    });
    await tapPin();
    release();
    expect(await screen.findByText('Wrong PIN. 4 tries left.')).toBeVisible();
    expect(bodies).toEqual([sends]);
    expect(screen.getByRole('button', { name: '1' })).toBeEnabled();
  });
});

describe('a PIN lives for one call', () => {
  const rows = gates.flatMap(({ name, gate }) => [
    { name, gate, answer: 'right' as const },
    { name, gate, answer: 'wrong' as const },
  ]);
  it.each(rows)(
    '$name leaves no PIN in the mutation cache after a $answer PIN',
    async ({ gate, answer }) => {
      let sent = 0;
      stubApi({
        'GET /session': () =>
          session(
            answer === 'right' && sent > 0
              ? { kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }
              : { kind: 'device', canAdmin: false },
          ),
        'GET /people': () => personList(),
        'POST /session/pin': () => {
          sent += 1;
          return answer === 'right'
            ? session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' })
            : refuse(401, 'Wrong PIN. 4 tries left.');
        },
      });
      const { client } = renderUi(gate);
      await screen.findByRole('button', { name: '1' });
      await tapPin();
      await waitFor(() => {
        expect(sent).toBe(1);
      });
      if (answer === 'wrong')
        expect(await screen.findByText('Wrong PIN. 4 tries left.')).toBeVisible();
      await waitFor(() => {
        expect(
          JSON.stringify(
            client
              .getMutationCache()
              .getAll()
              .map((mutation) => mutation.state.variables),
          ),
        ).not.toContain('1234');
      });
    },
  );
});

describe('KidGate words', () => {
  it('needs no name to read right while the family loads', async () => {
    stubApi({
      'GET /session': () => session({ kind: 'device', canAdmin: false }),
      'GET /people': () => personList({ people: [person({ id: 9 })] }),
    });
    renderUi(
      <KidGate personId={3} onClose={vi.fn()} purpose="your money">
        <p>inside</p>
      </KidGate>,
    );
    expect(await screen.findByText('Tap your PIN to open your money')).toBeVisible();
    expect(screen.queryByText(/Your's/)).toBeNull();
  });
});
