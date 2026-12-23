import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { Button, Text } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { defineModule } from './module';
import { defineSheet } from './sheet';
import { SheetHost } from './SheetHost';
import { useOpenSheet } from './useOpenSheet';

/**
Every subject the wheel was drawn with, in order: undefined is closed.
*/
const wheelGiven: (string | undefined)[] = [];

/**
A sheet that says whether it is mounted, and with what. A closed sheet that
is mounted says "closed": that is what must not be on the screen.
*/
function sheetNamed(name: string) {
  return defineSheet({
    id: `design.${name}`,
    Component: ({ subject }) => {
      if (name === 'wheel') wheelGiven.push(subject);
      return <Text>{subject === undefined ? `${name} closed` : `${name} open on ${subject}`}</Text>;
    },
  });
}

const design = defineModule({
  id: 'design',
  name: 'Design',
  sheets: [sheetNamed('dinner'), sheetNamed('wheel')],
});

function Controls() {
  const { open, close } = useOpenSheet();
  return (
    <>
      <Button
        onClick={() => {
          open('design.wheel', '3');
        }}
      >
        Open wheel
      </Button>
      <Button onClick={close}>Close</Button>
      <SheetHost />
    </>
  );
}

function show(route: string) {
  wheelGiven.length = 0;
  stubApi({
    'GET /modules': () => ({ modules: [] }),
    'GET /integrations/states': () => ({ states: [] }),
  });
  return renderUi(<Controls />, { route, modules: [design] });
}

describe('SheetHost', () => {
  it.each([
    { route: '/', open: [], closed: ['dinner', 'wheel'] },
    { route: '/?sheet=design.dinner&subject=2026-12-23', open: ['dinner'], closed: ['wheel'] },
    { route: '/?sheet=design.wheel&subject=', open: ['wheel'], closed: ['dinner'] },
  ])('mounts only the sheet $route names', async ({ route, open, closed }) => {
    show(route);
    for (const name of open) {
      expect(await screen.findByText(new RegExp(`^${name} open on`))).toBeInTheDocument();
    }
    for (const name of closed) {
      expect(screen.queryByText(new RegExp(`^${name} `))).not.toBeInTheDocument();
    }
  });

  it('opens a sheet a frame after it mounts, so it can fade in', async () => {
    show('/');
    await userEvent.click(screen.getByRole('button', { name: 'Open wheel' }));
    expect(await screen.findByText('wheel open on 3')).toBeInTheDocument();
    expect(wheelGiven[0]).toBeUndefined();
  });

  it('keeps a closed sheet a moment to fade out, then lets it go', async () => {
    show('/?sheet=design.wheel&subject=3');
    expect(await screen.findByText('wheel open on 3')).toBeInTheDocument();
    const before = wheelGiven.length;
    await userEvent.click(screen.getByRole('button', { name: 'Close' }));
    await waitFor(
      () => {
        expect(screen.queryByText('wheel closed')).not.toBeInTheDocument();
      },
      { timeout: 2000 },
    );
    expect(wheelGiven.slice(before)).toContain(undefined);
  });
});
