/**
Where a widget is drawn: a wall size, or stacked on a phone.
*/
export type Shape = '1x1' | '2x1' | '2x2' | '4x1' | 'phone';

export interface FaceProperties {
  shape: Shape;
}

export const isPhone = (shape: Shape) => shape === 'phone';

export type Size = 'xs' | 'sm' | 'md' | 'lg';

/**
Body words: 14 on a phone, md on the wall.
*/
export const body = (shape: Shape): Size => (isPhone(shape) ? 'sm' : 'md');

/**
A note under something: 11 on a phone, sm on the wall.
*/
export const note = (shape: Shape): Size => (isPhone(shape) ? 'xs' : 'sm');
