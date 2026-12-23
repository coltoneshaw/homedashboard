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

/**
Lets the pictures (ready at once here: the test browser decodes nothing)
settle, so the screen comes on.
*/
async function settle() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 0));
  });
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
    await settle();
    expect(drawn().some((source) => source.includes('sample-square'))).toBe(true);
    await act(async () => {
      fireEvent.click(screen.getByRole('button', { name: 'Next answer' }));
      await new Promise((resolve) => setTimeout(resolve, 0));
    });
    expect(drawn().filter((source) => source.includes(gone))).toEqual([]);
  });
});

function Shown({ album }: { album: IdleAlbum }) {
  return (
    <IdleScreen
      album={album}
      canConnect={false}
      onWake={() => undefined}
      onConnect={() => undefined}
    />
  );
}

describe('an album of photos', () => {
  it.each([
    { name: 'all tall', photos: make('album', 'tall', 20), places: 8, distinct: 8 },
    { name: 'all wide', photos: make('album', 'wide', 20), places: 8, distinct: 8 },
    {
      name: 'wide and tall',
      photos: [...make('album', 'wide', 8), ...make('album', 'tall', 20)],
      places: 8,
      distinct: 8,
    },
    { name: 'more than the slots', photos: make('album', 'square', 9), places: 8, distinct: 8 },
    { name: 'five photos', photos: make('album', 'tall', 5), places: 8, distinct: 5 },
    { name: 'three photos', photos: make('album', 'wide', 3), places: 3, distinct: 3 },
    { name: 'two photos', photos: make('album', 'tall', 2), places: 2, distinct: 2 },
    { name: 'one photo', photos: make('album', 'tall', 1), places: 1, distinct: 1 },
  ])('fills every place: $name', async ({ photos, places, distinct }) => {
    stubApi({ 'GET /session': () => session() });
    renderUi(<Shown album={photosOf(photos)} />);
    await settle();
    const slots = [...document.querySelectorAll('[data-slot]')];
    expect(slots).toHaveLength(places);
    for (const slot of slots) expect(slot.querySelector('img')).not.toBeNull();
    expect(new Set(drawn().map((source) => source.split('?', 1)[0]))).toHaveProperty(
      'size',
      distinct,
    );
  });

  it('keeps the upper middle of a tall photo in a wide slot', async () => {
    stubApi({ 'GET /session': () => session() });
    renderUi(<Shown album={photosOf(make('album', 'tall', 20))} />);
    await settle();
    const big = document.querySelector<HTMLImageElement>('[data-slot="big"] img');
    const tall = document.querySelector<HTMLImageElement>('[data-slot="tall-1"] img');
    expect(big?.style.objectPosition).toBe('50% 30%');
    expect(tall?.style.objectPosition).toBe('');
  });

  it('shows the clock and a card with no photo', () => {
    stubApi({ 'GET /session': () => session() });
    renderUi(<Shown album={{ kind: 'none' }} />);
    expect(document.querySelectorAll('[data-slot]')).toHaveLength(0);
    expect(screen.getByRole('heading', { name: 'No photo album yet' })).toBeInTheDocument();
  });
});
