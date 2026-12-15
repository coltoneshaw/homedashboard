/**
What every Admin section is built from: the table-and-form for a list of
rows, the family as Admin keeps it, and the helpers a "who" field needs. A
module's own Admin sections import from here; the Admin shell lists them.
*/
export { personChoices, rowActions, useAdminPeople } from './adminRows';
export type { PersonRow } from './adminRows';
export { CrudAdmin, PersonCell } from './CrudAdmin';
