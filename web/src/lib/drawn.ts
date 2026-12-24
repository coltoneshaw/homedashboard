/**
Marks the page drawn: the app is on the screen, so `public/loadAgain.js`, the
net that loads a page whose app never arrived, stands down. Called from one
place, `app/Drawn.tsx`.
*/
export function markDrawn(): void {
  document.documentElement.dataset['drawn'] = '';
}
