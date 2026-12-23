import { act, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { idlePhotos } from '@/test/wireFixtures';
import { useIdleAlbum } from './useIdleAlbum';

function Probe({ isIdle }: { isIdle: boolean }) {
  const album = useIdleAlbum(isIdle);
  return <p>{album.kind === 'photos' ? `photos ${String(album.photos.length)}` : album.kind}</p>;
}

afterEach(() => {
  vi.useRealTimers();
});

describe('the idle album', () => {
  it('is read again each hour while the wall is idle', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    let asked = 0;
    stubApi({
      'GET /idle/photos': () => {
        asked += 1;
        return idlePhotos();
      },
    });
    renderUi(<Probe isIdle />);
    expect(await screen.findByText('photos 24')).toBeInTheDocument();
    expect(asked).toBe(1);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(59 * 60 * 1000);
    });
    expect(asked).toBe(1);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(2 * 60 * 1000);
    });
    expect(asked).toBe(2);
  });

  it.each([
    ['the sample set', idlePhotos(), 'photos 24'],
    [
      'an album with photos',
      idlePhotos({ state: 'photos', photos: idlePhotos().photos.slice(0, 9) }),
      'photos 9',
    ],
    ['an empty album', idlePhotos({ state: 'empty', photos: [] }), 'empty'],
    ['no album', idlePhotos({ state: 'notFound', photos: [] }), 'none'],
    ['photos with none in them', idlePhotos({ state: 'photos', photos: [] }), 'none'],
  ])('reads %s', async (_name, answer, shown) => {
    stubApi({ 'GET /idle/photos': () => answer });
    renderUi(<Probe isIdle />);
    expect(await screen.findByText(shown)).toBeInTheDocument();
  });

  it('asks nothing until the wall is idle', async () => {
    let asked = 0;
    stubApi({
      'GET /idle/photos': () => {
        asked += 1;
        return idlePhotos();
      },
    });
    renderUi(<Probe isIdle={false} />);
    expect(await screen.findByText('loading')).toBeInTheDocument();
    expect(asked).toBe(0);
  });
});
