import { act, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { idlePhoto, idlePhotos } from '@/test/wireFixtures';
import { useIdleAlbum } from './useIdleAlbum';

function Probe({ isIdle }: { isIdle: boolean }) {
  const album = useIdleAlbum(isIdle);
  if (album.kind !== 'photos') return <p>{album.kind}</p>;
  return (
    <>
      <p>{`photos ${String(album.photos.length)}`}</p>
      <p data-testid="focus">{JSON.stringify(album.photos[0]?.focus ?? null)}</p>
    </>
  );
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

  // The server's focus fields are not in the wire types yet, so these answers carry them as extras.
  it.each([
    ['a face at the top left', { focusX: 0.1, focusY: 0.2 }, { x: 0.1, y: 0.2 }],
    ['a face at the bottom right', { focusX: 0.9, focusY: 0.85 }, { x: 0.9, y: 0.85 }],
    ['no face', {}, null],
    ['only one of the two', { focusX: 0.5 }, null],
    ['one outside 0 to 1', { focusX: 1.5, focusY: 0.5 }, null],
    ['one that is not a number', { focusX: '0.5', focusY: 0.5 }, null],
  ])('keeps the focus for %s', async (_name, extra, focus) => {
    const photo = { ...idlePhoto({ id: 'p-1' }), ...extra };
    stubApi({ 'GET /idle/photos': () => idlePhotos({ state: 'photos', photos: [photo] }) });
    renderUi(<Probe isIdle />);
    expect(await screen.findByText('photos 1')).toBeInTheDocument();
    expect(screen.getByTestId('focus')).toHaveTextContent(JSON.stringify(focus));
  });
});
