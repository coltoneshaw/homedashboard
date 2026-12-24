import { act, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { setIdle } from '@/shared/board';
import { refuse } from '@/test/renderUi';
import { renderModule } from '@/test/renderModule';
import { house } from '@/test/wireFixtures';
import { houseModule } from './module';

const made: string[] = [];
const revoked: string[] = [];

beforeEach(() => {
  made.length = 0;
  revoked.length = 0;
  URL.createObjectURL = (blob) => {
    const url = `blob:picture-${String(made.length)}-${String(blob instanceof Blob ? blob.size : 0)}`;
    made.push(url);
    return url;
  };
  URL.revokeObjectURL = (url) => {
    revoked.push(url);
  };
});

afterEach(() => {
  setIdle(false);
});

const picture = (size = 3) => new Blob([new Uint8Array(size)], { type: 'image/jpeg' });

function draw(
  api: Parameters<typeof renderModule>[1]['api'] = {},
  houseAnswer = () => house({ cameras: [{ id: 'camera.driveway', name: 'Driveway' }] }),
) {
  return renderModule(houseModule, {
    at: '/house',
    api: { 'GET /house': houseAnswer, ...api },
  });
}

describe('a camera picture', () => {
  it('is the camera picture, with the camera name for its text', async () => {
    draw({ 'GET /house/cameras/{id}/snapshot': () => picture() });
    const image = await screen.findByRole('img', { name: 'Driveway' });
    expect(image).toHaveAttribute('src', made[0]);
  });

  it('is asked for by the camera id, once, until ten seconds pass', async () => {
    const asked: (string | undefined)[] = [];
    draw({
      'GET /house/cameras/{id}/snapshot': ({ path }) => {
        asked.push(path['id']);
        return picture();
      },
    });
    await screen.findByRole('img', { name: 'Driveway' });
    expect(asked).toEqual(['camera.driveway']);
  });

  it('is not asked for when the house has no cameras', async () => {
    const asked = vi.fn(() => picture());
    draw({ 'GET /house/cameras/{id}/snapshot': asked }, () => house({ cameras: [] }));
    expect(await screen.findByText('No cameras')).toBeVisible();
    expect(asked).not.toHaveBeenCalled();
  });

  it('is not asked for when Home Assistant is not connected, or the house could not be read', async () => {
    const asked = vi.fn(() => picture());
    draw({ 'GET /house/cameras/{id}/snapshot': asked }, () =>
      house({ isConnected: false, cameras: [{ id: 'camera.driveway', name: 'Driveway' }] }),
    );
    const notices = await screen.findAllByText('Home Assistant is not connected');
    expect(notices.length).toBeGreaterThan(0);
    expect(asked).not.toHaveBeenCalled();
  });

  it('stops asking while the wall is idle', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const asked = vi.fn(() => picture());
    draw({ 'GET /house/cameras/{id}/snapshot': asked });
    await screen.findByRole('img', { name: 'Driveway' });
    act(() => {
      setIdle(true);
    });
    const before = asked.mock.calls.length;
    await act(async () => {
      await vi.advanceTimersByTimeAsync(35_000);
    });
    expect(asked.mock.calls.length).toBe(before);
    vi.useRealTimers();
  });

  it("shows the server's sentence, never a broken picture, when it cannot be had", async () => {
    draw({
      'GET /house/cameras/{id}/snapshot': () => refuse(409, 'Home Assistant did not answer.'),
    });
    expect(await screen.findByRole('alert')).toHaveTextContent('Home Assistant did not answer.');
    expect(screen.queryByRole('img', { name: 'Driveway' })).toBeNull();
  });

  it('is replaced by the sentence when the next one fails, not left up as live', async () => {
    let answers = 0;
    const rendered = draw({
      'GET /house/cameras/{id}/snapshot': () => {
        answers += 1;
        return answers === 1 ? picture() : refuse(409, 'Home Assistant did not answer.');
      },
    });
    await screen.findByRole('img', { name: 'Driveway' });
    await act(async () => {
      await rendered.client.refetchQueries({ queryKey: ['house', 'picture'] });
    });
    expect(await screen.findByRole('alert')).toHaveTextContent('Home Assistant did not answer.');
    expect(screen.queryByRole('img', { name: 'Driveway' })).toBeNull();
  });

  it('gives up its address when a newer picture comes, and when the tile goes', async () => {
    let size = 1;
    const rendered = draw({
      'GET /house/cameras/{id}/snapshot': () => {
        size += 1;
        return picture(size);
      },
    });
    await screen.findByRole('img', { name: 'Driveway' });
    await act(async () => {
      await rendered.client.refetchQueries({ queryKey: ['house', 'picture'] });
    });
    await waitFor(() => {
      expect(made.length).toBe(2);
    });
    expect(revoked).toContain(made[0]);
    rendered.unmount();
    expect(revoked).toContain(made[1]);
  });

  it('is not shown to the next reader: a change of reader drops it and revokes its address', async () => {
    let reader = 'Alex';
    const held: { go: () => void } = { go: () => undefined };
    const next = new Promise<void>((done) => {
      held.go = done;
    });
    const asked: string[] = [];
    const rendered = draw({
      'GET /house/cameras/{id}/snapshot': async () => {
        asked.push(reader);
        if (reader === 'Fi') await next;
        return picture(reader === 'Alex' ? 11 : 22);
      },
    });
    const first = await screen.findByRole('img', { name: 'Driveway' });
    expect(first).toHaveAttribute('src', made[0]);
    reader = 'Fi';
    await act(async () => {
      // What a change of reader does to an answer sent to the one before (`dropWhatTheyWereSent`).
      const pictures = rendered.client.getQueryCache().findAll({ queryKey: ['house', 'picture'] });
      for (const query of pictures) query.reset();
      void rendered.client.refetchQueries({ queryKey: ['house', 'picture'], type: 'active' });
      await Promise.resolve();
    });
    await waitFor(() => {
      expect(screen.queryByRole('img', { name: 'Driveway' })).toBeNull();
    });
    expect(revoked).toContain(made[0]);
    held.go();
    const second = await screen.findByRole('img', { name: 'Driveway' });
    expect(second).toHaveAttribute('src', made.at(-1));
    expect(made).toHaveLength(2);
    expect(made[1]).not.toBe(made[0]);
    expect(asked).toEqual(['Alex', 'Fi']);
  });
});
