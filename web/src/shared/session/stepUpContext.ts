import { createContext } from 'react';

/**
What a step-up asks for: any parent, or one particular person.
*/
export type StepUpTarget = { role: 'parent' } | { personId: number };

/**
How a step-up ended: `unlocked` once that parent or person is unlocked on this
screen (at once when they already are), `dismissed` when the PIN pad is closed
without it.
*/
export type StepUpResult = 'unlocked' | 'dismissed';

export type StepUp = (target: StepUpTarget) => Promise<StepUpResult>;

export const StepUpContext = createContext<StepUp | null>(null);
