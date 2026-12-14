/**
The one place that listens for someone being at the screen.

Two readers: the idle rules (how long since the last input) and the API client
(the first request after an input carries `X-HD-Active`, which is what keeps a
PIN session alive on the server). Polling and live refetches never count,
because they do not come through here.
*/

const INPUT_EVENTS = ['pointerdown', 'pointermove', 'keydown', 'wheel', 'touchstart'] as const;

type Listener = () => void;

const listeners = new Set<Listener>();
const state = { lastAt: Date.now(), unreported: false };

function note(): void {
  state.lastAt = Date.now();
  state.unreported = true;
  for (const listener of listeners) listener();
}

// Capture phase on the document: nothing below can stop an input from
// counting, including the read-aloud listener that swallows clicks.
if (typeof document !== 'undefined') {
  for (const type of INPUT_EVENTS) {
    document.addEventListener(type, note, { capture: true, passive: true });
  }
}

/**
When the last pointer or key input happened, in epoch milliseconds. Starts at
page load.
*/
export function lastActivityAt(): number {
  return state.lastAt;
}

/**
True when there has been input the server has not been told about yet.
*/
export function hasUnreportedActivity(): boolean {
  return state.unreported;
}

/**
The API client calls this when a request carries the news, so the next poll
does not claim someone is there.
*/
export function markActivityReported(): void {
  state.unreported = false;
}

/**
Calls the listener on every input. Returns the function that stops it.
*/
export function onActivity(listener: Listener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/**
Forgets everything, as if the page had just loaded. For tests.
*/
export function resetActivity(): void {
  state.lastAt = Date.now();
  state.unreported = false;
}
