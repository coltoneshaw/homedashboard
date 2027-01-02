# People

People outside the house the family keeps birthdays and anniversaries for: a grandmother, a teacher, a friend. Each is a contact, its own type. A contact is never a person of the household: it is in no household picker, is never given a task, and is not in the people or family tables or types. The module is `internal/contacts`, id `contacts`, shown as People. Its screen is the page `/people` (the thing `contacts.page`, open to everyone to start); a contact's own page comes later.

## A contact

A contact has a name (1 to 80 characters), an optional `who` line ("Jo's mother", 1 to 80), `isParentsOnly`, and up to 20 dates. It may also have a `group` (`family`, `friend`, `neighbor`, `school`, `work` or `other`), `relatedTo` (a household person by id), `asTheir` (1 to 40, "mother"), `likes` and `allergies` (1 to 200 each). Likes and allergies go to everyone who may see the contact, a kid too. A date is a `kind` (`birthday`, `anniversary`, or `other` with a `label` of 1 to 40), a month, a day and an optional year (1900 to 2200). The day must exist in the month; February 29 is allowed with or without a year, and with a year only when that year is a leap year. The schema holds every one of these as well as the validation.

## Who it is to the family

When `relatedTo` and `asTheir` are both set, the server writes `who` as "<first name>'s <asTheir>" ("Jo's mother"). The typed `who` stays stored. The related person's name follows the household rule of `GET /people`: an active person is named to every reader. When that person is set inactive or removed (the key is `ON DELETE SET NULL`), `relatedTo` is left out and the typed `who` shows again.

## The private part

A phone (up to 40), an email (up to 200, shaped like one), an address (up to 300) and notes (up to 2000) live in their own table, `contact_details`, so no ordinary read of `contacts` can select them. They go to a parent signed in as a person (PIN or sign-in proxy) and to nobody else: only in `GET /contacts/{id}` and the answers of that parent's writes, as `details`. For a kid, the bare wall, a locked wall and a token of any scope, admin included, the key is absent, not empty. `GET /contacts` never sends it. The values are never in a log line, an Admin log line, an event, a notice, a push line, the calendar, Today, or anything Talk or Read to me can read: a save records "<name>: details changed" and no value, and a test checks the log, the events, Admin's log and the notices for each stored value.

## Keeping in touch

A parent may set how often they mean to call or see a contact, every 1 to 52 weeks (`contacts.every_weeks`), and log each call or visit (`contact_touches`: the contact, `call` or `visit`, the day, and which parent logged it). A call and a visit count the same. The part follows the private part's rule exactly: it goes to a parent signed in as a person, as `touch`, only in `GET /contacts/{id}` and the answers of that parent's writes, and to nobody else; a token of any scope is refused its writes.

- `everyWeeks` is absent when no rhythm is set.
- `lastCalled` and `lastSaw` are the newest call and the newest visit.
- `isLate` is true when a rhythm is set and the newest call or visit is more than that many weeks old, or there is none. It is never true without a rhythm, and being late raises no notice.
- `weeks` is always 26 weeks, oldest first, the last this week. A week starts on Monday, the week the rest of the house uses (`dates.Monday`), counted from the server's today in the household's zone. A week is marked when it holds a call or a visit.
- `log` is the calls and visits, newest first, the latest 50. `by` is absent once the parent who logged it is removed (the row stays, `by_id` is set to null).

A day is never in the future and not more than five years back (422). Removing a contact removes its log. The record says "<name>: called", "<name>: saw" or "<name>: called, taken back" and no day; Admin's log is for parents only. No day, kind or rhythm is in an event, a notice, the list, the calendar, Today, or anything read aloud.

## Gift ideas

A contact may have one list of gift ideas, the list kind `contacts.gifts` (ticks, cap 100, nothing tidied away). It is a held list (`docs/lists.md`, "Held lists"): made under the thing `contacts.<id>`, `ModuleManaged` and `StaysHeld`, linked by `contacts.gift_list_id`. The contact carries it as `giftListId`.

