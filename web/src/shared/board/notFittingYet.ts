/**
Boards that do not fit their window yet, each with why. Temporary: their
tiles' rows do not step down inside a page-high box, so on a fitted board a
row would be cut inside the tile. Until they do, these boards behave exactly
as before pages (the page scrolls). The follow-up that steps House and Meals
down deletes this list and its row in app/boardsFit.test.ts, which holds it
to exactly these two so it cannot grow.
*/
export const notFittingYet: Readonly<Record<string, string>> = {
  house: 'Speakers and Scenes rows do not step down yet, follow-up after pull request 696',
  meals: "The week's day cards do not step down yet, follow-up after pull request 687",
};
