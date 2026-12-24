/**
A parent's PIN for one write, as the parts of the app below the screens see
it. When the server refuses a write that a parent could make (403 with the
type `parent_needed`), `lib/api.ts` asks a parent for their PIN here and
sends the same write once more with it. The PIN rides on that one request
and is kept nowhere: not in a store, state that outlives the pad, storage,
a log, an error or a query key.

The shell says how to ask (`holdParentAsk`). Only `lib/api.ts` asks
(`throughParent`); no screen or module handles the refusal itself.
*/

/**
How one PIN the parent typed went. `done`: the write has its answer and the
pad closes. `again`: the PIN opened nothing (wrong, or not a parent's); the
pad shows the sentence and takes another. `stop`: the screen takes no PIN
for a while; the pad shows the sentence and takes no more.
*/
export type Tried =
  | { outcome: 'done' }
  | { outcome: 'again'; sentence: string }
  | { outcome: 'stop'; sentence: string };

/**
Sends the write once with this PIN and says how it went.
*/
export type TryPin = (pin: string) => Promise<Tried>;

/**
Asks a parent for their PIN, calling `tryPin` with each one typed. Resolves
when the pad is closed: after a try that was done, or when they walk away.
*/
type AskParent = (tryPin: TryPin) => Promise<void>;

const parent = {
  ask: undefined as AskParent | undefined,
  // How many shells hold the pad now: exactly one, or a second one's going
  // away would clear the first one's question.
  holders: 0,
  // One question at a time: a second write waits for the first to be over.
  turn: Promise.resolve() as Promise<unknown>,
};

/**
Says how to ask a parent for their PIN. Called by the shell; with no
argument there is nobody to ask, and a refusal goes to the caller as it came.
*/
export function holdParentAsk(ask?: AskParent): void {
  parent.ask = ask;
  parent.holders = ask ? parent.holders + 1 : Math.max(0, parent.holders - 1);
}

/**
How many shells hold the pad now. For tests: it must be exactly one.
*/
export function parentAskHolders(): number {
  return parent.holders;
}

async function over(turn: Promise<unknown>): Promise<void> {
  try {
    await turn;
  } catch {
    // Whoever made that write hears about it; the queue does not care.
  }
}

async function takeTurn(before: Promise<unknown>, tryPin: TryPin): Promise<{ isAsked: boolean }> {
  await before;
  // Who asks is read once it is this write's turn: a pad that went away while
  // it waited cannot be asked, and the write gets its first refusal.
  const ask = parent.ask;
  if (!ask) return { isAsked: false };
  // Once a try is done or stopped, no more go out, whatever the pad does.
  let last: Tried | undefined;
  let sending: Promise<unknown> = Promise.resolve();
  await ask(async (pin) => {
    if (last && last.outcome !== 'again') return last;
    const tried = tryPin(pin);
    sending = tried;
    last = await tried;
    return last;
  });
  // A pad closed while a try was out waits for its answer: it may have been made.
  await over(sending);
  return { isAsked: true };
}

/**
Asks a parent for their PIN and lets `tryPin` send the write with each one
typed, until one is done, the screen stops taking PINs or the pad is
closed. With nobody to ask it sends nothing. `isAsked` is true when a pad was put up (whatever came of it),
false when there was none to put up.
*/
export function throughParent(tryPin: TryPin): Promise<{ isAsked: boolean }> {
  if (!parent.ask) {
    // Every shell mounts the pad (`Screen`, or `ShellRules` beside it): a
    // shell without one is a bug, never a quiet "This needs a parent."
    if (import.meta.env.DEV) {
      console.error("A write needs a parent's PIN and no shell holds the PIN pad.");
    }
    return Promise.resolve({ isAsked: false });
  }
  const turn = takeTurn(parent.turn, tryPin);
  parent.turn = over(turn);
  return turn;
}
