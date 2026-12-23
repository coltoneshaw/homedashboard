import { act, fireEvent, screen } from '@testing-library/react';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { Button } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { IdleScreen } from './IdleScreen';
import type { IdleAlbum } from './IdleScreen';
import { everyPace } from './collage';
import type { Photo, Shape } from './collage';

function make(from: string, shape: Shape, count: number): Photo[] {
  return Array.from({ length: count }, (_, index) => ({
    id: `${from}-${shape}${String(index)}`,
    shape,
    url: `/api/v1/idle/photos/${from}-${shape}${String(index)}/image`,
    color: '#445566',
  }));
}

function photosOf(photos: Photo[]): IdleAlbum {
  return { kind: 'photos', photos, pace: everyPace, dimPercent: 100 };
}

const samples = photosOf([
  ...make('sample', 'wide', 9),
  ...make('sample', 'tall', 6),
  ...make('sample', 'square', 9),
]);

function Wall({ first, next }: { first: IdleAlbum; next: IdleAlbum }) {
  const [album, setAlbum] = useState(first);
  return (
    <>
      <Button
        onClick={() => {
          setAlbum(next);
        }}
      >
        Next answer
      </Button>
      <IdleScreen
        album={album}
        canConnect={false}
        onWake={() => undefined}
        onConnect={() => undefined}
      />
    </>
  );
}

function drawn() {
  // A slot that gets a new photo plays its change over the old one: what it
  // shows is the layer coming in.
  return [...document.querySelectorAll('[data-slot] [data-layer="in"] img')].map(
    (image) => image.getAttribute('src') ?? '',
  );
}

describe('a new answer from the server', () => {
  it.each([
    { name: 'all tall', next: photosOf(make('album', 'tall', 20)) },
    { name: 'all wide', next: photosOf(make('album', 'wide', 20)) },
    {
      name: 'wide and tall',
      next: photosOf([...make('album', 'wide', 8), ...make('album', 'tall', 20)]),
    },
    { name: 'one photo', next: photosOf(make('album', 'tall', 1)) },
    {
      name: 'the squares taken out',
      next: photosOf([...make('sample', 'wide', 9), ...make('sample', 'tall', 6)]),
      gone: 'sample-square',
    },
  ])('leaves nothing from before on the wall: $name', async ({ next, gone = 'sample' }) => {
    stubApi({ 'GET /session': () => session() });
    renderUi(<Wall first={samples} next={next} />);
    expect(drawn().some((source) => source.includes('sample-square'))).toBe(true);
    await act(async () => {
      fireEvent.click(screen.getByRole('button', { name: 'Next answer' }));
      await new Promise((resolve) => setTimeout(resolve, 0));
    });
    expect(drawn().filter((source) => source.includes(gone))).toEqual([]);
  });
});
