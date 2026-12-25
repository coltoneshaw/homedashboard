import { createContext, use } from 'react';
import type { Speaker } from './speech';
import { webSpeaker } from './webSpeaker';

/**
What says a sentence on this screen: the wall's own speaker unless a test passes another. Whether
Read is offered at all is `useIsSpeechAvailable`.
*/
export const SpeakerContext = createContext<Speaker>(webSpeaker());

export function useSpeaker(): Speaker {
  return use(SpeakerContext);
}
