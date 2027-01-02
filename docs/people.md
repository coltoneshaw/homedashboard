# People

People outside the house the family keeps birthdays and anniversaries for: a grandmother, a teacher, a friend. Each is a contact, its own type. A contact is never a person of the household: it is in no household picker, is never given a task, and is not in the people or family tables or types. The module is `internal/contacts`, id `contacts`, shown as People. Its screen is the page `/people` (the thing `contacts.page`, open to everyone to start); a contact's own page comes later.

## A contact

A contact has a name (1 to 80 characters), an optional `who` line ("Jo's mother", 1 to 80), `isParentsOnly`, and up to 20 dates. It may also have a `group` (`family`, `friend`, `neighbor`, `school`, `work` or `other`), `relatedTo` (a household person by id), `asTheir` (1 to 40, "mother"), `likes` and `allergies` (1 to 200 each). Likes and allergies go to everyone who may see the contact, a kid too. A date is a `kind` (`birthday`, `anniversary`, or `other` with a `label` of 1 to 40), a month, a day and an optional year (1900 to 2200). The day must exist in the month; February 29 is allowed with or without a year, and with a year only when that year is a leap year. The schema holds every one of these as well as the validation.

## Who it is to the family

When `relatedTo` and `asTheir` are both set, the server writes `who` as "<first name>'s <asTheir>" ("Jo's mother"). The typed `who` stays stored. The related person's name follows the household rule of `GET /people`: an active person is named to every reader. When that person is set inactive or removed (the key is `ON DELETE SET NULL`), `relatedTo` is left out and the typed `who` shows again.

## The private part

A phone (up to 40), an email (up to 200, shaped like one), an address (up to 300) and notes (up to 2000) live in their own table, `contact_details`, so no ordinary read of `contacts` can select them. They go to a parent signed in as a person (PIN or sign-in proxy) and to nobody else: only in `GET /contacts/{id}` and the answers of that parent's writes, as `details`. For a kid, the bare wall, a locked wall and a token of any scope, admin included, the key is absent, not empty. `GET /contacts` never sends it. The values are never in a log line, an Admin log line, an event, a notice, a push line, the calendar, Today, or anything Talk or Read to me can read: a save records "<name>: details changed" and no value, and a test checks the log, the events, Admin's log and the notices for each stored value.

## Routes

- `GET /contacts`: the contacts the reader may see, soonest next date first.
- `GET /contacts/{id}`: one contact, 404 when the reader may not see it.
- `POST /contacts`, `PATCH /contacts/{id}`, `PUT /contacts/{id}/dates` (the whole list in one save) and `DELETE /contacts/{id}`: a parent only. Each tells `contacts`, `calendar` and `today`, and records a line by name (Added, Changed or Renamed, Saved dates, Removed).
- `PATCH /contacts/{id}` keeps what it is not sent; each optional field has a clear flag (`clearWho`, `clearGroup`, `clearRelatedTo`, `clearAsTheir`, `clearLikes`, `clearAllergies`), and an empty string clears too. A field and its clear flag together answer 422. `relatedTo` of someone not active in the household answers 422.
- `PUT /contacts/{id}/details`: a parent signed in as a person only (a service token of any scope gets 403). The whole part in one save; an empty field clears it and an empty body clears them all. Tells `contacts`.

## The next date

Each contact carries `next`: its soonest date from today on, counted with the server's clock in the household's zone. Today counts (`daysAway` 0). A February 29 date falls on February 28 in other years. `years` (the age or the anniversary) is sent only when the year is known.

## Who sees

A parent sees every contact. A kid, the bare wall and a read token see the contacts not marked `isParentsOnly`, and only while the thing `contacts.all` is open to them (it starts open; a parent may keep it to the parents in Admin). A contact they may not see is not in the list, answers 404 by id, and none of its dates reach the calendar or Today. The stored flag is the one truth: there is no thing per contact. The one function that reads what a reader may see is `visible` in `internal/contacts`.

## On the calendar and Today

The dates are offered as the calendar kind `special_date`, whole day, titled by the server ("Rose's birthday", "Rose's anniversary", "Rose: Name day"), with the same reader rule. Today shows them. They carry no page yet: the People page for one contact (`/people/:id`) is not on main. When it is, the dates gain it.
