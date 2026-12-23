const FIRST_TIME_KEY = 'claim.firstTime';
const STEP_KEY = 'claim.setupStep';

/*
What the claim and setup screens keep across a reload, in this tab only. Only
two plain words are ever written: that the setup screen is open, and that it was
on the details step. The setup code and a PIN are never written down. A browser
that refuses storage just starts on the code.
*/

function read(key: string): string | null {
  try {
    return sessionStorage.getItem(key);
  } catch {
    return null;
  }
}

function write(key: string, value: string | undefined) {
  try {
    if (value === undefined) sessionStorage.removeItem(key);
    else sessionStorage.setItem(key, value);
  } catch {
    // Storage is off; the step is just not kept.
  }
}

/**
Whether the setup screen was open before a reload.
*/
export function wasFirstTime(): boolean {
  return read(FIRST_TIME_KEY) === '1';
}

/**
Remembers that the setup screen is open, or forgets it.
*/
export function keepFirstTime(isOn: boolean) {
  write(FIRST_TIME_KEY, isOn ? '1' : undefined);
}

/**
Whether setup was on the details step before a reload.
*/
export function wasOnDetails(): boolean {
  return read(STEP_KEY) === 'details';
}

/**
Remembers that setup is on the details step, or forgets it.
*/
export function keepStep(step: 'details' | undefined) {
  write(STEP_KEY, step);
}
