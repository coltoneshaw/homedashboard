/**
The wall's icons: 24 x 24, drawn with a round 2.4 stroke in the current
colour. Each is a short list of shapes so the set stays data, not markup.
*/
type Shape =
  | { path: string }
  | { circle: [cx: number, cy: number, r: number] }
  | { rect: [x: number, y: number, width: number, height: number, rx: number] };

const PADLOCK: Shape[] = [{ rect: [5, 11, 14, 9, 2] }, { path: 'M8 11V8a4 4 0 0 1 8 0v3' }];

export const iconShapes = {
  today: [
    { circle: [12, 12, 4] },
    {
      path: 'M12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.5 1.5M17.5 17.5L19 19M5 19l1.5-1.5M17.5 6.5L19 5',
    },
  ],
  calendar: [{ rect: [3, 5, 18, 16, 3] }, { path: 'M3 10h18M8 3v4M16 3v4' }],
  chores: [{ circle: [12, 12, 9] }, { path: 'M8 12.5l3 3 5-6' }],
  meals: [{ path: 'M7 3v8M5 3v4a2 2 0 0 0 4 0V3M7 11v10M17 3c-2 2-2 6 0 8v10' }],
  goals: [{ circle: [12, 12, 9] }, { circle: [12, 12, 5] }, { circle: [12, 12, 1] }],
  house: [{ path: 'M3 11l9-7 9 7M5 10v10h14V10' }],
  movies: [{ rect: [3, 5, 18, 14, 3] }, { path: 'M10 9l5 3-5 3z' }],
  // Money sits behind the parent PIN, so its dock icon is the padlock too.
  money: PADLOCK,
  lock: PADLOCK,
  mic: [{ rect: [9, 3, 6, 11, 3] }, { path: 'M5 11a7 7 0 0 0 14 0M12 18v3' }],
  speak: [{ path: 'M4 9v6h4l5 4V5L8 9z' }, { path: 'M16 9a4 4 0 0 1 0 6M18.5 6.5a8 8 0 0 1 0 11' }],
  back: [{ path: 'M19 12H5M11 6l-6 6 6 6' }],
  plus: [{ path: 'M12 5v14M5 12h14' }],
  check: [{ path: 'M5 12.5l4.5 4.5L19 7' }],
} satisfies Record<string, Shape[]>;

export type IconName = keyof typeof iconShapes;
