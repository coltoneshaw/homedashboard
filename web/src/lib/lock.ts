/**
Kid lock, as the parts of the app below the screens see it. A locked screen
shows everything and takes no change until a parent taps their PIN. The
server is what refuses (423); this is how the app turns that refusal into
a question and tries again, in one place, so no screen or module has to
know the lock exists.

The shell says whether the lock is held and how to ask (`holdLock`).
`lib/api.ts` and the sample stores send a change through `throughLock`.
*/

/**
Called when the change the PIN was for is over: it signs the parent out
again, so the next change asks again.
*/
export type Finish = () => Promise<void>;

/**
Asks for a parent's PIN. Resolves with how to finish, or with nothing when
whoever was asked walked away.
*/
type AskForPin = () => Promise<Finish | undefined>;

/**
`isAsked` is false when no pad could be put up at all, and true when one was and was closed without
a PIN: the second is a person's own choice, and says nothing.
*/
type Passed<Value> = { isOpen: true; value: Value } | { isOpen: false; isAsked: boolean };

const lock = {
  isHeld: false,
  ask: undefined as AskForPin | undefined,
  // How many shells hold the lock's question now: exactly one.
  holders: 0,
  // One question at a time: a second change waits for the first to be over.
  turn: Promise.resolve() as Promise<unknown>,
};

/**
Says whether this screen is locked against whoever is at it, and how to ask
for a PIN. Called by the shell; with no arguments the lock is let go.
*/
export function holdLock(isHeld = false, ask?: AskForPin): void {
  lock.isHeld = isHeld;
  lock.ask = ask;
  lock.holders = ask ? lock.holders + 1 : Math.max(0, lock.holders - 1);
}

/**
True while a shell holds the lock's PIN pad. The away wall holds none: a
locked change there goes through the parent's pad, with the PIN on that one
write.
*/
export function hasLockPad(): boolean {
  return lock.ask !== undefined;
}

/**
How many shells hold the lock's question now. For tests: it must be
exactly one.
*/
export function lockAskHolders(): number {
  return lock.holders;
}

/**
Waits for a turn to be over, however it ended: the next in line still gets theirs.
*/
async function over(turn: Promise<unknown>): Promise<void> {
  try {
    await turn;
  } catch {
    // Whoever made that change hears about it; the queue does not care.
  }
}

async function takeTurn<Value>(
  before: Promise<unknown>,
  ask: AskForPin,
  run: () => Promise<Value>,
): Promise<Passed<Value>> {
  await before;
  const finish = await ask();
  if (!finish) return { isOpen: false, isAsked: true };
  try {
    return { isOpen: true, value: await run() };
  } finally {
    await finish();
  }
}

/**
Asks for a parent's PIN, then runs the change, then signs the parent out
again. `isOpen` is false when nobody could be asked or nobody answered, and
the change was not made.
*/
export function throughLock<Value>(run: () => Promise<Value>): Promise<Passed<Value>> {
  const ask = lock.ask;
  if (!ask) {
    // A locked screen refused it, and no shell holds the PIN pad: a bug.
    if (import.meta.env.DEV) {
      console.error(
        "A change on a locked screen needs a parent's PIN and no shell holds the PIN pad.",
      );
    }
    return Promise.resolve({ isOpen: false, isAsked: false });
  }
  const turn = takeTurn(lock.turn, ask, run);
  lock.turn = over(turn);
  return turn;
}
