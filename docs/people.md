# People

People outside the house the family keeps birthdays and anniversaries for: a grandmother, a teacher, a friend. Each is a contact, its own type. A contact is never a person of the household: it is in no household picker, is never given a task, and is not in the people or family tables or types. The module is `internal/contacts`, id `contacts`, shown as People. Its screen is the page `/people` (the thing `contacts.page`, open to everyone to start); a contact's own page comes later.

## A contact

A contact has a name (1 to 80 characters), an optional `who` line ("Jo's mother", 1 to 80), `isParentsOnly`, and up to 20 dates. A date is a `kind` (`birthday`, `anniversary`, or `other` with a `label` of 1 to 40), a month, a day and an optional year (1900 to 2200). The day must exist in the month; February 29 is allowed with or without a year, and with a year only when that year is a leap year. The schema holds every one of these as well as the validation.

## Routes

- `GET /contacts`: the contacts the reader may see, soonest next date first.
- `GET /contacts/{id}`: one contact, 404 when the reader may not see it.
- `POST /contacts`, `PATCH /contacts/{id}`, `PUT /contacts/{id}/dates` (the whole list in one save) and `DELETE /contacts/{id}`: a parent only. Each tells `contacts`, `calendar` and `today`, and records a line by name (Added, Changed or Renamed, Saved dates, Removed).

## The next date

Each contact carries `next`: its soonest date from today on, counted with the server's clock in the household's zone. Today counts (`daysAway` 0). A February 29 date falls on February 28 in other years. `years` (the age or the anniversary) is sent only when the year is known.

## Who sees

A parent sees every contact. A kid, the bare wall and a read token see the contacts not marked `isParentsOnly`, and only while the thing `contacts.all` is open to them (it starts open; a parent may keep it to the parents in Admin). A contact they may not see is not in the list, answers 404 by id, and none of its dates reach the calendar or Today. The stored flag is the one truth: there is no thing per contact. The one function that reads what a reader may see is `visible` in `internal/contacts`.

## On the calendar and Today

The dates are offered as the calendar kind `special_date`, whole day, titled by the server ("Rose's birthday", "Rose's anniversary", "Rose: Name day"), with the same reader rule. Today shows them. They carry no page yet: the tap opens a contact's own page, which comes later.
