import { createContext } from 'react';
import type { Metric } from './metric';

/**
The number a picture in the gallery draws in place of asking the server: a
ready tile's made-up reading, so its card looks as the linked tile will. Left
out, a linked tile reads its number.
*/
export const SampleMetric = createContext<Metric | undefined>(undefined);
