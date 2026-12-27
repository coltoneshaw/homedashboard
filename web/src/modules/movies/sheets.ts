/**
The film sheet's id. Its subject is the film's id.
*/
export const FILM_SHEET = 'movies.film';

/**
The id a shelf's full list goes by. Its subject is the shelf: new, home,
waiting or coming, or a search made with `searchSubject`.
*/
export const SHELF_SHEET = 'movies.shelf';

const SEARCH = 'q:';

/**
The shelf sheet's subject for a search.
*/
export function searchSubject(text: string): string {
  return `${SEARCH}${text}`;
}

/**
What a shelf sheet's subject searches for, or nothing when it names a shelf.
*/
export function searchText(subject: string | undefined): string | undefined {
  return subject?.startsWith(SEARCH) ? subject.slice(SEARCH.length) : undefined;
}
