import { calendarShows } from './adminFixtures';
import type { CalendarRow } from './adminFixtures';
import { personChoices, rowActions, useAdmin } from './adminStore';
import { CrudAdmin, PersonCell } from './CrudAdmin';

const blank: CalendarRow = { id: '', name: '', personId: '', shows: 'Everything' };

/**
Admin, Calendar: which calendars feed the wall, whose each one is, and what it shows.
*/
export function CalendarAdmin() {
  const [calendars, setCalendars] = useAdmin('calendars');
  const [people] = useAdmin('people');
  return (
    <CrudAdmin
      title="Calendar"
      about="Calendars that feed the wall. Busy only shows the time without the words. Hidden keeps it off the wall."
      addLabel="Add a calendar"
      rows={calendars}
      blank={blank}
      nameOf={(calendar) => calendar.name}
      columns={[
        { header: 'Calendar', cell: (calendar) => calendar.name },
        {
          header: 'Whose',
          cell: (calendar) => (
            <PersonCell
              person={people.find((person) => person.id === calendar.personId)}
              nobody="Everyone"
            />
          ),
        },
        { header: 'On the wall', cell: (calendar) => calendar.shows },
      ]}
      fields={[
        { kind: 'text', key: 'name', label: 'Calendar name', isRequired: true },
        {
          kind: 'select',
          key: 'personId',
          label: 'Whose',
          options: personChoices(people, 'Everyone'),
        },
        { kind: 'select', key: 'shows', label: 'On the wall', options: calendarShows },
      ]}
      {...rowActions(calendars, setCalendars)}
    />
  );
}
