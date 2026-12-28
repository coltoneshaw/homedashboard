/**
What every Admin section is built from: the table-and-form for a list of
rows, the family, the header each section starts with, and the helpers a
"who" field needs. A module's own Admin sections import from here; the
Admin shell lists them.
*/
export { personChoices, useAdminPeople } from './adminRows';
export { AdminColumns } from './AdminColumns';
export { CrudAdmin, PersonCell } from './CrudAdmin';
export { NewestRows } from './NewestRows';
export { SectionHeader } from './SectionHeader';
