import { createContext } from 'react';

/**
True only where a screen is drawn with no server behind it on purpose: the
test harness, a draft. There, a list of modules that never comes means every
module, page and widget is there. Never inferred from an error: on a real
screen a failed GET /modules holds nothing and says so.
*/
export const ServerlessContext = createContext(false);
