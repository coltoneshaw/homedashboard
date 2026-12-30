/**
What a list tile keeps: which list it shows. 0 is none picked yet.
*/
export interface ListSettings {
  listId: number;
}

/**
Reads a tile's kept settings; anything else is no list picked. Never throws.
*/
export function parseList(raw: unknown): ListSettings {
  if (typeof raw !== 'object' || raw === null || !('listId' in raw)) return { listId: 0 };
  const { listId } = raw;
  return {
    listId: typeof listId === 'number' && Number.isSafeInteger(listId) && listId > 0 ? listId : 0,
  };
}
