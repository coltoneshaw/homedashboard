import { useContext } from 'react';
import { type StepUp, StepUpContext } from './stepUpContext';

/**
Returns the function that asks for a PIN when one is needed:

    const stepUp = useStepUp();
    if ((await stepUp({ role: 'parent' })) === 'unlocked') navigate('/admin');

It resolves `unlocked` once a parent, or the given person, is unlocked, and
`dismissed` when the pad is closed without it. Both layouts host the pad.
*/
export function useStepUp(): StepUp {
  const stepUp = useContext(StepUpContext);
  if (stepUp === null) throw new Error('useStepUp needs a StepUpProvider above it');
  return stepUp;
}
