/**
What every Admin section is built from: the table-and-form for a list of
rows, kept by the server (`useServerRows`),
the family, and the helpers a "who" field needs. A
module's own Admin sections import from here; the Admin shell lists them.
*/
export { personChoices, useAdminPeople } from './adminRows';
export { CrudAdmin, PersonCell } from './CrudAdmin';
export { useServerRows } from './useServerRows';
