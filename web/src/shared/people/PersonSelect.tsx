import { Select } from '@mantine/core';
import type { Person } from '@/lib/wire';
import { usePeople } from './usePeople';

interface PersonSelectProperties {
  label: string;
  value: number | null;
  onChange: (personId: number | null) => void;
  /**
  Offers only parents, or only kids. (Not called `role`: on a JSX element that
  reads as an ARIA role.)
  */
  only?: Person['role'] | undefined;
  /**
  Lets the choice be cleared back to nobody.
  */
  clearable?: boolean;
  required?: boolean;
  /**
  A validation message from the form.
  */
  error?: string | undefined;
}

/**
Picks one of the family, for Admin forms: who a chore is for, who a task is
assigned to.
*/
export function PersonSelect({
  label,
  value,
  onChange,
  only,
  clearable = false,
  required = false,
  error,
}: PersonSelectProperties) {
  const people = usePeople();
  const offered = (people.data ?? []).filter(
    (person) => only === undefined || person.role === only,
  );
  return (
    <Select
      label={label}
      placeholder={people.isPending ? 'Loading…' : 'Pick someone'}
      data={offered.map((person) => ({ value: String(person.id), label: person.name }))}
      value={value === null ? null : String(value)}
      onChange={(next) => {
        onChange(next === null ? null : Number(next));
      }}
      disabled={people.isPending}
      clearable={clearable}
      required={required}
      error={people.isError ? `Could not load the family: ${people.error.message}` : error}
    />
  );
}