- `POST /contacts/{id}/gifts` (`{name}`) makes the list with the first idea, or adds to it after. A parent only: a parent signed in as a person or a token with the admin scope, as with every other contact write. It answers the contact (201) and tells `contacts` and `lists`.
- The list is read and changed on the list routes: `GET /lists/{id}`, add, rename a row, tick, untick and remove a row. Rows say `doneOn` once ticked, so a gift given shows the day.
- Whoever may see the contact reads the list (below). The holder asks the same `visible` as the contact itself, so a mark of `isParentsOnly` or `contacts.all` kept to parents hides it at once, and lifting either shows it again. To a reader it is hidden from, the read and every write answer 404.
- Only parents change it (`WhoAdds` parents): a kid, the bare wall and a read or write token who may read it are refused every write.
- Every write to it is told to the parents alone; the module never reads a rule, so it does not know who else may see.
- It is never in `GET /lists`, a list tile or its picker, Today, who-sees or Talk.
- Removing a contact removes its list and rows, in the same transaction (`kit.ListsKit.RemoveTx`, the one place a list is deleted), and the record says "Removed <name> with its gift ideas".

## Routes

- `GET /contacts`: the contacts the reader may see, soonest next date first.
- `GET /contacts/{id}`: one contact, 404 when the reader may not see it.
- `POST /contacts`, `PATCH /contacts/{id}`, `PUT /contacts/{id}/dates` (the whole list in one save) and `DELETE /contacts/{id}`: a parent only. Each tells `contacts`, `calendar` and `today`, and records a line by name (Added, Changed or Renamed, Saved dates, Removed).
- `PATCH /contacts/{id}` keeps what it is not sent; each optional field has a clear flag (`clearWho`, `clearGroup`, `clearRelatedTo`, `clearAsTheir`, `clearLikes`, `clearAllergies`, `clearEveryWeeks`), and an empty string clears too. `everyWeeks` and `clearEveryWeeks` are for a parent signed in as a person only (403 for a service token). A field and its clear flag together answer 422. `relatedTo` of someone not active in the household answers 422.
- `PUT /contacts/{id}/details`: a parent signed in as a person only (a service token of any scope gets 403). The whole part in one save; an empty field clears it and an empty body clears them all. Tells `contacts`.
- `POST /contacts/{id}/touches` (`{kind, day?}`, day today when left out) and `DELETE /contacts/{id}/touches/{touchId}`: a parent signed in as a person only (403 for a service token). Each answers the contact with its `touch` part and tells `contacts`. A touch that is not this contact's is 404.

## Coming to a project

A parent adds a contact to a project as a guest (`docs/projects.md`, "Guests"). `GET /contacts/{id}`, and the answers of the one-contact writes, carry `projects`: `[{projectId, name, day?, isOver, page}]`, the projects the contact is coming to that the reader may see, those still going first, then by day. It is left out when there are none, and never on the list. People never reads Projects' tables: it asks `home.GuestSeer.ComingTo`, and answers Projects' `home.ContactSeer.SeenContacts` with only a name, through `visible`. Removing a contact takes it off every project and tells `projects` too.

## The next date

Each contact carries `next`: its soonest date from today on, counted with the server's clock in the household's zone. Today counts (`daysAway` 0). A February 29 date falls on February 28 in other years. `years` (the age or the anniversary) is sent only when the year is known.

## Who sees

A parent sees every contact. A kid, the bare wall and a read token see the contacts not marked `isParentsOnly`, and only while the thing `contacts.all` is open to them (it starts open; a parent may keep it to the parents in Admin). A contact they may not see is not in the list, answers 404 by id, and none of its dates reach the calendar or Today. The stored flag is the one truth: there is no thing per contact. The one function that reads what a reader may see is `visible` in `internal/contacts`.

## On the calendar and Today

The dates are offered as the calendar kind `special_date`, whole day, titled by the server ("Rose's birthday", "Rose's anniversary", "Rose: Name day"), with the same reader rule. Today shows them. Each carries the contact's page, `/people/<id>`, as `page`: the platform keeps it when the reader may open the person page, and leaves the date without a page otherwise.
