import { remember } from './remembered';

/**
Kept in this browser once the app has drawn here: a browser that has drawn
the app is not too old for it, so `public/loadAgain.js` treats a script that
does not parse as one cut short, never as a too-old browser.
*/
export const DREW_KEY = 'wall.drew';

/**
Marks the page drawn: the app is on the screen, so `public/loadAgain.js`, the
net that loads a page whose app never arrived, stands down. Called from one
place, `app/Drawn.tsx`.
*/
export function markDrawn(): void {
  document.documentElement.dataset['drawn'] = '';
  remember(DREW_KEY, '1');
}
