/**
Boards that do not fit their window yet, each with why. Temporary: their
tiles' rows do not step down inside a page-high box, so on a fitted board a
row would be cut inside the tile. Until they do, these boards behave exactly
as before pages (the page scrolls). The follow-up (issue 704) that steps
House down deletes this list and its row in app/boardsFit.test.ts, which
holds it to exactly House so it cannot grow.
*/
export const notFittingYet: Readonly<Record<string, string>> = {
  house: 'Speakers and Scenes rows do not step down yet, follow-up in issue 704',
};
