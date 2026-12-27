import { createContext } from 'react';
import type { OutputAnswer } from '@/lib/wire';

/**
The answer a picture in the gallery draws in place of asking the server: a
ready tile's made-up numbers in its output's own unit, so its card is drawn
exactly as the linked tile draws a real answer. Left out, a linked tile reads
its number.
*/
export const SampleMetric = createContext<OutputAnswer | undefined>(undefined);
