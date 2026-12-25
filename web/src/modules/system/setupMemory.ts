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

const TYPED_KEY = 'claim.setupTyped';
const GO_ON_KEY = 'onboarding.goOn';

/**
What the setup steps keep across a reload, besides which step: only these four
plain words. The code and the PIN are never in it.
*/
export interface TypedSetup {
  householdName: string;
  timezone: string;
  name: string;
  color: string;
}

const typedKeys = ['householdName', 'timezone', 'name', 'color'] as const;

/**
What was typed on the Household and You steps before a reload.
*/
export function readTyped(): Partial<TypedSetup> {
  try {
    const parsed: unknown = JSON.parse(read(TYPED_KEY) ?? '{}');
    if (typeof parsed !== 'object' || parsed === null) return {};
    const found: Partial<TypedSetup> = {};
    for (const key of typedKeys) {
      const value = (parsed as Record<string, unknown>)[key];
      if (typeof value === 'string') found[key] = value;
    }
    return found;
  } catch {
    return {};
  }
}

/**
Keeps the typed steps, beside what an earlier step kept. Only the four known keys are
written, whatever is handed in.
*/
export function keepTyped(typed: Partial<TypedSetup>) {
  const before = readTyped();
  const only: Partial<TypedSetup> = {};
  for (const key of typedKeys) {
    const value = typed[key] ?? before[key];
    if (value !== undefined) only[key] = value;
  }
  write(TYPED_KEY, JSON.stringify(only));
}

/**
Forgets the typed steps, once setup is sent.
*/
export function forgetTyped() {
  write(TYPED_KEY, undefined);
}

/**
Whether the person is in the middle of setup in this tab: after the setup call
they go straight to the next step, not to the list of what is left.
*/
export function isGoingOn(): boolean {
  return read(GO_ON_KEY) === '1';
}

/**
Remembers that setup is going on in this tab, or forgets it.
*/
export function keepGoingOn(isOn: boolean) {
  write(GO_ON_KEY, isOn ? '1' : undefined);
}
