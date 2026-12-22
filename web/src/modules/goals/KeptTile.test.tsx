import { screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type * as Board from '@/shared/board';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import { goalList } from '@/test/wireFixtures';
import { KeptTile } from './KeptTile';

const frame = vi.hoisted(() => ({ personId: undefined as number | undefined }));

vi.mock('@/shared/board', async (importOriginal) => ({
  ...(await importOriginal<typeof Board>()),
  useFrame: () => (frame.personId === undefined ? undefined : { personId: frame.personId }),
}));

describe('KeptTile', () => {
  beforeEach(() => {
    frame.personId = undefined;
  });

  it.each([
    { name: 'a parent: nothing is kept from them', isMore: false, personId: 1, line: 0 },
    { name: 'a kid: something is kept', isMore: true, personId: 2, line: 1 },
    { name: 'the bare wall: asks for no person', isMore: true, personId: undefined, line: 1 },
  ])('$name', async ({ isMore, personId, line }) => {
    frame.personId = personId;
    let asked: URLSearchParams | undefined;
    stubApi({
      'GET /goals': ({ query }) => {
        asked = query;
        return goalList({ goals: [], isMoreForParents: isMore });
      },
    });
    renderUi(<KeptTile />);
    await waitFor(() => {
      expect(asked).toBeDefined();
    });
    expect(asked?.get('personId') ?? undefined).toBe(
      personId === undefined ? undefined : String(personId),
    );
    if (line > 0) {
      expect(await screen.findByRole('button', { name: /More for parents/ })).toBeVisible();
    } else {
      await waitFor(() => {
        expect(screen.queryByText('Kept goals')).toBeNull();
      });
    }
    expect(screen.queryAllByRole('button', { name: /More for parents/ })).toHaveLength(line);
  });

  it('says so when goals cannot be read, not that nothing is kept', async () => {
    stubApi({ 'GET /goals': () => refuse(500, 'Down') });
    renderUi(<KeptTile />);
    expect(await screen.findByText('This did not load')).toBeVisible();
  });
});
