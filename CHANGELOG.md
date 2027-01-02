# Changelog

## [0.25.0](https://github.com/coltoneshaw/homedashboard/compare/v0.24.0...v0.25.0) (2027-01-02)


### Features

* a Helm chart for the Kubernetes install ([#1755](https://github.com/coltoneshaw/homedashboard/issues/1755)) ([b634081](https://github.com/coltoneshaw/homedashboard/commit/b6340816975aacf5ee4d47e8b3afb977abc4f8e4))
* a token for Home Assistant alone (server) ([#1749](https://github.com/coltoneshaw/homedashboard/issues/1749)) ([2ffd478](https://github.com/coltoneshaw/homedashboard/commit/2ffd4788569a606c814937defa4bdf35f3696eba))
* homedashboard seal check proves a restore opens with the saved key ([#1752](https://github.com/coltoneshaw/homedashboard/issues/1752)) ([1aaefff](https://github.com/coltoneshaw/homedashboard/commit/1aaefffce27a2168b1f0a44acd9897bd28bd214a))
* nightly backups and a proven restore for Compose and Kubernetes ([#1753](https://github.com/coltoneshaw/homedashboard/issues/1753)) ([a4f230a](https://github.com/coltoneshaw/homedashboard/commit/a4f230aef5ecf1fa84f79fa2a834bea4c03b111e))
* switches and sensors on House (screen) ([#1750](https://github.com/coltoneshaw/homedashboard/issues/1750)) ([0e5397f](https://github.com/coltoneshaw/homedashboard/commit/0e5397fdbf06d420d61fcfe49f8e7fe54e4e30a5))
* switches and sensors on House (server) ([#1744](https://github.com/coltoneshaw/homedashboard/issues/1744)) ([0408193](https://github.com/coltoneshaw/homedashboard/commit/04081930ccf57c3d10af80bb4db61a06247d53d5))
* the Home Assistant link's messages as types ([#1748](https://github.com/coltoneshaw/homedashboard/issues/1748)) ([16a82da](https://github.com/coltoneshaw/homedashboard/commit/16a82da56a886f52228f8d1895d95bed8d26ac3e))
* the Home Assistant link's status for Admin (server) ([#1756](https://github.com/coltoneshaw/homedashboard/issues/1756)) ([0555cd0](https://github.com/coltoneshaw/homedashboard/commit/0555cd0a3223492a6d39045bcbbca093d89caaed))


### Fixes

* clearing a switch's PIN takes the PIN every time ([#1746](https://github.com/coltoneshaw/homedashboard/issues/1746)) ([09107c2](https://github.com/coltoneshaw/homedashboard/commit/09107c23e7a252545b65c930aaa61beeaba9edef))
* read a large or odd Home Assistant house, keep unreachable things ([#1737](https://github.com/coltoneshaw/homedashboard/issues/1737)) ([b4a526a](https://github.com/coltoneshaw/homedashboard/commit/b4a526aaf60fe3e91f7f57a228a1d2041dc70041))
* revoking a token closes its open event stream ([#1740](https://github.com/coltoneshaw/homedashboard/issues/1740)) ([7ac8e1b](https://github.com/coltoneshaw/homedashboard/commit/7ac8e1b12d7658f4246b070895b2ca7b35ec8d8c))
* the chart's nightly dump keeps the password out of arguments and reads the dump back ([#1762](https://github.com/coltoneshaw/homedashboard/issues/1762)) ([6fbb24c](https://github.com/coltoneshaw/homedashboard/commit/6fbb24c24f80e883880bb1ca6097a102972c9a9a))
* the Kubernetes Postgres image exists and is pinned ([#1743](https://github.com/coltoneshaw/homedashboard/issues/1743)) ([bdd3e3f](https://github.com/coltoneshaw/homedashboard/commit/bdd3e3fca369c88abccd7b4bed3aa9fe9d087aff))
* the setup code says when it ends without a zone ([#1742](https://github.com/coltoneshaw/homedashboard/issues/1742)) ([2f50976](https://github.com/coltoneshaw/homedashboard/commit/2f509764a8d059681af780acc5110ec6e7a59bc4))


### Docs

* docs/api.md section 3 and docs/house-link.md (what is built). ([2ffd478](https://github.com/coltoneshaw/homedashboard/commit/2ffd4788569a606c814937defa4bdf35f3696eba))
* one install page from start to finish, the Compose half ([#1757](https://github.com/coltoneshaw/homedashboard/issues/1757)) ([fd45d3d](https://github.com/coltoneshaw/homedashboard/commit/fd45d3dce352d3e736f48e41ea4222defe3ce343))
* plain http lines, APP_PORT and the seal check release in the install page ([#1760](https://github.com/coltoneshaw/homedashboard/issues/1760)) ([16384e2](https://github.com/coltoneshaw/homedashboard/commit/16384e25d718a7fa197adb3b41c62cdf606acea9))
* the Home Assistant link, written down before it is built ([#1738](https://github.com/coltoneshaw/homedashboard/issues/1738)) ([9f3e189](https://github.com/coltoneshaw/homedashboard/commit/9f3e18969f824d6ada5c5b70602b1882a2483aa4))

## [0.24.0](https://github.com/coltoneshaw/homedashboard/compare/v0.23.1...v0.24.0) (2027-01-02)


### Features

* a contact's dates open the person page ([#1730](https://github.com/coltoneshaw/homedashboard/issues/1730)) ([0a07d1c](https://github.com/coltoneshaw/homedashboard/commit/0a07d1c2dc34a2efd90022c00660131793c66232))
* a contact's relation, likes and a private part for parents ([#1721](https://github.com/coltoneshaw/homedashboard/issues/1721)) ([12f4388](https://github.com/coltoneshaw/homedashboard/commit/12f4388b3797053b0141963acc504e50a65eaab1))
* a robot vacuum on the House page, server side ([#1712](https://github.com/coltoneshaw/homedashboard/issues/1712)) ([217e9db](https://github.com/coltoneshaw/homedashboard/commit/217e9dbbaff057d1ea1ccfaca3f954d23c7c3470))
* a vacuum cleans the rooms a parent ticks ([#1716](https://github.com/coltoneshaw/homedashboard/issues/1716)) ([c871bbe](https://github.com/coltoneshaw/homedashboard/commit/c871bbe02f518601b09f94b8bea6a73ac7a99848))
* a vacuum's map is a camera a parent picks ([#1719](https://github.com/coltoneshaw/homedashboard/issues/1719)) ([594d3c6](https://github.com/coltoneshaw/homedashboard/commit/594d3c66909f9396f6f8fc206fa8591b540dd1e9))
* gift ideas for a contact, a list held under it ([#1727](https://github.com/coltoneshaw/homedashboard/issues/1727)) ([8940c46](https://github.com/coltoneshaw/homedashboard/commit/8940c46642333c42ce3167d150b9c7fe74b63e53))
* gift ideas on the person page ([#1728](https://github.com/coltoneshaw/homedashboard/issues/1728)) ([92a3147](https://github.com/coltoneshaw/homedashboard/commit/92a314777e82a6430b0600994f1cb4afc94afbb3))
* guests on a project, and the projects a contact is coming to ([#1729](https://github.com/coltoneshaw/homedashboard/issues/1729)) ([1785524](https://github.com/coltoneshaw/homedashboard/commit/17855246d5a425706d53b86875b9c8461b27e77d))
* keep in touch with a contact, server side ([#1724](https://github.com/coltoneshaw/homedashboard/issues/1724)) ([cfb277d](https://github.com/coltoneshaw/homedashboard/commit/cfb277dcfe3ab9c180245d3720626872ed9c93ac))
* lists held under a module's thing ask their holder, and rows say doneOn ([#1726](https://github.com/coltoneshaw/homedashboard/issues/1726)) ([8af9804](https://github.com/coltoneshaw/homedashboard/commit/8af980463fbf6844c7b5b7873894e1a13f7533a2))
* people outside the house and their dates, server side ([#1718](https://github.com/coltoneshaw/homedashboard/issues/1718)) ([421d8d1](https://github.com/coltoneshaw/homedashboard/commit/421d8d139800dd7f4ec5c20479d07f13a86a46c7))
* projects a contact is coming to on the person page ([#1735](https://github.com/coltoneshaw/homedashboard/issues/1735)) ([fc4672d](https://github.com/coltoneshaw/homedashboard/commit/fc4672d84c2f304e4e889b2c9f273918d8c6e114))
* robot vacuum card on the House page ([#1715](https://github.com/coltoneshaw/homedashboard/issues/1715)) ([195653f](https://github.com/coltoneshaw/homedashboard/commit/195653f5def23dc59fb0080ea9457257eb90a4c6))
* the People page, add and edit a person ([#1722](https://github.com/coltoneshaw/homedashboard/issues/1722)) ([530c143](https://github.com/coltoneshaw/homedashboard/commit/530c143851300db64f160e9d085943de03346ee3))
* the person page ([#1725](https://github.com/coltoneshaw/homedashboard/issues/1725)) ([ef94515](https://github.com/coltoneshaw/homedashboard/commit/ef94515e41faf7fea78d5e94b39e3cdfbe966e10))
* vacuum map in the Rooms pop-out, and Admin rows like Needs a PIN ([#1723](https://github.com/coltoneshaw/homedashboard/issues/1723)) ([6bdb3d8](https://github.com/coltoneshaw/homedashboard/commit/6bdb3d8782b2793e40c77912d8d5d61a5eef544a))
* vacuum rooms on the House card ([#1720](https://github.com/coltoneshaw/homedashboard/issues/1720)) ([f34a007](https://github.com/coltoneshaw/homedashboard/commit/f34a00761257cd241e6acd8f3fbc0f8cbe0c8e4d))
* who is coming to a project (People step 5, project side) ([#1732](https://github.com/coltoneshaw/homedashboard/issues/1732)) ([445b105](https://github.com/coltoneshaw/homedashboard/commit/445b1054a91e452a7e529a670e363d1b8d485788))


### Docs

* goals design doc matches the glance tile and the one-screen form ([#1733](https://github.com/coltoneshaw/homedashboard/issues/1733)) ([b7ca191](https://github.com/coltoneshaw/homedashboard/commit/b7ca19108feae21959491713176dc4eb61aa8ce8))

## [0.23.1](https://github.com/coltoneshaw/homedashboard/compare/v0.23.0...v0.23.1) (2027-01-01)


### Fixes

* the week tile's settings keep every key ([#1706](https://github.com/coltoneshaw/homedashboard/issues/1706)) ([c733540](https://github.com/coltoneshaw/homedashboard/commit/c73354011f4fdb9101d329e9b3e0f6902655752c))

## [0.23.0](https://github.com/coltoneshaw/homedashboard/compare/v0.22.0...v0.23.0) (2027-01-01)


### Features

* a board from a saved template starts with the template's tiles ([#1698](https://github.com/coltoneshaw/homedashboard/issues/1698)) ([d9e89f6](https://github.com/coltoneshaw/homedashboard/commit/d9e89f6a431be78184210851247de4bb6d254221))
* a goal's own button words, and one tap under the dock's + ([#1691](https://github.com/coltoneshaw/homedashboard/issues/1691)) ([0dcfeca](https://github.com/coltoneshaw/homedashboard/commit/0dcfeca916bd382e150ff563dd080a944ec7255f))
* a price on a list row and a list's totals ([#1692](https://github.com/coltoneshaw/homedashboard/issues/1692)) ([144c641](https://github.com/coltoneshaw/homedashboard/commit/144c6416fb29b831f74f1c8bc73dd07f65841474))
* a project has more than one list ([#1690](https://github.com/coltoneshaw/homedashboard/issues/1690)) ([26b4a93](https://github.com/coltoneshaw/homedashboard/commit/26b4a9345b9c446757614198237504eed4529de4))
* a project links to a budget category ([#1700](https://github.com/coltoneshaw/homedashboard/issues/1700)) ([3a2eac8](https://github.com/coltoneshaw/homedashboard/commit/3a2eac8f6b6fa1ccd631e02006ba247ba282150c))
* a project links to goals ([#1697](https://github.com/coltoneshaw/homedashboard/issues/1697)) ([f1b9840](https://github.com/coltoneshaw/homedashboard/commit/f1b9840e1cba34ff33fe0a19618cd1b1198a7ee6))
* a project may have no day, and a parent changes its day from the Board menu ([#1689](https://github.com/coltoneshaw/homedashboard/issues/1689)) ([fa2a0b3](https://github.com/coltoneshaw/homedashboard/commit/fa2a0b3644f9f3c116112015d5b1a282043d420c))
* a project's Board menu adds, renames, puts away and reopens its lists ([#1693](https://github.com/coltoneshaw/homedashboard/issues/1693)) ([eac3fe0](https://github.com/coltoneshaw/homedashboard/commit/eac3fe03fb95a460e3ffbbc8f246a39040d757f3))
* a project's Board menu links a budget and places its tile ([#1703](https://github.com/coltoneshaw/homedashboard/issues/1703)) ([d820af7](https://github.com/coltoneshaw/homedashboard/commit/d820af77a8772a09a762e796632a5ad5a0fec795))
* a project's Board menu links a goal and places its tile ([#1699](https://github.com/coltoneshaw/homedashboard/issues/1699)) ([c3bd5c0](https://github.com/coltoneshaw/homedashboard/commit/c3bd5c01a95409561c829769881c9fa626b3ce76))
* a project's list can take prices, with a Total under its rows ([#1695](https://github.com/coltoneshaw/homedashboard/issues/1695)) ([7b74dba](https://github.com/coltoneshaw/homedashboard/commit/7b74dbab2db51868b6e2e1557d590f6ced656be5))
* goal Log button words and the + list ([#1687](https://github.com/coltoneshaw/homedashboard/issues/1687)) ([a058f52](https://github.com/coltoneshaw/homedashboard/commit/a058f5222077de847ab96f6f5866716fba2e87db))
* goal tiles at a glance ([#1701](https://github.com/coltoneshaw/homedashboard/issues/1701)) ([6a7805f](https://github.com/coltoneshaw/homedashboard/commit/6a7805f37dbea45f3d61e89f2a6d52aa099691d5))
* own project templates, step 1 (save, put away, reopen, Yours) ([#1679](https://github.com/coltoneshaw/homedashboard/issues/1679)) ([787bebe](https://github.com/coltoneshaw/homedashboard/commit/787bebed2cd32ca43d711d1c79e0343fe9bf0752))
* projects may have no day, and a parent changes a project's name, day and hours ([#1686](https://github.com/coltoneshaw/homedashboard/issues/1686)) ([20c403c](https://github.com/coltoneshaw/homedashboard/commit/20c403c3dda7ae29777fa8f591f56adaa0719db4))
* templates carry a project's lists ([#1694](https://github.com/coltoneshaw/homedashboard/issues/1694)) ([45dc58e](https://github.com/coltoneshaw/homedashboard/commit/45dc58ef1891a611c356b94c3be5bc1ce5d590b2))


### Fixes

* a board leaves out a tile naming a thing the reader may not see ([#1704](https://github.com/coltoneshaw/homedashboard/issues/1704)) ([ee0e73a](https://github.com/coltoneshaw/homedashboard/commit/ee0e73ac4a21551b8c2d084605bc592707ca9e3b))
* a project's board that does not save after a list changes says so ([#1696](https://github.com/coltoneshaw/homedashboard/issues/1696)) ([649d4ed](https://github.com/coltoneshaw/homedashboard/commit/649d4edcd3a5fb31f0f600f4b1e52f58f32d4c25))
* a tile seer is asked for its own tiles, and a parse-only setting is held ([#1705](https://github.com/coltoneshaw/homedashboard/issues/1705)) ([b2861d0](https://github.com/coltoneshaw/homedashboard/commit/b2861d02fb99635e38123fb045471c7be7ca51b2))
* controls in a zoomed tile keep touch size ([#1684](https://github.com/coltoneshaw/homedashboard/issues/1684)) ([9559dd4](https://github.com/coltoneshaw/homedashboard/commit/9559dd472dd8771441f7f387e7f5d6072d8d8b5e))
* dialog heads and list card rows keep their size ([#1682](https://github.com/coltoneshaw/homedashboard/issues/1682)) ([92e9e81](https://github.com/coltoneshaw/homedashboard/commit/92e9e81a16d1993701c57adc5cc491d6840ad8c0))
* menu items are touch size on the wall and phone ([#1683](https://github.com/coltoneshaw/homedashboard/issues/1683)) ([8ff70e8](https://github.com/coltoneshaw/homedashboard/commit/8ff70e880bbf6be35ad87938ccc2fed08a0a1e01))


### Docs

* a module references another's row only from its own link table ([#1702](https://github.com/coltoneshaw/homedashboard/issues/1702)) ([de648ab](https://github.com/coltoneshaw/homedashboard/commit/de648ab9edfc4636bc3fec831065dce4224ac5e9))
* lists.md, api.md, projects.md, visibility.md. ([144c641](https://github.com/coltoneshaw/homedashboard/commit/144c6416fb29b831f74f1c8bc73dd07f65841474))

## [0.22.0](https://github.com/coltoneshaw/homedashboard/compare/v0.21.0...v0.22.0) (2026-12-30)


### Features

* a calendar date opens its page, for a reader who may open it ([#1673](https://github.com/coltoneshaw/homedashboard/issues/1673)) ([1871b92](https://github.com/coltoneshaw/homedashboard/commit/1871b92a125291a9be0b3357d18859c1a3b879ed))
* a list row given to someone is on their Today ([#1660](https://github.com/coltoneshaw/homedashboard/issues/1660)) ([0b288c1](https://github.com/coltoneshaw/homedashboard/commit/0b288c13a7bf44ce992e430508cac25d2ae17dc7))
* a parent saves a project as a template of their own ([#1675](https://github.com/coltoneshaw/homedashboard/issues/1675)) ([f5e9b84](https://github.com/coltoneshaw/homedashboard/commit/f5e9b84813f271b83afa4e8fa7ddbd8a0fab66ce))
* a project from a template takes optional start and end hours ([#1676](https://github.com/coltoneshaw/homedashboard/issues/1676)) ([97193f5](https://github.com/coltoneshaw/homedashboard/commit/97193f51f8151c62050c9c5b92ceaa020bda66a7))
* a project's rows are handed out and its template has note lines ([#1672](https://github.com/coltoneshaw/homedashboard/issues/1672)) ([761e743](https://github.com/coltoneshaw/homedashboard/commit/761e743c99eb29a05abb488b6c96f90096311711))
* contributed dates on Everyone's day and the plan ([#1674](https://github.com/coltoneshaw/homedashboard/issues/1674)) ([9ab335f](https://github.com/coltoneshaw/homedashboard/commit/9ab335fac1f1a1cacc733aac56372de7982f1cad))
* Dinner and Everyone's day can show a set day ([#1669](https://github.com/coltoneshaw/homedashboard/issues/1669)) ([346ea95](https://github.com/coltoneshaw/homedashboard/commit/346ea953ca0409f839431ab6b00ae43c8087a550))
* lists screens on the platform's list routes ([#1661](https://github.com/coltoneshaw/homedashboard/issues/1661)) ([a180bcf](https://github.com/coltoneshaw/homedashboard/commit/a180bcfe2710526af303d4e55f9a4d57040a17c2))
* make, change and put away a list ([#1658](https://github.com/coltoneshaw/homedashboard/issues/1658)) ([4dcc404](https://github.com/coltoneshaw/homedashboard/commit/4dcc4044577e15e45af78a12c4bb14acb1b69ee7))
* Meals reads and writes the grocery list through the platform lists ([#1656](https://github.com/coltoneshaw/homedashboard/issues/1656)) ([1992cdc](https://github.com/coltoneshaw/homedashboard/commit/1992cdceea973afda6ceae011a6cb5d75dcb0f2d))
* New board starts from a template and places its starting tiles ([#1666](https://github.com/coltoneshaw/homedashboard/issues/1666)) ([cd8910f](https://github.com/coltoneshaw/homedashboard/commit/cd8910f2b5d0f58dc7f6e5c9e232f2b33f76c7e5))
* on a phone two paired times sit side by side ([#1677](https://github.com/coltoneshaw/homedashboard/issues/1677)) ([5136759](https://github.com/coltoneshaw/homedashboard/commit/5136759142a1e31acaa1dc6af5602ceed62d9f58))
* platform list routes ([#1652](https://github.com/coltoneshaw/homedashboard/issues/1652)) ([830a357](https://github.com/coltoneshaw/homedashboard/commit/830a357ef3b8af4bb2a692ef2b03edbbfed3d855))
* platform lists, tables, kinds and kit ([#1651](https://github.com/coltoneshaw/homedashboard/issues/1651)) ([0a825de](https://github.com/coltoneshaw/homedashboard/commit/0a825de79e737135e4ffc4ca86b6d913a190f42a))
* projects module, slice 1 (templates, a project's board and list) ([#1657](https://github.com/coltoneshaw/homedashboard/issues/1657)) ([c8b1330](https://github.com/coltoneshaw/homedashboard/commit/c8b133098f9fbf797f7b2d1e4cad5be75807f3da))
* projects slice 2 (a project's day on the calendar and its dinner) ([#1662](https://github.com/coltoneshaw/homedashboard/issues/1662)) ([6897007](https://github.com/coltoneshaw/homedashboard/commit/68970077eb5129eb56543ae1e4b3011137479d62))
* the grocery list moves onto the platform list ([#1654](https://github.com/coltoneshaw/homedashboard/issues/1654)) ([c51e9dd](https://github.com/coltoneshaw/homedashboard/commit/c51e9ddca89d35802fbef866add3db1dacc29b78))
* Today shows a project's day, a trip and a goal's night as the calendar does ([#1668](https://github.com/coltoneshaw/homedashboard/issues/1668)) ([2049886](https://github.com/coltoneshaw/homedashboard/commit/20498869d13e7ec259bf7900760a73a33f7ba334))


### Fixes

* a board read that ran out of time is slow, not failed ([#1664](https://github.com/coltoneshaw/homedashboard/issues/1664)) ([c88384a](https://github.com/coltoneshaw/homedashboard/commit/c88384ad1e1931d699936fa905e20dc6db7396e9))
* a Meals write that changes the grocery list tells lists ([#1659](https://github.com/coltoneshaw/homedashboard/issues/1659)) ([bc7e94e](https://github.com/coltoneshaw/homedashboard/commit/bc7e94e6d0abc7fc88f66872cf8034b5f1150cad))
* on a phone a menu button keeps More controls open ([#1678](https://github.com/coltoneshaw/homedashboard/issues/1678)) ([d67a210](https://github.com/coltoneshaw/homedashboard/commit/d67a2107f5a2a567fb4c1f240753d86e669fa7b3))
* tests send on their server's own transport, not the default one ([#1671](https://github.com/coltoneshaw/homedashboard/issues/1671)) ([58fba11](https://github.com/coltoneshaw/homedashboard/commit/58fba11b51ebb9fb80519bd6dc5acce2c2b633b1))
* the grocery row's trash is quiet and smaller ([#1647](https://github.com/coltoneshaw/homedashboard/issues/1647)) ([13f6b02](https://github.com/coltoneshaw/homedashboard/commit/13f6b0204f83fffc7c9bf9f71bf6f4577b8bb74f))


### Docs

* `docs/projects.md`, plus section 17 of `docs/api.md`. ([c8b1330](https://github.com/coltoneshaw/homedashboard/commit/c8b133098f9fbf797f7b2d1e4cad5be75807f3da))

## [0.21.0](https://github.com/coltoneshaw/homedashboard/compare/v0.20.0...v0.21.0) (2026-12-29)


### Features

* a calendar event's repeat can be cleared by name ([#1636](https://github.com/coltoneshaw/homedashboard/issues/1636)) ([67cea26](https://github.com/coltoneshaw/homedashboard/commit/67cea26b115358b57ea5fd8abeeece899df63c2c))
* a day of the month opens in a pop-out, and the month tile adds from its head ([#1598](https://github.com/coltoneshaw/homedashboard/issues/1598)) ([8ec9984](https://github.com/coltoneshaw/homedashboard/commit/8ec9984b75f7c6f3666a8f587050310054c9e5a7))
* a day of the month opens in the shared PopOut ([#1610](https://github.com/coltoneshaw/homedashboard/issues/1610)) ([4781052](https://github.com/coltoneshaw/homedashboard/commit/47810526ec68d7b28e562a58afc9620213916daf))
* a day's chore says the stretch it is due in ([#1629](https://github.com/coltoneshaw/homedashboard/issues/1629)) ([fb686f1](https://github.com/coltoneshaw/homedashboard/commit/fb686f17ae6d05dfdf7088753c3310cb92d3812d))
* a money account carries a lasting id ([#1599](https://github.com/coltoneshaw/homedashboard/issues/1599)) ([23fa684](https://github.com/coltoneshaw/homedashboard/commit/23fa6845284ded70786d4b22e7aaceadc670bcf6))
* a shared Repeats field like a calendar's ([#1600](https://github.com/coltoneshaw/homedashboard/issues/1600)) ([98ce8df](https://github.com/coltoneshaw/homedashboard/commit/98ce8df02c9ac9f17ac52a72e2756db0885cacd5))
* a tile can begin a new row ([#1639](https://github.com/coltoneshaw/homedashboard/issues/1639)) ([cdbdb09](https://github.com/coltoneshaw/homedashboard/commit/cdbdb09aeb9bdf5535bb2ff33d35792e631d1e36))
* a tile can start a new row ([#1602](https://github.com/coltoneshaw/homedashboard/issues/1602)) ([3cd61b6](https://github.com/coltoneshaw/homedashboard/commit/3cd61b66d1b6a7c71cf13b2179a3e146cc88fb7a))
* Add a tile opens at once, with search and folded groups ([#1611](https://github.com/coltoneshaw/homedashboard/issues/1611)) ([215eb31](https://github.com/coltoneshaw/homedashboard/commit/215eb31506cc9e24f36fe78bd7827d535bec1307))
* Admin Money is two lists, Spending and Pots, with a move button on each row ([#1606](https://github.com/coltoneshaw/homedashboard/issues/1606)) ([dae5a91](https://github.com/coltoneshaw/homedashboard/commit/dae5a91ed47fdeb02f64f3e62f66bf9119c06d0d))
* Admin opens on what needs a parent and the house's health ([#1595](https://github.com/coltoneshaw/homedashboard/issues/1595)) ([36f5dc3](https://github.com/coltoneshaw/homedashboard/commit/36f5dc386e003149a8f8666c3a93d5fc5a718a3e))
* Admin Our year lists the parts as one tree beside the year's words ([#1603](https://github.com/coltoneshaw/homedashboard/issues/1603)) ([35669d7](https://github.com/coltoneshaw/homedashboard/commit/35669d735c735c6fa3882bf139f353e9100f24e7))
* Admin sections put lists wide and settings in a narrow column ([#1597](https://github.com/coltoneshaw/homedashboard/issues/1597)) ([1dda40e](https://github.com/coltoneshaw/homedashboard/commit/1dda40e8052f3a95f81d70857f127dfce29e7c0f))
* Admin shows a new version as a banner across the top ([#1577](https://github.com/coltoneshaw/homedashboard/issues/1577)) ([33e4737](https://github.com/coltoneshaw/homedashboard/commit/33e4737b2bbea9676fb9488326c71f90329cf3e7))
* arranging shows a bar in the dock's place with the picked tile's controls ([#1605](https://github.com/coltoneshaw/homedashboard/issues/1605)) ([c143f1b](https://github.com/coltoneshaw/homedashboard/commit/c143f1bf7768517ab21923bdbe25b34e3b3745d8))
* chores and to-dos say how often only by the rule ([#1634](https://github.com/coltoneshaw/homedashboard/issues/1634)) ([96a56c2](https://github.com/coltoneshaw/homedashboard/commit/96a56c28c717e9f7157ce3e67bcca53d14dd6207))
* Chores page from the designer's look ([#1612](https://github.com/coltoneshaw/homedashboard/issues/1612)) ([6b5c300](https://github.com/coltoneshaw/homedashboard/commit/6b5c3007111072b900fce63c4a047753c3ac4674))
* chores repeat by the shared rule ([#1609](https://github.com/coltoneshaw/homedashboard/issues/1609)) ([5687226](https://github.com/coltoneshaw/homedashboard/commit/5687226c6077f600e3037f659bba61f9b0377fa4))
* Dinners shows the next seven dinners from tonight ([#1582](https://github.com/coltoneshaw/homedashboard/issues/1582)) ([024549e](https://github.com/coltoneshaw/homedashboard/commit/024549ec40c83b26e56f5e70a53f29875ab0f5aa))
* My jobs shows the server's stretch words ([#1633](https://github.com/coltoneshaw/homedashboard/issues/1633)) ([cbe58d1](https://github.com/coltoneshaw/homedashboard/commit/cbe58d1f91711977654a1de42a7f688194505c2f))
* one pop-out frame for a person's day, their jobs, Up for grabs and the log ([#1607](https://github.com/coltoneshaw/homedashboard/issues/1607)) ([8495e01](https://github.com/coltoneshaw/homedashboard/commit/8495e019db380d8a48a85155dcf90a0295bed238))
* one repeat rule (library and wire type), nothing reads it yet ([#1594](https://github.com/coltoneshaw/homedashboard/issues/1594)) ([bec4e18](https://github.com/coltoneshaw/homedashboard/commit/bec4e18fc3e470fc0ac594c9281ad1831f1abc7f))
* the Accounts card puts the net on top and shows the accounts a parent picks ([#1608](https://github.com/coltoneshaw/homedashboard/issues/1608)) ([a552912](https://github.com/coltoneshaw/homedashboard/commit/a55291229c1593996107fe906d27d32ed98210df))
* the Admin menu folds into five groups under Admin home ([#1604](https://github.com/coltoneshaw/homedashboard/issues/1604)) ([dabd49d](https://github.com/coltoneshaw/homedashboard/commit/dabd49df20b155c401503c3fb550d9e036938a74))
* the calendar event form repeats with the shared Repeat field ([#1630](https://github.com/coltoneshaw/homedashboard/issues/1630)) ([da1f51e](https://github.com/coltoneshaw/homedashboard/commit/da1f51ef3f5f37af35853101224e8e72ccda70ea))
* the calendar says how often only by the rule ([#1640](https://github.com/coltoneshaw/homedashboard/issues/1640)) ([9796f6b](https://github.com/coltoneshaw/homedashboard/commit/9796f6bd85f78abbb35ef147845af240fd1dbc72))
* the calendar writes and reads a full repeat rule ([#1620](https://github.com/coltoneshaw/homedashboard/issues/1620)) ([81a032a](https://github.com/coltoneshaw/homedashboard/commit/81a032ab71f7c16e8067720887fd2de07d8912af))
* the chore job form says Starts and How often with the shared Repeats field ([#1621](https://github.com/coltoneshaw/homedashboard/issues/1621)) ([78dd74a](https://github.com/coltoneshaw/homedashboard/commit/78dd74af490445b5c20331ecd289d85b4c692600))
* the Meals page shows the week in one row and groceries two rows tall ([#1592](https://github.com/coltoneshaw/homedashboard/issues/1592)) ([265dfe1](https://github.com/coltoneshaw/homedashboard/commit/265dfe16e0d0b7fe548295b53208355aeea10a3a))
* the Movies board leads with New releases across the top ([#1585](https://github.com/coltoneshaw/homedashboard/issues/1585)) ([1f8a37a](https://github.com/coltoneshaw/homedashboard/commit/1f8a37a827a0fb2121e94ed61733b84c1811a498))
* the seeded Kitchen board is laid out as approved ([#1573](https://github.com/coltoneshaw/homedashboard/issues/1573)) ([9734450](https://github.com/coltoneshaw/homedashboard/commit/97344508b5a5429ce2be1371107b885bd17c16d7))
* to-dos repeat by the shared rule ([#1625](https://github.com/coltoneshaw/homedashboard/issues/1625)) ([98dc49a](https://github.com/coltoneshaw/homedashboard/commit/98dc49a97f438d15d6feec595479861495f6a5cb))
* to-dos repeat with How often on the shared Repeat field ([#1632](https://github.com/coltoneshaw/homedashboard/issues/1632)) ([21ae96c](https://github.com/coltoneshaw/homedashboard/commit/21ae96ccad86acd24b51014a719ab385921ffa99))
* who is it shows each person as a card in their color ([#1590](https://github.com/coltoneshaw/homedashboard/issues/1590)) ([cb3498d](https://github.com/coltoneshaw/homedashboard/commit/cb3498d150a584314b54f28b829bc13e7f4a4717))


### Fixes

* a board's grid of squares reaches the header's edges ([#1579](https://github.com/coltoneshaw/homedashboard/issues/1579)) ([ce78c2d](https://github.com/coltoneshaw/homedashboard/commit/ce78c2dd6a98a7b859d37c8ea7364fccdb434e58))
* a goal tile that opens the goal marks its clamped title whole on tap ([#1616](https://github.com/coltoneshaw/homedashboard/issues/1616)) ([876e55c](https://github.com/coltoneshaw/homedashboard/commit/876e55c4428007c3be8ca2b183f555bec8720b49))
* a page that cannot reach the server says so instead of staying blank ([#1580](https://github.com/coltoneshaw/homedashboard/issues/1580)) ([aeadf34](https://github.com/coltoneshaw/homedashboard/commit/aeadf34e533717acb495beeba7663a3fc849d8bd))
* a person's log shows each day once ([#1586](https://github.com/coltoneshaw/homedashboard/issues/1586)) ([6955e50](https://github.com/coltoneshaw/homedashboard/commit/6955e50066c4f83584284719362666cfdef20a77))
* a tile drops its fade when a late picture or font makes it fit ([#1637](https://github.com/coltoneshaw/homedashboard/issues/1637)) ([bb0e5c0](https://github.com/coltoneshaw/homedashboard/commit/bb0e5c0da6a73d1079f271cc6a6e35e64342e9aa))
* a tile that would cross a page edge starts the next page ([#1635](https://github.com/coltoneshaw/homedashboard/issues/1635)) ([42c9a7f](https://github.com/coltoneshaw/homedashboard/commit/42c9a7f23314b302638fd89652434944e6840253))
* Admin Fitness says Barbell weight with the number and a way back ([#1593](https://github.com/coltoneshaw/homedashboard/issues/1593)) ([f275b6c](https://github.com/coltoneshaw/homedashboard/commit/f275b6c5a15d972202345929d4f95760dfba998d))
* an event set to happen once sends clearRepeat ([#1638](https://github.com/coltoneshaw/homedashboard/issues/1638)) ([dc27480](https://github.com/coltoneshaw/homedashboard/commit/dc27480988a1a8f725424c87beddf6f63439da86))
* Dinner tonight gives up its buy mark last when its tile is short ([#1618](https://github.com/coltoneshaw/homedashboard/issues/1618)) ([416592b](https://github.com/coltoneshaw/homedashboard/commit/416592bb6b7a1de361da5c51ff61cf35ae7766fc))
* gallery counts read as descriptions and one observer per card ([#1615](https://github.com/coltoneshaw/homedashboard/issues/1615)) ([cf2cf49](https://github.com/coltoneshaw/homedashboard/commit/cf2cf496fa7b44f3badad0030ab9fd5d4191c67f))
* Leave times shows the whole rows its tile holds and counts the rest ([#1613](https://github.com/coltoneshaw/homedashboard/issues/1613)) ([dbe6378](https://github.com/coltoneshaw/homedashboard/commit/dbe6378d78d6fdc82ddf5886aa7d25294e17fb6b))
* only the health read keeps a refusal's body ([#1601](https://github.com/coltoneshaw/homedashboard/issues/1601)) ([c42c2b8](https://github.com/coltoneshaw/homedashboard/commit/c42c2b84268593b86ce80d54c881024051a11d6a))
* the page update survives a slow link and says why it failed ([#1574](https://github.com/coltoneshaw/homedashboard/issues/1574)) ([4de6334](https://github.com/coltoneshaw/homedashboard/commit/4de633424951a109a6fa518af723e4175b0ae497))
* the server sends the web app's text files compressed (br, gzip) ([#1575](https://github.com/coltoneshaw/homedashboard/issues/1575)) ([36c4a47](https://github.com/coltoneshaw/homedashboard/commit/36c4a47445ad0f1a2ac1ff1af8709401a271d522))
* to-do rows are centered, the same height with stars, and a clamped heading keeps its letter tails ([#1578](https://github.com/coltoneshaw/homedashboard/issues/1578)) ([5407192](https://github.com/coltoneshaw/homedashboard/commit/54071926395bd9ac5ff11e47f3fce0ac03cd19c5))


### Performance

* dates make each formatter once ([#1614](https://github.com/coltoneshaw/homedashboard/issues/1614)) ([1381173](https://github.com/coltoneshaw/homedashboard/commit/1381173558b7b97eb22e29cfe545f49a7ac1cc4f))
* Everyone's day draws each lane's hours as one block ([#1623](https://github.com/coltoneshaw/homedashboard/issues/1623)) ([9fd83e0](https://github.com/coltoneshaw/homedashboard/commit/9fd83e0f4fb5f83c209a635d24cc09d30bc71f64))
* keep only the schedule styles the app draws ([#1631](https://github.com/coltoneshaw/homedashboard/issues/1631)) ([8813224](https://github.com/coltoneshaw/homedashboard/commit/8813224b6edd95de6e82557b4cdb46d3f4ef8edd))
* load only the Mantine core styles the app draws ([#1626](https://github.com/coltoneshaw/homedashboard/issues/1626)) ([319dd26](https://github.com/coltoneshaw/homedashboard/commit/319dd264ac85925ba36a04c02bff9de4c473f9e1))
* measure the tiles' labels, floors and lists in shared layouts ([#1628](https://github.com/coltoneshaw/homedashboard/issues/1628)) ([3ee34f0](https://github.com/coltoneshaw/homedashboard/commit/3ee34f0a8576eb5fc5e57e2832aa8fdab861f5bd))


### Docs

* arranging, New row, the page edge and the gallery's previews ([#1643](https://github.com/coltoneshaw/homedashboard/issues/1643)) ([edf942a](https://github.com/coltoneshaw/homedashboard/commit/edf942a906d77155cc8b803e35e9975f4839cd6b))

## [0.20.0](https://github.com/coltoneshaw/homedashboard/compare/v0.19.0...v0.20.0) (2026-12-28)


### Features

* a parent may reset the other parent's PIN ([#1563](https://github.com/coltoneshaw/homedashboard/issues/1563)) ([e68e3fe](https://github.com/coltoneshaw/homedashboard/commit/e68e3fe82e84d4ad0a6956e6fe6d52c3d1e06113))
* Admin People offers the other parent's PIN and role, after a question ([#1565](https://github.com/coltoneshaw/homedashboard/issues/1565)) ([8886b48](https://github.com/coltoneshaw/homedashboard/commit/8886b48025bc1c1a8649dcccf8d92f07e6432039))


### Fixes

* a dumbbell lift says its weight once ([#1555](https://github.com/coltoneshaw/homedashboard/issues/1555)) ([56591d6](https://github.com/coltoneshaw/homedashboard/commit/56591d6d7321d0f72298a80ad385303cc59e3506))
* a failing list of pages after a reader change says so and keeps asking; the signed-in pill shows its dot ([#1554](https://github.com/coltoneshaw/homedashboard/issues/1554)) ([b35754b](https://github.com/coltoneshaw/homedashboard/commit/b35754b517fbda18febd6906b1aca5b2ea0596aa))
* a goal's fractional amounts drop trailing zeros ([#1550](https://github.com/coltoneshaw/homedashboard/issues/1550)) ([5d0646b](https://github.com/coltoneshaw/homedashboard/commit/5d0646b4c657d4ed89717c48d757e5c3b02fbfa6))
* a goal's whole amounts show no decimals ([#1545](https://github.com/coltoneshaw/homedashboard/issues/1545)) ([130674a](https://github.com/coltoneshaw/homedashboard/commit/130674a3f0cdbb628cddb22173dc2c149f4144ef))
* a locked wall asks who it is for and a parent's PIN, never the kid's ([#1540](https://github.com/coltoneshaw/homedashboard/issues/1540)) ([4500716](https://github.com/coltoneshaw/homedashboard/commit/4500716a56fe90495469d176b74c5e6aa26c4feb))
* a tile's count dot slides under the dock ([#1556](https://github.com/coltoneshaw/homedashboard/issues/1556)) ([49479d7](https://github.com/coltoneshaw/homedashboard/commit/49479d72bdd95c9a95ca3012cacef6f8263d3a6b))
* a word too wide for its lane ends in dots, not a blank block ([#1557](https://github.com/coltoneshaw/homedashboard/issues/1557)) ([7c48471](https://github.com/coltoneshaw/homedashboard/commit/7c4847159790b10670adb4debcf04359d030d891))
* Add a tile in the Arrange bar sets up the tile first ([#1561](https://github.com/coltoneshaw/homedashboard/issues/1561)) ([374b74c](https://github.com/coltoneshaw/homedashboard/commit/374b74c11816f52acd10cf6c6766f26136be9668))
* Admin section rows are a finger's height on the wall ([#1549](https://github.com/coltoneshaw/homedashboard/issues/1549)) ([edd3487](https://github.com/coltoneshaw/homedashboard/commit/edd3487c035a6cc6d1639676767fe197f85f6541))
* Admin Seerr users says Seerr is not connected plainly ([#1566](https://github.com/coltoneshaw/homedashboard/issues/1566)) ([d0bef5e](https://github.com/coltoneshaw/homedashboard/commit/d0bef5e8fdfbd1aa9ca3002cd2c2f2f328f2e6d3))
* board walk 019: add from the gallery, When grid, settings words ([#1544](https://github.com/coltoneshaw/homedashboard/issues/1544)) ([d5372a7](https://github.com/coltoneshaw/homedashboard/commit/d5372a76f7d8cee7744a0337976eae6e784de01f))
* checkboxes, the page trail, Chores names and Movies rows are a finger's size on the wall and phone ([#1568](https://github.com/coltoneshaw/homedashboard/issues/1568)) ([1397cab](https://github.com/coltoneshaw/homedashboard/commit/1397cab8976e106418c069dd5ac0c44dd29587fb))
* chores rows keep one gap, bars share one column on the strong track ([#1553](https://github.com/coltoneshaw/homedashboard/issues/1553)) ([d757570](https://github.com/coltoneshaw/homedashboard/commit/d757570125b15bb3f18562ad6d575a551d9629a3))
* dock faces count the same on every page, More closes on Escape and for Arrange ([#1542](https://github.com/coltoneshaw/homedashboard/issues/1542)) ([9622721](https://github.com/coltoneshaw/homedashboard/commit/962272151061c292a461cf2f0f9fa0840e90852a))
* every goal reader takes the one standing order ([#1531](https://github.com/coltoneshaw/homedashboard/issues/1531)) ([8b84753](https://github.com/coltoneshaw/homedashboard/commit/8b847535c8b9d5cc3ef6078aad167763c3e0f33c))
* goal tiles share one number line, the reset page looks back at last week ([#1546](https://github.com/coltoneshaw/homedashboard/issues/1546)) ([f4df9ac](https://github.com/coltoneshaw/homedashboard/commit/f4df9acfa8d7a61eefd1b3763359367ff40cbac1))
* goals end as Missed by default short of the target, set-day goals hide How often ([#1541](https://github.com/coltoneshaw/homedashboard/issues/1541)) ([dfec445](https://github.com/coltoneshaw/homedashboard/commit/dfec445aa988c60158ad3db33ef8a64795e83482))
* House not-connected notice fits a small tile ([#1548](https://github.com/coltoneshaw/homedashboard/issues/1548)) ([55b320e](https://github.com/coltoneshaw/homedashboard/commit/55b320e46eb48fa6a61b06612cbad70fef60ede3))
* House says connected only when Home Assistant is connected ([#1543](https://github.com/coltoneshaw/homedashboard/issues/1543)) ([3833bcd](https://github.com/coltoneshaw/homedashboard/commit/3833bcd3638b7872ea600c0e6187e0cb81fc6fb9))
* Meals day cards keep their notes over Change and who cooks on one line ([#1562](https://github.com/coltoneshaw/homedashboard/issues/1562)) ([4955d76](https://github.com/coltoneshaw/homedashboard/commit/4955d76d115bc09daca7ac91427f786fc387db61))
* Meals day cards put who cooks on one line across the week ([#1558](https://github.com/coltoneshaw/homedashboard/issues/1558)) ([90c1eb6](https://github.com/coltoneshaw/homedashboard/commit/90c1eb67714376a397c8b26b05b65566a22baaf6))
* money limit states fit on one line, a kid's page reads before the board ([#1551](https://github.com/coltoneshaw/homedashboard/issues/1551)) ([cf3f1dc](https://github.com/coltoneshaw/homedashboard/commit/cf3f1dc31fe1aee130675fd2658215205461ccaa))
* phone day columns get the taller hour, so titles read whole ([#1552](https://github.com/coltoneshaw/homedashboard/issues/1552)) ([1b76964](https://github.com/coltoneshaw/homedashboard/commit/1b76964d86c8db11c0abda29626c57d4dd35605a))
* the Chores gallery draws each person's jobs card in their own name and color ([#1567](https://github.com/coltoneshaw/homedashboard/issues/1567)) ([ee64000](https://github.com/coltoneshaw/homedashboard/commit/ee64000079479ecdaf1fada2f7350cae97aada2d))
* the gallery draws Day squares and Timer as they look ([#1560](https://github.com/coltoneshaw/homedashboard/issues/1560)) ([4d110a7](https://github.com/coltoneshaw/homedashboard/commit/4d110a7ce8e550a0debf9efd7dfbaca9142a5659))
* the last-parent guard counts a sign-in name only while proxy sign-in is on ([#1564](https://github.com/coltoneshaw/homedashboard/issues/1564)) ([ca45d42](https://github.com/coltoneshaw/homedashboard/commit/ca45d428945a4330848676f6bb07c3f0d6f248e2))
* Tomorrow's plan keeps its events together at the top ([#1559](https://github.com/coltoneshaw/homedashboard/issues/1559)) ([f680f2f](https://github.com/coltoneshaw/homedashboard/commit/f680f2f0b7326bf7999102b8f5f17f8f132c57c1))
* when the reader changes the shell reads the pages again and leaves one they may not open ([#1547](https://github.com/coltoneshaw/homedashboard/issues/1547)) ([8e6ed45](https://github.com/coltoneshaw/homedashboard/commit/8e6ed45683a893c80b7430a9ecbb5ed1af76fe60))

## [0.19.0](https://github.com/coltoneshaw/homedashboard/compare/v0.18.0...v0.19.0) (2026-12-27)


### Features

* a goal everyone has left says the day it ended ([#1519](https://github.com/coltoneshaw/homedashboard/issues/1519)) ([e440900](https://github.com/coltoneshaw/homedashboard/commit/e440900110f4742abeac17f51ce6fa080ec0eadc))
* a goal keeps a person who left, with their name, and stops counting when no owner is left ([#1506](https://github.com/coltoneshaw/homedashboard/issues/1506)) ([cd27442](https://github.com/coltoneshaw/homedashboard/commit/cd27442c44ed7ce6751608a30160c92836522ca0)), refs [#216](https://github.com/coltoneshaw/homedashboard/issues/216)
* a goal says whose track ended, and the whole family only for the household ([#1510](https://github.com/coltoneshaw/homedashboard/issues/1510)) ([f8d783d](https://github.com/coltoneshaw/homedashboard/commit/f8d783d89d9bb9b3c0970709068d46e4862e0dcf))
* a goal whose number is no longer offered is retired, and an ended goal says its day ([#1517](https://github.com/coltoneshaw/homedashboard/issues/1517)) ([06203dd](https://github.com/coltoneshaw/homedashboard/commit/06203dd5e68736cc903f8be21e1c6d92f4e9ecae))
* a goal whose numbers lag says when they were last read and pauses after three whole days ([#1514](https://github.com/coltoneshaw/homedashboard/issues/1514)) ([2fa677b](https://github.com/coltoneshaw/homedashboard/commit/2fa677b194bba8af11f0606ee6ed5606ed3eeb3e))
* a goal whose pick is gone or whose owners have left says so ([#1511](https://github.com/coltoneshaw/homedashboard/issues/1511)) ([b6c1f79](https://github.com/coltoneshaw/homedashboard/commit/b6c1f793f335e0cf12db946539c283dfcf7b18d3))
* a goal whose source reads fail is unread, and the days not read are a gap ([#1509](https://github.com/coltoneshaw/homedashboard/issues/1509)) ([028903f](https://github.com/coltoneshaw/homedashboard/commit/028903f556e76c717c528c62bdfb14e0a0c9e8b1)), refs [#216](https://github.com/coltoneshaw/homedashboard/issues/216)
* a goal whose source was not read says so ([#1513](https://github.com/coltoneshaw/homedashboard/issues/1513)) ([8d8b2ac](https://github.com/coltoneshaw/homedashboard/commit/8d8b2ace381f2905dd2adaac93a1ff92362deb39))
* a parent logs a goal no screen offers by hand ([#1520](https://github.com/coltoneshaw/homedashboard/issues/1520)) ([6b4ab56](https://github.com/coltoneshaw/homedashboard/commit/6b4ab563b071b7b33a75e5c44734bbd9f5bf2a03))
* a parent pauses a goal and resumes it, and the days between are a gap ([#1518](https://github.com/coltoneshaw/homedashboard/issues/1518)) ([63a7210](https://github.com/coltoneshaw/homedashboard/commit/63a7210d90f7c6e30ccd3fd2cb7e0dff867d9eae))
* a parent pauses and resumes a goal from its sheet ([#1523](https://github.com/coltoneshaw/homedashboard/issues/1523)) ([577d874](https://github.com/coltoneshaw/homedashboard/commit/577d8742167d39240428c9d2764eba6de896c30c))
* Edit goal shows what a goal follows and offers Pick again ([#1491](https://github.com/coltoneshaw/homedashboard/issues/1491)) ([92da47c](https://github.com/coltoneshaw/homedashboard/commit/92da47c83b907723f6ce66352b4bd4e0de4b403e))
* the Fitness board starts with a tall Log, every workout on two lines ([#1503](https://github.com/coltoneshaw/homedashboard/issues/1503)) ([09fa8d1](https://github.com/coltoneshaw/homedashboard/commit/09fa8d178730d423a07d14a9f45808f7a363cd8b))
* the week tile shows a day's hidden count in its heading ([#1499](https://github.com/coltoneshaw/homedashboard/issues/1499)) ([843e30e](https://github.com/coltoneshaw/homedashboard/commit/843e30e34bdc4a7d12f6499e649a93f2f47685db))
* the year tile counts goals whose pick is gone apart ([#1516](https://github.com/coltoneshaw/homedashboard/issues/1516)) ([6a49c76](https://github.com/coltoneshaw/homedashboard/commit/6a49c76d257955e56f8c72620a0d0dffef73d6b2))


### Fixes

* a goal nobody can tick offers no skip ([#1526](https://github.com/coltoneshaw/homedashboard/issues/1526)) ([bd34f74](https://github.com/coltoneshaw/homedashboard/commit/bd34f740528c9eb9ae261d5a75609e94ba2261ab))
* a goal nobody can tick sends no cells ([#1524](https://github.com/coltoneshaw/homedashboard/issues/1524)) ([3908f0e](https://github.com/coltoneshaw/homedashboard/commit/3908f0ed60047937f55898e423b07f6503723ea3))
* a goal opened again has no paused gap for the days it was closed ([#1494](https://github.com/coltoneshaw/homedashboard/issues/1494)) ([8f48f0c](https://github.com/coltoneshaw/homedashboard/commit/8f48f0caa0e2ab9b57beb0c986846d8d2457e39b))
* a goal's canSkip is its state, whoever reads it ([#1527](https://github.com/coltoneshaw/homedashboard/issues/1527)) ([0cd3b6c](https://github.com/coltoneshaw/homedashboard/commit/0cd3b6ce648f16a6a19f598a8847e12807c1acc4))
* a paused goal takes no entry by hand and sends no to-do ([#1488](https://github.com/coltoneshaw/homedashboard/issues/1488)) ([3755ea4](https://github.com/coltoneshaw/homedashboard/commit/3755ea41d288f79dc8aebedf8a1cb997592fe4a3))
* a person made inactive is taken off their goals ([#1501](https://github.com/coltoneshaw/homedashboard/issues/1501)) ([d32bdce](https://github.com/coltoneshaw/homedashboard/commit/d32bdce546f2afa16a001d8763a32cf380f972cc)), refs [#216](https://github.com/coltoneshaw/homedashboard/issues/216)
* an ended goal offers no Skip ([#1528](https://github.com/coltoneshaw/homedashboard/issues/1528)) ([8fb3aa3](https://github.com/coltoneshaw/homedashboard/commit/8fb3aa3b21a969e15111b590b46988222a4c11cb))
* movies accepts a WebP poster from his Seerr ([#1496](https://github.com/coltoneshaw/homedashboard/issues/1496)) ([ed87d95](https://github.com/coltoneshaw/homedashboard/commit/ed87d952d18ed79d681bdb567e33d6b453f5bace))
* the layout check reads a row past the end of a list as hidden, not under the dock ([#1521](https://github.com/coltoneshaw/homedashboard/issues/1521)) ([3312808](https://github.com/coltoneshaw/homedashboard/commit/33128082986892ca5ccd9d8cec5ebcd0af70383d))


### Docs

* goals lifecycle says what the code does ([#1508](https://github.com/coltoneshaw/homedashboard/issues/1508)) ([1f4e336](https://github.com/coltoneshaw/homedashboard/commit/1f4e336034e065e5bff103646ee2d51bd984ca41)), refs [#216](https://github.com/coltoneshaw/homedashboard/issues/216)

## [0.18.0](https://github.com/coltoneshaw/homedashboard/compare/v0.17.0...v0.18.0) (2026-12-27)


### Features

* a board hides a tile when the server says its number is a clear no ([#1445](https://github.com/coltoneshaw/homedashboard/issues/1445)) ([5e43f5a](https://github.com/coltoneshaw/homedashboard/commit/5e43f5af1715a8253c8d918c122a7c12db1e3528))
* a board holds its tiles still while someone touches the screen ([#1432](https://github.com/coltoneshaw/homedashboard/issues/1432)) ([b318f48](https://github.com/coltoneshaw/homedashboard/commit/b318f48baa0a40c97ec2e940e88131f26698516a))
* a board tile can show only when a number says so ([#1426](https://github.com/coltoneshaw/homedashboard/issues/1426)) ([7175e9a](https://github.com/coltoneshaw/homedashboard/commit/7175e9ab06dee349e789dde1ea1f66842986d6a3))
* a board tile's showWhen is answered as shown, hidden or unknown ([#1430](https://github.com/coltoneshaw/homedashboard/issues/1430)) ([c2c33f2](https://github.com/coltoneshaw/homedashboard/commit/c2c33f2bd7a8755c896f6897fb6ae7e441d72dfb))
* a Day squares tile any module's number can feed, a day at a time ([#1416](https://github.com/coltoneshaw/homedashboard/issues/1416)) ([56b593a](https://github.com/coltoneshaw/homedashboard/commit/56b593a5df5d84af621a6f1910d7ed11f3d6437a))
* a goal unit has a word for one as well as for many ([#1457](https://github.com/coltoneshaw/homedashboard/issues/1457)) ([f1547ed](https://github.com/coltoneshaw/homedashboard/commit/f1547ed67e55f206d082503c148c06896a377337))
* a ready tile may ask for one choice, and Money offers Savings goal and Balance ([#1453](https://github.com/coltoneshaw/homedashboard/issues/1453)) ([39dc756](https://github.com/coltoneshaw/homedashboard/commit/39dc75692e7315da22a24a7313b699840cb583b4))
* a tile's times dialog sets the number it shows only when ([#1431](https://github.com/coltoneshaw/homedashboard/issues/1431)) ([7d9a56d](https://github.com/coltoneshaw/homedashboard/commit/7d9a56db8fc814dca9345d5649021eccd180fbfb))
* a widget may offer named looks, picked in Arrange, and the Friday movie tile offers Poster and Plain ([#1462](https://github.com/coltoneshaw/homedashboard/issues/1462)) ([80c66e4](https://github.com/coltoneshaw/homedashboard/commit/80c66e46bc805acdc73c1adc2e739a79dfaaf4f6))
* Admin says what uses a module or a thing before it goes ([#1422](https://github.com/coltoneshaw/homedashboard/issues/1422)) ([acec0c1](https://github.com/coltoneshaw/homedashboard/commit/acec0c195cc3b2f5e608b39853cd13414b78a457))
* an output can say its Now gives a status ([#1411](https://github.com/coltoneshaw/homedashboard/issues/1411)) ([015b7ec](https://github.com/coltoneshaw/homedashboard/commit/015b7ecda417ee98aba134f688d4248dc0d32bdb))
* an output of Goals may not make a goal ([#1464](https://github.com/coltoneshaw/homedashboard/issues/1464)) ([6a5c384](https://github.com/coltoneshaw/homedashboard/commit/6a5c384281f1dee33303f270d7475e9df2bcd910))
* chores offers jobs done and the star bank as outputs ([#1415](https://github.com/coltoneshaw/homedashboard/issues/1415)) ([56316c0](https://github.com/coltoneshaw/homedashboard/commit/56316c07d2f7dcae720d0d35daca4a01e1808137))
* Chores offers Jobs done this week and Stars in the bank as ready tiles ([#1433](https://github.com/coltoneshaw/homedashboard/issues/1433)) ([a9f2e4e](https://github.com/coltoneshaw/homedashboard/commit/a9f2e4edaa194dff8c935c0958c4b201878ec4df))
* day squares and Money's calendar say the server's facts about the days ([#1475](https://github.com/coltoneshaw/homedashboard/issues/1475)) ([aed55d2](https://github.com/coltoneshaw/homedashboard/commit/aed55d273bed6623ae0ca91d76ac997eee727123))
* each goal card in the gallery draws its own goal ([#1461](https://github.com/coltoneshaw/homedashboard/issues/1461)) ([20069a2](https://github.com/coltoneshaw/homedashboard/commit/20069a268560c3c8d1c5421d2b43c3af90b3648e))
* Fitness offers Days worked out as a ready tile ([#1435](https://github.com/coltoneshaw/homedashboard/issues/1435)) ([3b07903](https://github.com/coltoneshaw/homedashboard/commit/3b079035d74db263a032fe747eab3e823496f7c0))
* GET /outputs lists the people each output may be read for ([#1420](https://github.com/coltoneshaw/homedashboard/issues/1420)) ([6623458](https://github.com/coltoneshaw/homedashboard/commit/662345831e3374a07b4e311e9d10c0d7ff295ec0))
* GET /outputs/readers says who may read a number ([#1466](https://github.com/coltoneshaw/homedashboard/issues/1466)) ([92bc896](https://github.com/coltoneshaw/homedashboard/commit/92bc896fb9e9cd8673cf6936061ceb5d57ebc3a6))
* in Arrange an icon says why the server hid or kept a tile, and opens its times ([#1449](https://github.com/coltoneshaw/homedashboard/issues/1449)) ([79ea8de](https://github.com/coltoneshaw/homedashboard/commit/79ea8de9865c4de51837290cd812b24692660ef8))
* money shares and flow as outputs ([#1436](https://github.com/coltoneshaw/homedashboard/issues/1436)) ([862c20a](https://github.com/coltoneshaw/homedashboard/commit/862c20aae2ce70165c252c9e763b3b7b0c9a88d3))
* Money's shares are outputs a linked tile reads ([#1439](https://github.com/coltoneshaw/homedashboard/issues/1439)) ([70e4b08](https://github.com/coltoneshaw/homedashboard/commit/70e4b08bae27779b13e53ea14f4ce748a725c146))
* Only when says who will not see the tile ([#1471](https://github.com/coltoneshaw/homedashboard/issues/1471)) ([07adc33](https://github.com/coltoneshaw/homedashboard/commit/07adc3310cb289d8dd865dc8f6dadfb23503d12c))
* ready tiles in the gallery, first Miles this week ([#1413](https://github.com/coltoneshaw/homedashboard/issues/1413)) ([8f89563](https://github.com/coltoneshaw/homedashboard/commit/8f89563d6c6864efe1ecc8efd25a41c8aea08650))
* the facts under day squares are worked out on the server ([#1472](https://github.com/coltoneshaw/homedashboard/issues/1472)) ([ffa8172](https://github.com/coltoneshaw/homedashboard/commit/ffa81727e0bf8d49139070fb34d082d8c0400466))
* the gallery offers New goal, which places a tile of the goal it makes ([#1459](https://github.com/coltoneshaw/homedashboard/issues/1459)) ([861791f](https://github.com/coltoneshaw/homedashboard/commit/861791f9c1b92cb6dbab4a2842887071be53e5d2))
* what uses a module or a thing ([#1419](https://github.com/coltoneshaw/homedashboard/issues/1419)) ([100bf5f](https://github.com/coltoneshaw/homedashboard/commit/100bf5f85c6a50560a6809064bcc99aaa0f667de))
* Which category? is one search field when there are many choices ([#1477](https://github.com/coltoneshaw/homedashboard/issues/1477)) ([9df33ee](https://github.com/coltoneshaw/homedashboard/commit/9df33eefce8eb014f1b71ff8c05023d810d858dc))


### Fixes

* a board's shown read reads the number alone, no months ([#1440](https://github.com/coltoneshaw/homedashboard/issues/1440)) ([faf5504](https://github.com/coltoneshaw/homedashboard/commit/faf55043d3fdaf71a976542c2ab6844eedbec6e9))
* a failed poster says why in the log ([#1428](https://github.com/coltoneshaw/homedashboard/issues/1428)) ([6380f4c](https://github.com/coltoneshaw/homedashboard/commit/6380f4c84d93d8f03daa7efd875f390db336808f))
* a followed count says the word for one after exactly one ([#1465](https://github.com/coltoneshaw/homedashboard/issues/1465)) ([b762a46](https://github.com/coltoneshaw/homedashboard/commit/b762a464e1cfa6eee88365cb8d950deccea6c5d4))
* a Friday poster that does not load draws the plain look ([#1427](https://github.com/coltoneshaw/homedashboard/issues/1427)) ([37b5a49](https://github.com/coltoneshaw/homedashboard/commit/37b5a49f47ba62a17f84303e5de139c05c26562f))
* a gallery card named for one lift draws that lift ([#1418](https://github.com/coltoneshaw/homedashboard/issues/1418)) ([b34b6f9](https://github.com/coltoneshaw/homedashboard/commit/b34b6f9f3ece8397fbb7e88d5beb55ef8ed0538a))
* Fitness's Next scrolls on the fitted wall instead of cutting sessions ([#1482](https://github.com/coltoneshaw/homedashboard/issues/1482)) ([6bcd863](https://github.com/coltoneshaw/homedashboard/commit/6bcd863af31c64cc5ec241171488010f47c0963b))
* GET /outputs lists only people with the thing, drops people-only outputs nobody may read ([#1424](https://github.com/coltoneshaw/homedashboard/issues/1424)) ([0facce7](https://github.com/coltoneshaw/homedashboard/commit/0facce73e4855c0fd77646c04824436005f4e4d3))
* main builds again after readOne returns one result ([#1438](https://github.com/coltoneshaw/homedashboard/issues/1438)) ([b1f38f9](https://github.com/coltoneshaw/homedashboard/commit/b1f38f9827637f7f6db3ca4979d4028d91be6314))
* record tile counts skipped windows apart and names months in full ([#1478](https://github.com/coltoneshaw/homedashboard/issues/1478)) ([0526ede](https://github.com/coltoneshaw/homedashboard/commit/0526edeccd3dd3432aad2a4620d73a54fa33ba4a))
* Sunday reset and Our year fit the wall's window ([#1458](https://github.com/coltoneshaw/homedashboard/issues/1458)) ([efa1193](https://github.com/coltoneshaw/homedashboard/commit/efa11933c26fcb32afc1ccc43d1866057c177f93))
* the narrow spending tile draws Monday to Sunday of this week ([#1447](https://github.com/coltoneshaw/homedashboard/issues/1447)) ([b92a433](https://github.com/coltoneshaw/homedashboard/commit/b92a4338dc9f63bb93e2fe497b93cfc475daa26d))
* the read answer and the goal types carry the word for one ([#1463](https://github.com/coltoneshaw/homedashboard/issues/1463)) ([4c41904](https://github.com/coltoneshaw/homedashboard/commit/4c41904bc0dfd5421b0647b94a3699f04835435c))
* tile setup asks whose only for whom a number may be read ([#1425](https://github.com/coltoneshaw/homedashboard/issues/1425)) ([0bf28c4](https://github.com/coltoneshaw/homedashboard/commit/0bf28c48fbdb4b59475ef8b5cf19e7c8d84f18bb))


### Docs

* say what readOne and the output read do now ([#1444](https://github.com/coltoneshaw/homedashboard/issues/1444)) ([da306fa](https://github.com/coltoneshaw/homedashboard/commit/da306fab30b4a70466da2688127a53c122252dd2))
* what a tile that shows when says, with its end to end test ([#1437](https://github.com/coltoneshaw/homedashboard/issues/1437)) ([5efb57b](https://github.com/coltoneshaw/homedashboard/commit/5efb57ba1b32251e676beefa9ebc3e8736c20baf))

## [0.17.0](https://github.com/coltoneshaw/homedashboard/compare/v0.16.0...v0.17.0) (2026-12-27)


### Features

* a linked tile draws its six standings, and one writer writes every followed number ([#1376](https://github.com/coltoneshaw/homedashboard/issues/1376)) ([9977feb](https://github.com/coltoneshaw/homedashboard/commit/9977feb82f9847eb9f3c3e72bd059b029abf65d7))
* a module's settings are declared as fields and Admin draws its form from them ([#1404](https://github.com/coltoneshaw/homedashboard/issues/1404)) ([bf30549](https://github.com/coltoneshaw/homedashboard/commit/bf30549971ba2b5842f11d4934a769bf5187c97f))
* a Number tile can follow an output, such as miles run ([#1406](https://github.com/coltoneshaw/homedashboard/issues/1406)) ([9e606be](https://github.com/coltoneshaw/homedashboard/commit/9e606be7c6c735fddb6bcfe9e5e1542d0e2f4522))
* a paused goal names the day of its last read ([#1386](https://github.com/coltoneshaw/homedashboard/issues/1386)) ([4f19ed0](https://github.com/coltoneshaw/homedashboard/commit/4f19ed04dabc515fac0a2b86516af69e02df04dc))
* a paused goal says Paused on its tracks and the rollup counts it apart ([#1399](https://github.com/coltoneshaw/homedashboard/issues/1399)) ([d30a146](https://github.com/coltoneshaw/homedashboard/commit/d30a14622981fcc3ace0f140d8e0a52248c98666))
* a tile can be a picture, and the movie night poster fills its tile ([#1383](https://github.com/coltoneshaw/homedashboard/issues/1383)) ([52f5ea9](https://github.com/coltoneshaw/homedashboard/commit/52f5ea9024bfaa810238cdce6215e01425a499db))
* a tile with no label still draws its controls ([#1398](https://github.com/coltoneshaw/homedashboard/issues/1398)) ([1421d94](https://github.com/coltoneshaw/homedashboard/commit/1421d943f9f9ad4bcd3be41cd07b3b3cfa866702))
* a total with no Now adds up over today, week, month or year ([#1395](https://github.com/coltoneshaw/homedashboard/issues/1395)) ([dcdf040](https://github.com/coltoneshaw/homedashboard/commit/dcdf04054838f35b46e3fc464e2fe03d78350164))
* a widget can say which outputs it needs ([#1410](https://github.com/coltoneshaw/homedashboard/issues/1410)) ([f3e2bbc](https://github.com/coltoneshaw/homedashboard/commit/f3e2bbca0863f61952899d9d9589058819115dd1))
* an output may name its own module's page ([#1408](https://github.com/coltoneshaw/homedashboard/issues/1408)) ([10f28a2](https://github.com/coltoneshaw/homedashboard/commit/10f28a2001800475360cac8feaeb802d04531e35))
* Calendar's month view and time to leave are declared as fields ([#1409](https://github.com/coltoneshaw/homedashboard/issues/1409)) ([bb47c01](https://github.com/coltoneshaw/homedashboard/commit/bb47c012daa4e93655a98fed850ed220b6b0c436))
* GET /outputs lists the numbers a tile can follow, cut to the reader ([#1393](https://github.com/coltoneshaw/homedashboard/issues/1393)) ([8f96da6](https://github.com/coltoneshaw/homedashboard/commit/8f96da6bd7ce236680028795ba79ca7799775ad5))
* GET /outputs/read answers a board's followed numbers, each with how it stands ([#1397](https://github.com/coltoneshaw/homedashboard/issues/1397)) ([e70771b](https://github.com/coltoneshaw/homedashboard/commit/e70771bf061df665598d34ce7446e89a5d50a801))
* goal tiles lead with the figure, and Our year counts ([#1403](https://github.com/coltoneshaw/homedashboard/issues/1403)) ([37d2438](https://github.com/coltoneshaw/homedashboard/commit/37d2438894f716e25c2411900f1ec76d634b5cd4))
* Money's account balance reads for a tile, for a parent only ([#1392](https://github.com/coltoneshaw/homedashboard/issues/1392)) ([fbb625d](https://github.com/coltoneshaw/homedashboard/commit/fbb625d3caa70d6d9e714e741ee69ade80687ce9))
* one read for every output a board follows ([#1401](https://github.com/coltoneshaw/homedashboard/issues/1401)) ([54fa325](https://github.com/coltoneshaw/homedashboard/commit/54fa32545051bd51fb7c6d5d580fb7861691ff68))
* one trend look on every page ([#1394](https://github.com/coltoneshaw/homedashboard/issues/1394)) ([d8ee074](https://github.com/coltoneshaw/homedashboard/commit/d8ee07469c9d8d1370089c93f30341e0c3983d44))
* outputs grow from goal offers, with who may read each ([#1389](https://github.com/coltoneshaw/homedashboard/issues/1389)) ([f832a5a](https://github.com/coltoneshaw/homedashboard/commit/f832a5a89940b3f653dab45e0fd605cdceae46a9))
* the app refuses at start a second module for one source and a bad goal offer list ([#1384](https://github.com/coltoneshaw/homedashboard/issues/1384)) ([cf0bdb9](https://github.com/coltoneshaw/homedashboard/commit/cf0bdb9dee269da6b2c6edf6fc70f85d1fde32a9))
* the board read answers a total by day, and a tile's total is so far ([#1412](https://github.com/coltoneshaw/homedashboard/issues/1412)) ([7dff261](https://github.com/coltoneshaw/homedashboard/commit/7dff2614bf35dfd2fcc7c548013e32656605b7b5))
* the phone's More is a grid of pages, yours with a count first ([#1400](https://github.com/coltoneshaw/homedashboard/issues/1400)) ([34fcdba](https://github.com/coltoneshaw/homedashboard/commit/34fcdba41bb92e0618fa10e59cd8c32334d777d9))
* the roll-up counts each goal once in byGoal ([#216](https://github.com/coltoneshaw/homedashboard/issues/216)) ([#1405](https://github.com/coltoneshaw/homedashboard/issues/1405)) ([4dfa664](https://github.com/coltoneshaw/homedashboard/commit/4dfa664c48c4a1ce8f4ef8a4ec667373f29b4c95))


### Fixes

* a paused goal is scored as of its last read, and its days off are a paused gap ([#1375](https://github.com/coltoneshaw/homedashboard/issues/1375)) ([def1a75](https://github.com/coltoneshaw/homedashboard/commit/def1a757430f981aa0a78f104a788de61bdad834))
* a week with no room for one card leaves the picture out (t908) ([#1396](https://github.com/coltoneshaw/homedashboard/issues/1396)) ([ee00a0c](https://github.com/coltoneshaw/homedashboard/commit/ee00a0c6357c9391e571ab1344e100707749c452))
* an output answer leaves out a value that is not there ([#1407](https://github.com/coltoneshaw/homedashboard/issues/1407)) ([2f90436](https://github.com/coltoneshaw/homedashboard/commit/2f904368d44a0120e2677161df042f1d0d3eb50a))
* GET /outputs/read answers unavailable for a person who was removed ([#1402](https://github.com/coltoneshaw/homedashboard/issues/1402)) ([3ad0ad0](https://github.com/coltoneshaw/homedashboard/commit/3ad0ad091d9815ba9f89198c969f6614bb5d4bbe))
* past travel stays readable while Chores is off ([#1368](https://github.com/coltoneshaw/homedashboard/issues/1368)) ([7a4ecfc](https://github.com/coltoneshaw/homedashboard/commit/7a4ecfc7ac8e27df9450c0b3824ce915714c8032))
* the connections test's output says isByDay ([#1417](https://github.com/coltoneshaw/homedashboard/issues/1417)) ([d838871](https://github.com/coltoneshaw/homedashboard/commit/d838871fc4e2c25e382950a8c460f6531d321b1a))
* the week's dinners tile leaves the rest of the board its place at mid heights (t869) ([#1379](https://github.com/coltoneshaw/homedashboard/issues/1379)) ([3d5dfa2](https://github.com/coltoneshaw/homedashboard/commit/3d5dfa21cbf659615bfaf7e78209ab52fa3fc881))
* watchSizes ignores a missing ResizeObserver ([#1290](https://github.com/coltoneshaw/homedashboard/issues/1290) follow-up) ([#1377](https://github.com/coltoneshaw/homedashboard/issues/1377)) ([0d386f1](https://github.com/coltoneshaw/homedashboard/commit/0d386f1df6fdc3953bfe3dd15ad07a189cd2fd2e))

## [0.16.0](https://github.com/coltoneshaw/homedashboard/compare/v0.15.0...v0.16.0) (2026-12-26)


### Features

* a parent turns away mode on and off ([#1345](https://github.com/coltoneshaw/homedashboard/issues/1345)) ([569584a](https://github.com/coltoneshaw/homedashboard/commit/569584a4394f8ef9a2adb198854e935f26236d82))
* Admin, Plus button orders the dock's Add list ([#1359](https://github.com/coltoneshaw/homedashboard/issues/1359)) ([e5c85f6](https://github.com/coltoneshaw/homedashboard/commit/e5c85f660fabb671b9fb821f33df08477d0a8e1a))
* an away wall is told nothing of the household ([#1357](https://github.com/coltoneshaw/homedashboard/issues/1357)) ([9b79ffc](https://github.com/coltoneshaw/homedashboard/commit/9b79ffca5dbc63206e29d004b214e291a06ea6d5))
* an away wall shows a dark clock, and a parent turns away on from the wall or Admin ([#1363](https://github.com/coltoneshaw/homedashboard/issues/1363)) ([9244dd1](https://github.com/coltoneshaw/homedashboard/commit/9244dd19862db38ba7821d5f5fbcd0f2b5dea8e0))
* an away wall's stream hears only that away changed and what is urgent ([#1358](https://github.com/coltoneshaw/homedashboard/issues/1358)) ([a2047f4](https://github.com/coltoneshaw/homedashboard/commit/a2047f4577045081441a5f262ab5289310c5693d))
* homedashboard away off, and away mode in the docs ([#1362](https://github.com/coltoneshaw/homedashboard/issues/1362)) ([bc14726](https://github.com/coltoneshaw/homedashboard/commit/bc14726d09a0888de4e7f457a70c6f5986b0ff4b))
* one Add in the dock, each module lists what it adds ([#1349](https://github.com/coltoneshaw/homedashboard/issues/1349)) ([8c169cc](https://github.com/coltoneshaw/homedashboard/commit/8c169cc3d107247d8efe4938c75cc13380708093))
* one household list of plus button actions ([#1348](https://github.com/coltoneshaw/homedashboard/issues/1348)) ([b890ba2](https://github.com/coltoneshaw/homedashboard/commit/b890ba274c76b4491d35b86bcce84b902f51982c))


### Fixes

* a touch screen's thumb targets are at least 48 px ([#1366](https://github.com/coltoneshaw/homedashboard/issues/1366)) ([964260d](https://github.com/coltoneshaw/homedashboard/commit/964260de4c0f5962dcd6bdda65d47629d70e25bd))
* cap Talk's server threads and retry a failed health check sooner ([#1346](https://github.com/coltoneshaw/homedashboard/issues/1346)) ([9d410b2](https://github.com/coltoneshaw/homedashboard/commit/9d410b2e23755befa5604dad0356ff3998c7b531))
* make a sentence wait for Talk's start-up prime instead of cancelling it ([#1351](https://github.com/coltoneshaw/homedashboard/issues/1351)) ([ea56078](https://github.com/coltoneshaw/homedashboard/commit/ea560786c7294abe7780ee3fabff9665694b7fa0))
* refit a list before paint when its tile grows ([#1361](https://github.com/coltoneshaw/homedashboard/issues/1361)) ([6d5eec8](https://github.com/coltoneshaw/homedashboard/commit/6d5eec8dd72a8bb3a92400d2d516363be4d552e7))
* refuse module settings that are too long before reading them ([#1354](https://github.com/coltoneshaw/homedashboard/issues/1354)) ([d8dc9a3](https://github.com/coltoneshaw/homedashboard/commit/d8dc9a3454bcab68a4ff12a03dc3c7cde72dfbde))
* saving a module's settings merges them instead of replacing ([#1352](https://github.com/coltoneshaw/homedashboard/issues/1352)) ([be0f79c](https://github.com/coltoneshaw/homedashboard/commit/be0f79ce9c758c732f5ec3cd07f1c92894b2250d)), refs [#1343](https://github.com/coltoneshaw/homedashboard/issues/1343)


### Performance

* measure the floor and the fit pass in steps (t823 part 2) ([#1290](https://github.com/coltoneshaw/homedashboard/issues/1290)) ([8daaf8e](https://github.com/coltoneshaw/homedashboard/commit/8daaf8ec8df4a3bd8e9d33f23cb6ab75c3f58772))


### Docs

* a module settings save merges ([#1360](https://github.com/coltoneshaw/homedashboard/issues/1360)) ([0942de9](https://github.com/coltoneshaw/homedashboard/commit/0942de9cd8c731e02c6baf10220dd0ae199a4e75))
* fix two stale lines on integration secrets and locked goals ([#1353](https://github.com/coltoneshaw/homedashboard/issues/1353)) ([f10ea27](https://github.com/coltoneshaw/homedashboard/commit/f10ea27cf4bc45cfe93aadf94deb28f6de7e31b1))
* module settings saves merge at the top level ([#1356](https://github.com/coltoneshaw/homedashboard/issues/1356)) ([794b5cf](https://github.com/coltoneshaw/homedashboard/commit/794b5cfd055ee0d5fa1fe06f9c0269aa2c10ecd8))
* widgets.md names needsModules where it said needs ([#1367](https://github.com/coltoneshaw/homedashboard/issues/1367)) ([0ba23c0](https://github.com/coltoneshaw/homedashboard/commit/0ba23c098397815664209db9e531cbecdea7565f))

## [0.15.0](https://github.com/coltoneshaw/homedashboard/compare/v0.14.0...v0.15.0) (2026-12-26)


### Features

* a look's hard-to-read colors are found with the server's rule ([#1314](https://github.com/coltoneshaw/homedashboard/issues/1314)) ([cac917b](https://github.com/coltoneshaw/homedashboard/commit/cac917ba495d09d17c9442009753828e54d6392d))
* a phone is told when a film is ready ([#1323](https://github.com/coltoneshaw/homedashboard/issues/1323)) ([434ef90](https://github.com/coltoneshaw/homedashboard/commit/434ef9028dc7d6c89b4373974cc411a1b6c9c878))
* a worker can run its dev server at a day it names ([#1282](https://github.com/coltoneshaw/homedashboard/issues/1282)) ([86a108d](https://github.com/coltoneshaw/homedashboard/commit/86a108de41871e0a1ae43dd7a994d093aba5feee))
* Admin lists the phones that get notices ([#1330](https://github.com/coltoneshaw/homedashboard/issues/1330)) ([9802c85](https://github.com/coltoneshaw/homedashboard/commit/9802c852277e64241c7873fd044cea38700ddf75))
* Admin sets phones' quiet hours and which notices reach them ([#1335](https://github.com/coltoneshaw/homedashboard/issues/1335)) ([a3bf3f5](https://github.com/coltoneshaw/homedashboard/commit/a3bf3f5a7db981625b024bb522bcfcc5b2d8f6d8))
* alerts stand in a band under the top bar ([#1271](https://github.com/coltoneshaw/homedashboard/issues/1271)) ([c83deb3](https://github.com/coltoneshaw/homedashboard/commit/c83deb3cdb0ab1e2aca2151db5ec83980da449fb))
* anyone may read last week's chores board ([#1306](https://github.com/coltoneshaw/homedashboard/issues/1306)) ([8d0bcd6](https://github.com/coltoneshaw/homedashboard/commit/8d0bcd6a5fb94267d1633b3965a8bae893b1d3cf)), refs [#1276](https://github.com/coltoneshaw/homedashboard/issues/1276)
* budget used: bigger chart, figures under it, plain white tile ([#1283](https://github.com/coltoneshaw/homedashboard/issues/1283)) ([6311837](https://github.com/coltoneshaw/homedashboard/commit/6311837bb28ebc9343f774cc709ed390e58d4097))
* budget used: layout follows its own width in CSS ([#1299](https://github.com/coltoneshaw/homedashboard/issues/1299)) ([821e266](https://github.com/coltoneshaw/homedashboard/commit/821e2669ec939bdb1abcf78ee6de4e4c87914240))
* file a finished workout from outside ([#1278](https://github.com/coltoneshaw/homedashboard/issues/1278)) ([174a08d](https://github.com/coltoneshaw/homedashboard/commit/174a08df03e298611b219823e4013bd4e05a7b76))
* GET /goals gives each goal's ask for next week ([#1310](https://github.com/coltoneshaw/homedashboard/issues/1310)) ([7be17a5](https://github.com/coltoneshaw/homedashboard/commit/7be17a55e8be10d13701cb16aeae041f9a92717b))
* give workouts a general source id in place of the Strava activity id ([#1273](https://github.com/coltoneshaw/homedashboard/issues/1273)) ([6c28b2e](https://github.com/coltoneshaw/homedashboard/commit/6c28b2e90b73c956e8220a9e2c599865f6570d8f))
* log a run in a live session ([#1285](https://github.com/coltoneshaw/homedashboard/issues/1285)) ([b851495](https://github.com/coltoneshaw/homedashboard/commit/b851495d4811c656272a4e2fef2cb714d0774d69))
* money tiles: thicker tinted bars, bigger type, one block per day ([#1272](https://github.com/coltoneshaw/homedashboard/issues/1272)) ([e236fc8](https://github.com/coltoneshaw/homedashboard/commit/e236fc8f413dd43241b266f97282ea4754718caf))
* Movies tells the asker and the parents when a film is ready ([#1319](https://github.com/coltoneshaw/homedashboard/issues/1319)) ([7b4ff45](https://github.com/coltoneshaw/homedashboard/commit/7b4ff45aa1437f76da95c9d0caa0223cd8c59297))
* notify this phone from the person's menu ([#1324](https://github.com/coltoneshaw/homedashboard/issues/1324)) ([cb3b37c](https://github.com/coltoneshaw/homedashboard/commit/cb3b37c1ae621044e07a339388d539108b7688cb))
* PaceBar band and BigNumber beside, for Money's bars and numbers ([#1318](https://github.com/coltoneshaw/homedashboard/issues/1318)) ([bbe7f61](https://github.com/coltoneshaw/homedashboard/commit/bbe7f61d55d8784c84b785c7676cf38f416b6d3c))
* ready themes, server part with an Easter run ([#1303](https://github.com/coltoneshaw/homedashboard/issues/1303)) ([80baa81](https://github.com/coltoneshaw/homedashboard/commit/80baa818366aa0c22461860b2266a594d1f987c4))
* send notices to phones ([#1320](https://github.com/coltoneshaw/homedashboard/issues/1320)) ([be9050d](https://github.com/coltoneshaw/homedashboard/commit/be9050d7db6802b972f4aa743704ea1962b1c2cd))
* Send to my phone shows a code for the grocery list ([#1288](https://github.com/coltoneshaw/homedashboard/issues/1288)) ([40839db](https://github.com/coltoneshaw/homedashboard/commit/40839db6a73cd4c6e51a32e0bf20f7a85c00b12c))
* tall basic tiles fill their tile; the ring's track is a tint of its color ([#1302](https://github.com/coltoneshaw/homedashboard/issues/1302)) ([23fbbb0](https://github.com/coltoneshaw/homedashboard/commit/23fbbb07f2c0e8fb876ff8b00e0f57672b23eb2d))
* tapping a film-ready notice opens the film ([#1322](https://github.com/coltoneshaw/homedashboard/issues/1322)) ([60f69b9](https://github.com/coltoneshaw/homedashboard/commit/60f69b98465f124940ece04e4509ed98269c70d8))
* the editor starts a copy from any ready theme ([#1331](https://github.com/coltoneshaw/homedashboard/issues/1331)) ([b02876a](https://github.com/coltoneshaw/homedashboard/commit/b02876a7509d0e22e1b359e938854e9c71e378c7))
* the editor warns when a look has colors that cannot be read ([#1327](https://github.com/coltoneshaw/homedashboard/issues/1327)) ([d468479](https://github.com/coltoneshaw/homedashboard/commit/d468479d49fe77c0d49442ff0d35b57d87825b54))
* the ground for notices on phones ([#1294](https://github.com/coltoneshaw/homedashboard/issues/1294)) ([16d4090](https://github.com/coltoneshaw/homedashboard/commit/16d40900ffbf79c5ebac32575f97bdddd534dc45))
* the PIN pad takes 4 to 8 digits and an OK key ([#1292](https://github.com/coltoneshaw/homedashboard/issues/1292)) ([1f7518e](https://github.com/coltoneshaw/homedashboard/commit/1f7518e1cc5892eaecc9fd4bab2d0d22b884dc00))
* the seed raises its leave alert again ([#1295](https://github.com/coltoneshaw/homedashboard/issues/1295)) ([b8034c0](https://github.com/coltoneshaw/homedashboard/commit/b8034c0ba89fb3f4f37610f7c8234602ff64bcd7))
* the wall may frame its own theme preview address and nothing else ([#1316](https://github.com/coltoneshaw/homedashboard/issues/1316)) ([2630af0](https://github.com/coltoneshaw/homedashboard/commit/2630af0208d00b68f57515f53055806d4708b483))
* theme editor as a page with a live preview ([#1304](https://github.com/coltoneshaw/homedashboard/issues/1304)) ([342e0b0](https://github.com/coltoneshaw/homedashboard/commit/342e0b03366499f57d7b70d9fd68dab1c7c8eda7))
* try a theme on this screen only ([#1309](https://github.com/coltoneshaw/homedashboard/issues/1309)) ([da93253](https://github.com/coltoneshaw/homedashboard/commit/da932531b9c76c8bca24575932617478ca817f74))
* turn notices on and off on a phone ([#1311](https://github.com/coltoneshaw/homedashboard/issues/1311)) ([105b62d](https://github.com/coltoneshaw/homedashboard/commit/105b62d70d2f8fb1a09efb83f764dba6e50dc478))


### Fixes

* a phone page keeps its place when Arrange starts ([#1301](https://github.com/coltoneshaw/homedashboard/issues/1301)) ([5fd120e](https://github.com/coltoneshaw/homedashboard/commit/5fd120edf104da1bd45fa3841ca0758c6eb16cab)), refs [#6](https://github.com/coltoneshaw/homedashboard/issues/6)
* a PIN of any length typed to be checked is one guess like any other ([#1291](https://github.com/coltoneshaw/homedashboard/issues/1291)) ([ae3b738](https://github.com/coltoneshaw/homedashboard/commit/ae3b73815f1489dc1e05cbeab8a350e327043dd7))
* a wholly skipped week shows the goal's own target, not 0 ([#1300](https://github.com/coltoneshaw/homedashboard/issues/1300)) ([4ccc475](https://github.com/coltoneshaw/homedashboard/commit/4ccc475e922cf859a27fe9ff71801f9962a105c3))
* fixed weekdays on a goal need the rhythm each, in the schema ([#1313](https://github.com/coltoneshaw/homedashboard/issues/1313)) ([ef0b05b](https://github.com/coltoneshaw/homedashboard/commit/ef0b05b7e6e226697889668b58e7e6968b24be62))
* keep quiet hours on in a seeded household ([#1337](https://github.com/coltoneshaw/homedashboard/issues/1337)) ([21ed567](https://github.com/coltoneshaw/homedashboard/commit/21ed56709cd614999477b538554c3d7c0d030a79))
* money tiles fit a short cell when the alert band takes room ([#1307](https://github.com/coltoneshaw/homedashboard/issues/1307)) ([b2104bd](https://github.com/coltoneshaw/homedashboard/commit/b2104bd3a5ab85a478a252d6da1e14e22e3a7ca7))
* phone page header keeps the way back beside the title ([#1308](https://github.com/coltoneshaw/homedashboard/issues/1308)) ([d77307d](https://github.com/coltoneshaw/homedashboard/commit/d77307d9c263c50bc5c0015632224298dd977dc3))
* refuse a board tile the screen could not draw ([#1334](https://github.com/coltoneshaw/homedashboard/issues/1334)) ([5897d29](https://github.com/coltoneshaw/homedashboard/commit/5897d29cef1feff343a580d1cb071ca26eb11e3a))
* show a failed write on the live card and count only work sets ([#1266](https://github.com/coltoneshaw/homedashboard/issues/1266)) ([4ceda4c](https://github.com/coltoneshaw/homedashboard/commit/4ceda4cc21ed6f26762ccd4dca515ad8f048eb07))
* tell the push topic when a module's settings change ([#1336](https://github.com/coltoneshaw/homedashboard/issues/1336)) ([24c00e8](https://github.com/coltoneshaw/homedashboard/commit/24c00e8e78c3c3cf568a052a92446507f984387e))
* the chores seed fills the week so far for the Sunday reset ([#1298](https://github.com/coltoneshaw/homedashboard/issues/1298)) ([803a726](https://github.com/coltoneshaw/homedashboard/commit/803a726134b41ac243cd32753dbd7f79e392e176))
* the four basic tiles grow with their tile; the note shows the lines that fit ([#1248](https://github.com/coltoneshaw/homedashboard/issues/1248)) ([69cce1c](https://github.com/coltoneshaw/homedashboard/commit/69cce1c2cea493148c99a98369aff0d0d0da57ba))
* the movies sync log counts the films Seerr did not give this run ([#1297](https://github.com/coltoneshaw/homedashboard/issues/1297)) ([6b826d4](https://github.com/coltoneshaw/homedashboard/commit/6b826d4c3f063ad0f81cf16d1280b2103d40799f))
* the phone header shows the short date by width, not by a measurement ([#1284](https://github.com/coltoneshaw/homedashboard/issues/1284)) ([a1616f6](https://github.com/coltoneshaw/homedashboard/commit/a1616f66454686b758c51ec595b06e2591f0eb9b))
* the reset page shows last week's chores on Monday ([#1317](https://github.com/coltoneshaw/homedashboard/issues/1317)) ([77699ea](https://github.com/coltoneshaw/homedashboard/commit/77699eadc7769c54559fe8804a07f3a077a17c08))
* the week to come on the reset lists next Monday to Sunday ([#1328](https://github.com/coltoneshaw/homedashboard/issues/1328)) ([fa3f276](https://github.com/coltoneshaw/homedashboard/commit/fa3f2765195864fe03a7d4ee364a59b61e56ee39))
* weather one cell shows the temperature, news rows name only their section ([#1329](https://github.com/coltoneshaw/homedashboard/issues/1329)) ([cd56f54](https://github.com/coltoneshaw/homedashboard/commit/cd56f54d0b72883d19f70731bbb859d88b61510c))


### Performance

* measure tile label fits in steps, not one reflow per tile ([#1239](https://github.com/coltoneshaw/homedashboard/issues/1239)) ([46c98c6](https://github.com/coltoneshaw/homedashboard/commit/46c98c60dc605fb96ce0bc0655929d60302288b8))


### Docs

* every module works like a plugin ([#1342](https://github.com/coltoneshaw/homedashboard/issues/1342)) ([d360e6b](https://github.com/coltoneshaw/homedashboard/commit/d360e6b6f19c28dd0f0713569072d360912a3269))
* freeze the goals build notes as history ([#1340](https://github.com/coltoneshaw/homedashboard/issues/1340)) ([a6f0680](https://github.com/coltoneshaw/homedashboard/commit/a6f0680454f4221383d6458229fe27ab4abe0419))
* size sheets for the clock, weather, news and stocks tiles ([#1325](https://github.com/coltoneshaw/homedashboard/issues/1325)) ([f7b65a5](https://github.com/coltoneshaw/homedashboard/commit/f7b65a5f4e0a088d047f8a4e74d3cd954189d9a0))
* state the wrong PIN rule as it is built ([#1296](https://github.com/coltoneshaw/homedashboard/issues/1296)) ([bdd694d](https://github.com/coltoneshaw/homedashboard/commit/bdd694de5f14186b53f3b093b238fda5d7decccf))

## [0.14.0](https://github.com/coltoneshaw/homedashboard/compare/v0.13.0...v0.14.0) (2026-12-26)


### Features

* a calendar kept here raises the leave alert ([#1212](https://github.com/coltoneshaw/homedashboard/issues/1212)) ([2bd0786](https://github.com/coltoneshaw/homedashboard/commit/2bd0786aa169e95e9cfe35b644f3de90aed68eb3))
* a dismissed notice stays down until its source clears it ([#1198](https://github.com/coltoneshaw/homedashboard/issues/1198)) ([5c2fd21](https://github.com/coltoneshaw/homedashboard/commit/5c2fd21a415e06870ad2e8fea85417273aef8779))
* a parent asks Seerr again for a film it could not get ([#1206](https://github.com/coltoneshaw/homedashboard/issues/1206)) ([d3a47d3](https://github.com/coltoneshaw/homedashboard/commit/d3a47d33413dd3b5be00cf9559ff744bcb5d5753))
* add a set from the lift screen ([#1199](https://github.com/coltoneshaw/homedashboard/issues/1199)) ([dae4c44](https://github.com/coltoneshaw/homedashboard/commit/dae4c44931236b06006cc316930ece3d22a94df1))
* add a set to a lift going on ([#1168](https://github.com/coltoneshaw/homedashboard/issues/1168)) ([8c21677](https://github.com/coltoneshaw/homedashboard/commit/8c216779af7c29bb1b1e4b3a78c3238095721423))
* add a to-do from the dock and from each person's tile ([#1211](https://github.com/coltoneshaw/homedashboard/issues/1211)) ([e668786](https://github.com/coltoneshaw/homedashboard/commit/e668786b1a027a12f634110f82777be0c35dc34c))
* add an exercise to a live session ([#1264](https://github.com/coltoneshaw/homedashboard/issues/1264)) ([fc96040](https://github.com/coltoneshaw/homedashboard/commit/fc96040d0511f573922b2f19254001115cd1305d))
* goal entries say canVoid from the void rule ([#1193](https://github.com/coltoneshaw/homedashboard/issues/1193)) ([7951e23](https://github.com/coltoneshaw/homedashboard/commit/7951e231f408624ba332e58f97ba0ff1c172ebc5)), refs [#1185](https://github.com/coltoneshaw/homedashboard/issues/1185)
* ListRow can keep its name at body size on a phone ([#1200](https://github.com/coltoneshaw/homedashboard/issues/1200)) ([8e7085a](https://github.com/coltoneshaw/homedashboard/commit/8e7085a9d496d21656db112b3ca806260b30f0c4))
* move and remove an exercise in a live session ([#1265](https://github.com/coltoneshaw/homedashboard/issues/1265)) ([48cf89f](https://github.com/coltoneshaw/homedashboard/commit/48cf89f5970121b31f0b4491cb2383c70704819f))
* next and coming lifts say how many warmups the session gets ([#1252](https://github.com/coltoneshaw/homedashboard/issues/1252)) ([48c97d1](https://github.com/coltoneshaw/homedashboard/commit/48c97d137b32c9fc6d5e47b688fc0778048e4935))
* PeoplePicker, the shared faces of a form people field ([#1227](https://github.com/coltoneshaw/homedashboard/issues/1227)) ([2637a23](https://github.com/coltoneshaw/homedashboard/commit/2637a232f231c124e66d97e4273e163a486ed0be))
* remove a set in a live session ([#1263](https://github.com/coltoneshaw/homedashboard/issues/1263)) ([3816512](https://github.com/coltoneshaw/homedashboard/commit/38165121911ec7fc1fdab02494e3b71cf9dc7fb6))
* seed --reset names the database it empties ([#1236](https://github.com/coltoneshaw/homedashboard/issues/1236)) ([376ec9a](https://github.com/coltoneshaw/homedashboard/commit/376ec9a4de4405157c57a841dc8beb0a79c40a0f))
* seed a custom theme and a second made board ([#1219](https://github.com/coltoneshaw/homedashboard/issues/1219)) ([6a48cf6](https://github.com/coltoneshaw/homedashboard/commit/6a48cf654b87201fa2a06cf004811a496dd15d2b))
* show the warmup count on the planned lift ([#1262](https://github.com/coltoneshaw/homedashboard/issues/1262)) ([6854627](https://github.com/coltoneshaw/homedashboard/commit/68546272bac7d9f0e47e690509eb77bfc571d292))
* start a lift from the Lift page, prefilled ([#1253](https://github.com/coltoneshaw/homedashboard/issues/1253)) ([2341043](https://github.com/coltoneshaw/homedashboard/commit/23410432179613697eab1dc95a7379ebf6bf777a))
* the Chores seed gives five weeks of done jobs ([#1214](https://github.com/coltoneshaw/homedashboard/issues/1214)) ([eb37af4](https://github.com/coltoneshaw/homedashboard/commit/eb37af4437e9084ae1061e562017b4565b784d19))
* the fitness seed fills six weeks of lifts and every table ([#1207](https://github.com/coltoneshaw/homedashboard/issues/1207)) ([2c60a6b](https://github.com/coltoneshaw/homedashboard/commit/2c60a6b07857495c216e758c05bcc2fd59698e9b))
* the lift session screen ([#1184](https://github.com/coltoneshaw/homedashboard/issues/1184)) ([a765303](https://github.com/coltoneshaw/homedashboard/commit/a7653034148d2367bedca9074ad6325490f6d434))
* the Meals seed leaves recipes and the plan to a live Mealie ([#1228](https://github.com/coltoneshaw/homedashboard/issues/1228)) ([907a4c3](https://github.com/coltoneshaw/homedashboard/commit/907a4c395fa3fd1b311522bc8dfc5ae36fefb870))
* the seed fills every Goals and Rewards table ([#1210](https://github.com/coltoneshaw/homedashboard/issues/1210)) ([115651b](https://github.com/coltoneshaw/homedashboard/commit/115651bdf58968ffb4471d26e60d399e79d3c689))
* the seed fills every Money table ([#1204](https://github.com/coltoneshaw/homedashboard/issues/1204)) ([6346077](https://github.com/coltoneshaw/homedashboard/commit/63460772e8b88bf6f5950ffb1cef6a30b40d466d))
* the seed fills notices, seen marks and movie asks ([#1222](https://github.com/coltoneshaw/homedashboard/issues/1222)) ([323cdae](https://github.com/coltoneshaw/homedashboard/commit/323cdaeda7f1c89b7c7ddbe231a0c2c85ca06e2d))
* the Seerr sync keeps posters so Movies opens with them ([#1226](https://github.com/coltoneshaw/homedashboard/issues/1226)) ([e1ecda4](https://github.com/coltoneshaw/homedashboard/commit/e1ecda4d664682e484ede96da2efeb402ae8ef63))
* try again on a failed film and dismiss its notice ([#1221](https://github.com/coltoneshaw/homedashboard/issues/1221)) ([31879ba](https://github.com/coltoneshaw/homedashboard/commit/31879baf99afa1f7514c83f4297b4127178e56f1))
* who asked for a film is a family member only ([#1232](https://github.com/coltoneshaw/homedashboard/issues/1232)) ([6ba98fb](https://github.com/coltoneshaw/homedashboard/commit/6ba98fb9fd1609a00808092224a258cd38a7e369))


### Fixes

* a child's stars tile fits its others on one row ([#1247](https://github.com/coltoneshaw/homedashboard/issues/1247)) ([742dfff](https://github.com/coltoneshaw/homedashboard/commit/742dfffee5e3240c19fafabf3388123f8f0d6971))
* a film's title is said once on its poster, and a requester's name starts with a capital ([#1173](https://github.com/coltoneshaw/homedashboard/issues/1173)) ([292ac3b](https://github.com/coltoneshaw/homedashboard/commit/292ac3b696c9360813a794886dd920a69219751b))
* a logged goal entry can be undone from the reopened sheet ([#1185](https://github.com/coltoneshaw/homedashboard/issues/1185)) ([9d3fe57](https://github.com/coltoneshaw/homedashboard/commit/9d3fe5725014e152d37f28837af2da76d66603ea))
* a page title keeps its room on a phone with someone signed in ([#1183](https://github.com/coltoneshaw/homedashboard/issues/1183)) ([06e9b9c](https://github.com/coltoneshaw/homedashboard/commit/06e9b9c8506fee434fe45a2aa669ac3d6331bb2b))
* a short wide poster room shows its films with the words beside ([#1244](https://github.com/coltoneshaw/homedashboard/issues/1244)) ([38355d1](https://github.com/coltoneshaw/homedashboard/commit/38355d1dfe72382565ef5a42bddc7e26516a271a))
* Admin Fitness and Needs a PIN open with a section header ([#1179](https://github.com/coltoneshaw/homedashboard/issues/1179)) ([9c8e907](https://github.com/coltoneshaw/homedashboard/commit/9c8e9077e146f354c1c38448189bf047acbf0b99))
* Admin's sections fit the laptop without a cut card ([#1250](https://github.com/coltoneshaw/homedashboard/issues/1250)) ([11a376d](https://github.com/coltoneshaw/homedashboard/commit/11a376de6cdaa693890bd8cb94dceb85423d1e25))
* an empty header box leaves the row, so the phone keeps its date ([#1237](https://github.com/coltoneshaw/homedashboard/issues/1237)) ([5dbf66c](https://github.com/coltoneshaw/homedashboard/commit/5dbf66cd668a07b1645feee30895d54885ea3170))
* Chores, Kitchen and Meals tiles fit their rows ([#1249](https://github.com/coltoneshaw/homedashboard/issues/1249)) ([602e586](https://github.com/coltoneshaw/homedashboard/commit/602e58697d533d65ec0973781840f4175405d68f))
* Everyone's day shows Later when hours are cut; Add event links to Admin, Calendar ([#1175](https://github.com/coltoneshaw/homedashboard/issues/1175)) ([521adfc](https://github.com/coltoneshaw/homedashboard/commit/521adfc12a53ba455d79054580fbbc12b8a68951))
* House tiles fit the wall sizes ([#1261](https://github.com/coltoneshaw/homedashboard/issues/1261)) ([438e43d](https://github.com/coltoneshaw/homedashboard/commit/438e43d1d15c85d4a9d529bef4cbe8d502a6f496))
* lists fit the room on a board drawn at a scale ([#1172](https://github.com/coltoneshaw/homedashboard/issues/1172)) ([4dea6c5](https://github.com/coltoneshaw/homedashboard/commit/4dea6c5ded6cc41766d36315e9747583809304bc))
* Movies posters fill a wall tile and one film reads as one film ([#1256](https://github.com/coltoneshaw/homedashboard/issues/1256)) ([913bfae](https://github.com/coltoneshaw/homedashboard/commit/913bfaedfdc207a89edf2d80ea8c6d25a983c455))
* Movies shelf titles that clamp open whole on tap ([#1208](https://github.com/coltoneshaw/homedashboard/issues/1208)) ([8d61371](https://github.com/coltoneshaw/homedashboard/commit/8d613714ac4fb8808a6153df5163cbd20268f385))
* poster shelves spread to both edges ([#1218](https://github.com/coltoneshaw/homedashboard/issues/1218)) ([11eefbb](https://github.com/coltoneshaw/homedashboard/commit/11eefbb4472b024c9b46dd2dcb243a628818f5ac))
* sample cameras show a drawn scene each ([#1220](https://github.com/coltoneshaw/homedashboard/issues/1220)) ([124d624](https://github.com/coltoneshaw/homedashboard/commit/124d624a792198ecd94ef69b9ab935adcfc3ecf2))
* the header measures again once fonts load and when its words change ([#1224](https://github.com/coltoneshaw/homedashboard/issues/1224)) ([89cf3fb](https://github.com/coltoneshaw/homedashboard/commit/89cf3fbfcc97abd18a970425a2dffe79e91d1da8))
* the lift chart keeps only the next weight when it is narrow ([#1246](https://github.com/coltoneshaw/homedashboard/issues/1246)) ([68180c4](https://github.com/coltoneshaw/homedashboard/commit/68180c47f3cf509370be8f3a4cdc8097eb5d779c))
* the lift tile's line fits a short trend box at the wall ([#1233](https://github.com/coltoneshaw/homedashboard/issues/1233)) ([31e9c02](https://github.com/coltoneshaw/homedashboard/commit/31e9c0212e8c8181ddd4abfd1e0c1588ff1d4fee))
* the mock's all stand-in forwards the camera picture ([#1201](https://github.com/coltoneshaw/homedashboard/issues/1201)) ([0e1eebe](https://github.com/coltoneshaw/homedashboard/commit/0e1eebe006659625aae3193a55276e52f912c845))
* the Movies failed notice opens the film and says it could not be got ([#1196](https://github.com/coltoneshaw/homedashboard/issues/1196)) ([e46f459](https://github.com/coltoneshaw/homedashboard/commit/e46f4595ae17ee00d798975684ae633dfdc487fa))
* the name in Where the money went fits on the phone ([#1178](https://github.com/coltoneshaw/homedashboard/issues/1178)) ([79c06ab](https://github.com/coltoneshaw/homedashboard/commit/79c06ab0422fdbb3b610059e8b8130d60c2673dc))
* the now line starts at the lanes, not through the hour labels ([#1245](https://github.com/coltoneshaw/homedashboard/issues/1245)) ([e9a69e4](https://github.com/coltoneshaw/homedashboard/commit/e9a69e4f6e41a430a44509315ab39b4dbff9f428))
* the phone header always shows the short date; the long form needs half a rem to spare ([#1255](https://github.com/coltoneshaw/homedashboard/issues/1255)) ([5205122](https://github.com/coltoneshaw/homedashboard/commit/52051222f0648a7a0440d2069410b35d2d51b600))
* the port 80 redirect names the published https port ([#1182](https://github.com/coltoneshaw/homedashboard/issues/1182)) ([467ee22](https://github.com/coltoneshaw/homedashboard/commit/467ee2265d0177653d30d440f250e29841281aa7))
* the seeded Kitchen board draws its tiles ([#1169](https://github.com/coltoneshaw/homedashboard/issues/1169)) ([d63c24a](https://github.com/coltoneshaw/homedashboard/commit/d63c24aea0d5fbcc8ae5437f9b45b7716d1caac5))
* the sound chip draws nothing while sound is on ([#1194](https://github.com/coltoneshaw/homedashboard/issues/1194)) ([a3ba985](https://github.com/coltoneshaw/homedashboard/commit/a3ba98583b8fd5c3d65509e8228f7c726839a712))
* the sound pill is a small speaker icon in the top bar ([#1251](https://github.com/coltoneshaw/homedashboard/issues/1251)) ([e3c290b](https://github.com/coltoneshaw/homedashboard/commit/e3c290b2a3291bd11b4fd90ada75f1dd887ba1df))
* Today's to-do lists are held ahead and drawn at once ([#1197](https://github.com/coltoneshaw/homedashboard/issues/1197)) ([d326b44](https://github.com/coltoneshaw/homedashboard/commit/d326b44c191ef36d7093ade1639d64b86ebb90ed))
* Tomorrow's plan shows only the rows its tile has room for ([#1223](https://github.com/coltoneshaw/homedashboard/issues/1223)) ([45f6633](https://github.com/coltoneshaw/homedashboard/commit/45f6633b964be889ad87e5c64abd7e47dc2fc5c7))
* workout set words wrap inside the row; SectionHeader and nameWraps docs ([#1229](https://github.com/coltoneshaw/homedashboard/issues/1229)) ([7b74169](https://github.com/coltoneshaw/homedashboard/commit/7b74169f40b66c8b2704c68e27d9883cb77243c5))


### Docs

* House and Movies size sheets ([#1254](https://github.com/coltoneshaw/homedashboard/issues/1254)) ([8ed5f8d](https://github.com/coltoneshaw/homedashboard/commit/8ed5f8d0ce0884ed29a102f839d28e0ce445ba73))
* seed rules say what differs per run; seed test wording ([#1238](https://github.com/coltoneshaw/homedashboard/issues/1238)) ([bb6a6b7](https://github.com/coltoneshaw/homedashboard/commit/bb6a6b7422d0d90c7ea1deae681a3146659ec745))

## [0.13.0](https://github.com/coltoneshaw/homedashboard/compare/v0.12.0...v0.13.0) (2026-12-26)


### Features

* a form figure with no label draws its words alone on one line ([#1033](https://github.com/coltoneshaw/homedashboard/issues/1033)) ([480a028](https://github.com/coltoneshaw/homedashboard/commit/480a028e3c06f4015eba66523191ce02e6c705e4))
* a hear Compose profile for Talk's hearing ([#1120](https://github.com/coltoneshaw/homedashboard/issues/1120)) ([1ae48cd](https://github.com/coltoneshaw/homedashboard/commit/1ae48cdfb1b65aa9254907481c653380ea69bb47))
* a lift says its unit, what it is done with, and the plates on each side of a barbell ([#1031](https://github.com/coltoneshaw/homedashboard/issues/1031)) ([597d04e](https://github.com/coltoneshaw/homedashboard/commit/597d04e222c48c0d14487a247f2d4692279af715))
* a live lift session on the server ([#1135](https://github.com/coltoneshaw/homedashboard/issues/1135)) ([4f4b618](https://github.com/coltoneshaw/homedashboard/commit/4f4b618fd3b67bbd6fe2d24235bdfeabce74fa87))
* a parent's Waiting sheet lists what waits ([#1114](https://github.com/coltoneshaw/homedashboard/issues/1114)) ([fef6d51](https://github.com/coltoneshaw/homedashboard/commit/fef6d51437b938fc1e4c8b036315099699eb14d6))
* a session from a regular is prefilled with a warmup ramp ([#1142](https://github.com/coltoneshaw/homedashboard/issues/1142)) ([204063d](https://github.com/coltoneshaw/homedashboard/commit/204063d59cbbc26ce820ecac7e80aee25bd9a6fd))
* Accounts tile with the net figure and a bar ([#1094](https://github.com/coltoneshaw/homedashboard/issues/1094)) ([fbdcf61](https://github.com/coltoneshaw/homedashboard/commit/fbdcf6182e3f230850a7678689462e74bda2f0f2))
* Admin says Talk needs https on a screen that is not secure ([#1161](https://github.com/coltoneshaw/homedashboard/issues/1161)) ([b674ad0](https://github.com/coltoneshaw/homedashboard/commit/b674ad0ff51686957eb7b688e3a77a0bb27815d3))
* calendar events carry startLabel; Talk's About says Say ([#1148](https://github.com/coltoneshaw/homedashboard/issues/1148)) ([2a6f0be](https://github.com/coltoneshaw/homedashboard/commit/2a6f0be7cadedb10bf6a325cb1614246b56ce071))
* Edit goal changes a goal's target, and says when it counts from ([#1021](https://github.com/coltoneshaw/homedashboard/issues/1021)) ([82c1a40](https://github.com/coltoneshaw/homedashboard/commit/82c1a40e3241430626a851edbd2f301864bb16c1))
* every outline on the wall is one pixel ([#1101](https://github.com/coltoneshaw/homedashboard/issues/1101)) ([a03e380](https://github.com/coltoneshaw/homedashboard/commit/a03e3806fa994b40e592bb6733d5a453210ea346))
* GET /money/accounts sends each reader the open accounts they may see ([#1045](https://github.com/coltoneshaw/homedashboard/issues/1045)) ([ae2985f](https://github.com/coltoneshaw/homedashboard/commit/ae2985f349b2bc2a79f367f28a310e6bd2792ca5))
* https for Compose with a Caddy front door and the kiosk note ([#1160](https://github.com/coltoneshaw/homedashboard/issues/1160)) ([35b4182](https://github.com/coltoneshaw/homedashboard/commit/35b4182ed7d41965e754ec9f76689e09f646e813))
* kid page chores tiles fill their space ([#1095](https://github.com/coltoneshaw/homedashboard/issues/1095)) ([4616fb8](https://github.com/coltoneshaw/homedashboard/commit/4616fb8844a9c49ecb893122721904b16edc94d9))
* Meals starts with the week and the lists on one page; an empty day or dinner shows a dome with a ? of steam ([#1086](https://github.com/coltoneshaw/homedashboard/issues/1086)) ([1094487](https://github.com/coltoneshaw/homedashboard/commit/1094487cf659ff58272c4245b279b3b144be890d))
* Money in and out draws each month as in and out side by side ([#1019](https://github.com/coltoneshaw/homedashboard/issues/1019)) ([c9a3fce](https://github.com/coltoneshaw/homedashboard/commit/c9a3fce1dad4f7362bb9595f04385293a680982a))
* monthly check-in screen ([#1150](https://github.com/coltoneshaw/homedashboard/issues/1150)) ([b891d2f](https://github.com/coltoneshaw/homedashboard/commit/b891d2f58516a4e81934ff953c6d5e26b3cec96c))
* monthly check-in, server half ([#1127](https://github.com/coltoneshaw/homedashboard/issues/1127)) ([d481c65](https://github.com/coltoneshaw/homedashboard/commit/d481c655ac1c27629bca5acee84b3e8943981eb2))
* Movies starts as one page on a wall, search is a row, and shelf cards share the width ([#1071](https://github.com/coltoneshaw/homedashboard/issues/1071)) ([e86d9eb](https://github.com/coltoneshaw/homedashboard/commit/e86d9eb7be952d80a2f2b75175a90763d8041f12))
* POST /voice/listen answers only the words ([#1159](https://github.com/coltoneshaw/homedashboard/issues/1159)) ([69a1e65](https://github.com/coltoneshaw/homedashboard/commit/69a1e654c64a826a04a22de7ac706e65e58252f5))
* Read to me stays on across pages; goal titles, notices and Leave times are readable ([#1082](https://github.com/coltoneshaw/homedashboard/issues/1082)) ([d9ee612](https://github.com/coltoneshaw/homedashboard/commit/d9ee61225a1eb2b5bbded133c6639d07a7c486ec))
* Talk guesses a misheard name from the family by sound ([#1125](https://github.com/coltoneshaw/homedashboard/issues/1125)) ([bc85baf](https://github.com/coltoneshaw/homedashboard/commit/bc85baf4bafcecd1fe29b93f0faafc716fa2f584))
* Talk hears the microphone through POST /voice/listen ([#1100](https://github.com/coltoneshaw/homedashboard/issues/1100)) ([d8d4fd8](https://github.com/coltoneshaw/homedashboard/commit/d8d4fd86430d651815a01ceaac2f0f1986680a31))
* Talk is on until a parent switches it off ([#1013](https://github.com/coltoneshaw/homedashboard/issues/1013)) ([2a2ad41](https://github.com/coltoneshaw/homedashboard/commit/2a2ad4116f5f6140c0881e57dd0617638199f01c))
* Talk listens to one sentence and asks before it adds anything ([#1116](https://github.com/coltoneshaw/homedashboard/issues/1116)) ([651048d](https://github.com/coltoneshaw/homedashboard/commit/651048d19e959d7a771f43ddbc7151c9c58d65da))
* Talk reads a sentence with the in-house reader ([#1134](https://github.com/coltoneshaw/homedashboard/issues/1134)) ([9e78da5](https://github.com/coltoneshaw/homedashboard/commit/9e78da53921f2e12387c5ffa78d81c1f62d20ae7))
* Talk shows the heard words, then asks the reader ([#1152](https://github.com/coltoneshaw/homedashboard/issues/1152)) ([6f41841](https://github.com/coltoneshaw/homedashboard/commit/6f4184197d3dcaed74bd7e7a96799a7e3be380f4))
* the bell lists raised notices and opens their sheet ([#1124](https://github.com/coltoneshaw/homedashboard/issues/1124)) ([01a32eb](https://github.com/coltoneshaw/homedashboard/commit/01a32eb0ac9b0e2fb02d4f66419197dd109eb25f))
* the bell opens a Coming up panel with how soon each thing starts ([#1096](https://github.com/coltoneshaw/homedashboard/issues/1096)) ([de49ff6](https://github.com/coltoneshaw/homedashboard/commit/de49ff679bd1ff0aa084d2f4a5df4157caf0b11d))
* the history of one exercise ([#1154](https://github.com/coltoneshaw/homedashboard/issues/1154)) ([01ed5f9](https://github.com/coltoneshaw/homedashboard/commit/01ed5f9f3ba975f215904ccfb28bba7bcb1f6d28))
* the lift tile draws the barbell with a number on every plate ([#1128](https://github.com/coltoneshaw/homedashboard/issues/1128)) ([9e6b8ed](https://github.com/coltoneshaw/homedashboard/commit/9e6b8edd9b603898f84a831bc390b50a3fe1dfe1))
* the lift tile shows today's load on a drawn bar and the last eight sessions; fitness writes the household's unit ([#1040](https://github.com/coltoneshaw/homedashboard/issues/1040)) ([8cc51e7](https://github.com/coltoneshaw/homedashboard/commit/8cc51e7e346bcc6776d5764f83ccf444b13edd81))
* the Meals week cards are read aloud in Read to me ([#1088](https://github.com/coltoneshaw/homedashboard/issues/1088)) ([d472029](https://github.com/coltoneshaw/homedashboard/commit/d472029c61ae8851690296c2e6d3e5b9e578a27a))
* the plates for a weight ([#1147](https://github.com/coltoneshaw/homedashboard/issues/1147)) ([80cec15](https://github.com/coltoneshaw/homedashboard/commit/80cec15244daa54c629d09331f20521aea72e40e))
* the read compose profile for Talk's reading ([#1137](https://github.com/coltoneshaw/homedashboard/issues/1137)) ([0615901](https://github.com/coltoneshaw/homedashboard/commit/06159015f7035a2a21026a47f696d97ec1c30c89))
* Up for grabs rows are read aloud in Read to me ([#1081](https://github.com/coltoneshaw/homedashboard/issues/1081)) ([46a41f7](https://github.com/coltoneshaw/homedashboard/commit/46a41f70def3a97cefb30f0260bc5f614269a5e5))
* waiting transactions go to a parent's bell as a notice ([#1109](https://github.com/coltoneshaw/homedashboard/issues/1109)) ([126a077](https://github.com/coltoneshaw/homedashboard/commit/126a077eb6f22d4ec72ab8a08c34c5e5f7587523))
* warmup sets on the server ([#1139](https://github.com/coltoneshaw/homedashboard/issues/1139)) ([99c4807](https://github.com/coltoneshaw/homedashboard/commit/99c4807978649b21be6586ed89c614e7f6faad52))


### Fixes

* +N more touch area stays under a control below a list, and long mark words drop at their own width ([#1056](https://github.com/coltoneshaw/homedashboard/issues/1056)) ([d07fd38](https://github.com/coltoneshaw/homedashboard/commit/d07fd38d5b754f01e23433ec0cbc341b9a7ca41e))
* a board's held tiles offer Try again after a long wait ([#1068](https://github.com/coltoneshaw/homedashboard/issues/1068)) ([eb8edcf](https://github.com/coltoneshaw/homedashboard/commit/eb8edcfbbcee5b42e5966cc713b958712281287b))
* a check-in note is cleaned of NUL and control characters ([#1131](https://github.com/coltoneshaw/homedashboard/issues/1131)) ([2d29492](https://github.com/coltoneshaw/homedashboard/commit/2d2949218e7b139713a460c4ffe5d6764c1f9558))
* a goal tile draws its progress before it gives up, and a checklist never shows a cut count line ([#1030](https://github.com/coltoneshaw/homedashboard/issues/1030)) ([ee56578](https://github.com/coltoneshaw/homedashboard/commit/ee56578e880c65e9d7219e5be2f4160b6b7eab74))
* a held board has one Try again, and the retry is a named hook ([#1069](https://github.com/coltoneshaw/homedashboard/issues/1069)) ([07aede7](https://github.com/coltoneshaw/homedashboard/commit/07aede73363ae3929a5a2dcf85ca19578d49481c))
* a list's more line takes only its lane's height, so a short tile shows a row ([#1032](https://github.com/coltoneshaw/homedashboard/issues/1032)) ([372cb89](https://github.com/coltoneshaw/homedashboard/commit/372cb89eafccb4a9d8c4f13661ae621eb566f659))
* a mark sizes its letter by its own box and drops it where the box is too small to read it ([#1011](https://github.com/coltoneshaw/homedashboard/issues/1011)) ([3d55859](https://github.com/coltoneshaw/homedashboard/commit/3d5585924bfbe8c7f80ab621106e6e349cb18d0e))
* a narrow tick row with a star or lock hides its detail line, so two rows fit a short tile ([#1054](https://github.com/coltoneshaw/homedashboard/issues/1054)) ([23051e1](https://github.com/coltoneshaw/homedashboard/commit/23051e150ca3747956f29f73c075c54db78bcdb6))
* a person tile draws its waiting frame, and the wall goes to Today once the photos cover the screen ([#1140](https://github.com/coltoneshaw/homedashboard/issues/1140)) ([13b612f](https://github.com/coltoneshaw/homedashboard/commit/13b612fe8cd2129d6998d7082b98c38e7a4ccae8))
* a person's own tile shows the jobs that fit ([#1153](https://github.com/coltoneshaw/homedashboard/issues/1153)) ([db20342](https://github.com/coltoneshaw/homedashboard/commit/db203427bd2dd6c7d99a563d47e349496eadd8af)), refs [#947](https://github.com/coltoneshaw/homedashboard/issues/947)
* a refused face sign-in says why ([#1067](https://github.com/coltoneshaw/homedashboard/issues/1067)) ([16c3ed8](https://github.com/coltoneshaw/homedashboard/commit/16c3ed85fbd8717256824f1bd19f140c6b34f3eb))
* a session refuses more than 400 sets with a sentence ([#1162](https://github.com/coltoneshaw/homedashboard/issues/1162)) ([a49b13b](https://github.com/coltoneshaw/homedashboard/commit/a49b13b035b63b6ac4838a24b32c64fde4ff3c6d))
* a short Up for grabs tile draws its jobs on one line before it leaves one out ([#1144](https://github.com/coltoneshaw/homedashboard/issues/1144)) ([6d2252e](https://github.com/coltoneshaw/homedashboard/commit/6d2252eed6d7150c8738a589a73177dfb1dcb5b1))
* Admin menu button and section links are touch size ([#1052](https://github.com/coltoneshaw/homedashboard/issues/1052)) ([ed3d909](https://github.com/coltoneshaw/homedashboard/commit/ed3d9090c48c2cdf388d695a8ff10c6791a5b1b7))
* calendar month cells show two lines at 1920 ([#1047](https://github.com/coltoneshaw/homedashboard/issues/1047)) ([#1055](https://github.com/coltoneshaw/homedashboard/issues/1055)) ([4256bf1](https://github.com/coltoneshaw/homedashboard/commit/4256bf1ca06bdf9d5ed63b2e0b42e1eb14a2d414))
* calendar month, What's next title, phone person header and To do gaps ([#1063](https://github.com/coltoneshaw/homedashboard/issues/1063)) ([9b811a1](https://github.com/coltoneshaw/homedashboard/commit/9b811a197599bf0f5f27c731b804f48ac091f954))
* calendar size walk fixes (phone title, month more line, day more line, month rows) ([#1037](https://github.com/coltoneshaw/homedashboard/issues/1037)) ([dfb6824](https://github.com/coltoneshaw/homedashboard/commit/dfb6824421ea2caec2f18f639650bb4aeb8c1b0d))
* Callout follows the touch size ([#1146](https://github.com/coltoneshaw/homedashboard/issues/1146)) ([21db2df](https://github.com/coltoneshaw/homedashboard/commit/21db2df63077ce55e4da08dd600460d16467326d))
* check-in opens at the first open step and the note field scrolls ([#1158](https://github.com/coltoneshaw/homedashboard/issues/1158)) ([9746f18](https://github.com/coltoneshaw/homedashboard/commit/9746f1803d259e707b38a71016de900ead7a4773))
* closing a PIN pad in Meals says nothing ([#1061](https://github.com/coltoneshaw/homedashboard/issues/1061)) ([94c14ad](https://github.com/coltoneshaw/homedashboard/commit/94c14ada0115d1482caddf0c914e0a49945a6482))
* every stand-in has a mock address under make mock (hear and Strava) ([#1110](https://github.com/coltoneshaw/homedashboard/issues/1110)) ([1f2b4db](https://github.com/coltoneshaw/homedashboard/commit/1f2b4db16fab6a86d83c9fbed1ab010a308ac920))
* Goals size walk: small goal tiles center their drawing, tile headers drop the hint in a narrow tile, Edit goal says Counts from on one line ([#1039](https://github.com/coltoneshaw/homedashboard/issues/1039)) ([4c5cf12](https://github.com/coltoneshaw/homedashboard/commit/4c5cf12b86ca645b0acaaa41bdab24f301efd0c5))
* Got it in the bell reaches the sound, and the bell count uses a design-system part ([#1102](https://github.com/coltoneshaw/homedashboard/issues/1102)) ([3e5e40e](https://github.com/coltoneshaw/homedashboard/commit/3e5e40ecf2c66b0b121cefcc1bf13685300905d0))
* hear and read in their own compose files, so a plain start makes one network ([#1170](https://github.com/coltoneshaw/homedashboard/issues/1170)) ([ccb843f](https://github.com/coltoneshaw/homedashboard/commit/ccb843f3c3def564601892d03949f860d0f4b25f))
* House tiles drop sizes that repeat a smaller one and fit narrow rows ([#1084](https://github.com/coltoneshaw/homedashboard/issues/1084)) ([e746690](https://github.com/coltoneshaw/homedashboard/commit/e7466906ba4775c790272afae11c2a124bf545bf))
* https in its own compose file, its subnet out of Docker's pools ([#1165](https://github.com/coltoneshaw/homedashboard/issues/1165)) ([d451820](https://github.com/coltoneshaw/homedashboard/commit/d4518202c8bb228f19fa61f41d1b39169a7ad800))
* idle leftovers on a slow wall, and Talk is a speech bubble ([#1026](https://github.com/coltoneshaw/homedashboard/issues/1026)) ([02b4dae](https://github.com/coltoneshaw/homedashboard/commit/02b4daed3c38c5572b11da59962056c8a245db55))
* jobs wait while the schema is not at this build's version ([#1167](https://github.com/coltoneshaw/homedashboard/issues/1167)) ([889f248](https://github.com/coltoneshaw/homedashboard/commit/889f248bde6be649348fdf5a11b704947f0fdf11))
* long mark words drop at their own width, and a +N line's touch area stops at the tile's edge ([#1062](https://github.com/coltoneshaw/homedashboard/issues/1062)) ([66f2812](https://github.com/coltoneshaw/homedashboard/commit/66f2812e5dc67b1957835e8db47f36551b15d133))
* Meals week tile shows the day cards that fit, then +N more ([#1132](https://github.com/coltoneshaw/homedashboard/issues/1132)) ([5f3dbf1](https://github.com/coltoneshaw/homedashboard/commit/5f3dbf134714ba501677bd279e290d72cf42fc18))
* Money in and out bars lose their outline, and the phone plot is taller ([#1087](https://github.com/coltoneshaw/homedashboard/issues/1087)) ([4b7294e](https://github.com/coltoneshaw/homedashboard/commit/4b7294e38842449ed0889522e898fef0dcafea0b))
* money in is green on every theme ([#1151](https://github.com/coltoneshaw/homedashboard/issues/1151)) ([b87d061](https://github.com/coltoneshaw/homedashboard/commit/b87d06143292925575277c9363ba96a22427fae5))
* More for parents button wraps instead of cutting at 1067x600 ([#1051](https://github.com/coltoneshaw/homedashboard/issues/1051)) ([8f9419a](https://github.com/coltoneshaw/homedashboard/commit/8f9419ab139b1c8a2864d3dbdbef4a3398914c8a))
* narrow tick rows and meal week rows stack the words above the action instead of squeezing ([#1014](https://github.com/coltoneshaw/homedashboard/issues/1014)) ([724d8b9](https://github.com/coltoneshaw/homedashboard/commit/724d8b9a9d2149fffccbe3b69d115b78489649f4))
* Talk starts off again, so Read to me is the one voice button ([#1078](https://github.com/coltoneshaw/homedashboard/issues/1078)) ([43ab072](https://github.com/coltoneshaw/homedashboard/commit/43ab072f32f1e87663fd45d487bf4e316eaa982b))
* the calendar's left-out events are a count on the person's face ([#1083](https://github.com/coltoneshaw/homedashboard/issues/1083)) ([4b2ab68](https://github.com/coltoneshaw/homedashboard/commit/4b2ab68fd8a932d26f88dd569ea1b184a993f6e7))
* the dark ground goes up at once when a sign-in runs out as the idle screen comes due ([#1060](https://github.com/coltoneshaw/homedashboard/issues/1060)) ([41d03ef](https://github.com/coltoneshaw/homedashboard/commit/41d03ef22e236c0af9ff34da9aea7eb3e38c2ffe))
* the kid page drops My day and gives To do the full middle column ([#1104](https://github.com/coltoneshaw/homedashboard/issues/1104)) ([ba71efd](https://github.com/coltoneshaw/homedashboard/commit/ba71efd08e5ffe0925dfc1e5c751e2772c7084a7))
* the layout report gives up on a page that never answers, and says which page it is on ([#1053](https://github.com/coltoneshaw/homedashboard/issues/1053)) ([364c020](https://github.com/coltoneshaw/homedashboard/commit/364c0200e515ca44571cf603c1ec3dbb57a3f379))
* the layout report stops on a page that never answers ([#1085](https://github.com/coltoneshaw/homedashboard/issues/1085)) ([0fb5e7a](https://github.com/coltoneshaw/homedashboard/commit/0fb5e7a2e4cb29f30138e97b4dba89116bcff482))
* the layout report treats later board pages as a note on a wall when the page dots are drawn ([#1038](https://github.com/coltoneshaw/homedashboard/issues/1038)) ([21c02ee](https://github.com/coltoneshaw/homedashboard/commit/21c02ee7116337806f4b99689555b2461378cac5))
* the log tile at a short window shows the latest workout and how many more ([#1105](https://github.com/coltoneshaw/homedashboard/issues/1105)) ([1f9b8fd](https://github.com/coltoneshaw/homedashboard/commit/1f9b8fde2d3485a92924fc2dcedb4f65edfcab56))
* the parts of one screen share one answer to who is here ([#1044](https://github.com/coltoneshaw/homedashboard/issues/1044)) ([656e868](https://github.com/coltoneshaw/homedashboard/commit/656e8688284513804d281f7cc0ff647f65dc723f))
* the photos wait until the wall is on Today before they lift ([#1066](https://github.com/coltoneshaw/homedashboard/issues/1066)) ([23f3a45](https://github.com/coltoneshaw/homedashboard/commit/23f3a4596622ad92ad79ec86730c38c7356f8f5b))
* the Waiting sheet draws a readable list and refuses a reader who may not see it ([#1118](https://github.com/coltoneshaw/homedashboard/issues/1118)) ([0dd9e88](https://github.com/coltoneshaw/homedashboard/commit/0dd9e88a729d202df36394a759cef87faaefa325))
* the week's dinners fill the rows their tile is given ([#1089](https://github.com/coltoneshaw/homedashboard/issues/1089)) ([f04aa0b](https://github.com/coltoneshaw/homedashboard/commit/f04aa0b13ac468192b1ee780d51c82049887b068))
* This week keeps an event and its more line in a short day ([#1122](https://github.com/coltoneshaw/homedashboard/issues/1122)) ([5ff4777](https://github.com/coltoneshaw/homedashboard/commit/5ff47775e92cee28a1de868e04d02097cf008c32))
* Today's person tiles and Up for grabs no longer read as cut ([#1108](https://github.com/coltoneshaw/homedashboard/issues/1108)) ([7c48224](https://github.com/coltoneshaw/homedashboard/commit/7c482242b7ac497d10a3567a95fdb1bcb15efc22))
* Visibility pencil and chevron are touch size ([#874](https://github.com/coltoneshaw/homedashboard/issues/874)) ([#1050](https://github.com/coltoneshaw/homedashboard/issues/1050)) ([12bd390](https://github.com/coltoneshaw/homedashboard/commit/12bd39099149a951db2847527f6847d9bde96a07))
* Wash the car keeps its words in a narrow row; Dinner tonight closes its gaps last ([#1123](https://github.com/coltoneshaw/homedashboard/issues/1123)) ([7caf147](https://github.com/coltoneshaw/homedashboard/commit/7caf147dcb050b4de416f7ca0e6181a0c1f65656))


### Docs

* onboarding page, install to a working wall ([#1042](https://github.com/coltoneshaw/homedashboard/issues/1042)) ([381e239](https://github.com/coltoneshaw/homedashboard/commit/381e23972983946cedde53ed2846183dfe025387))
* the way back when a release goes wrong, rehearsed on a scratch copy ([#1029](https://github.com/coltoneshaw/homedashboard/issues/1029)) ([51348c9](https://github.com/coltoneshaw/homedashboard/commit/51348c93b67ce479daf4f1a570177646988fd7d9))

## [0.12.0](https://github.com/coltoneshaw/homedashboard/compare/v0.11.0...v0.12.0) (2026-12-25)


### Features

* a fitted board fills a page before the next, and the grid finds each tile by its own place ([#824](https://github.com/coltoneshaw/homedashboard/issues/824)) ([df21fcc](https://github.com/coltoneshaw/homedashboard/commit/df21fccce8a62e56965f1577d1950be312e149e6))
* a goal series is a row that holds its container, and split series are joined ([#770](https://github.com/coltoneshaw/homedashboard/issues/770)) ([ff4035d](https://github.com/coltoneshaw/homedashboard/commit/ff4035da9acb31c60269d3b4f57a9ce357a81b5a))
* a goal type that reads an outside system is offered only while that is connected ([#891](https://github.com/coltoneshaw/homedashboard/issues/891)) ([0f79fc6](https://github.com/coltoneshaw/homedashboard/commit/0f79fc6f867ecfc08c5cfdcb7a1bccdbae135a60))
* a list in a tile draws its rows denser before it leaves one out ([#923](https://github.com/coltoneshaw/homedashboard/issues/923)) ([811c4be](https://github.com/coltoneshaw/homedashboard/commit/811c4be6fd07a223ac4e3159f1ee436ea2610289))
* a notice for named people shows their faces ([#825](https://github.com/coltoneshaw/homedashboard/issues/825)) ([7642ea1](https://github.com/coltoneshaw/homedashboard/commit/7642ea16355242a00826f637c1266aa249026ea6))
* a parent can make a goal from a parents-only type; nobody else sees it ([#872](https://github.com/coltoneshaw/homedashboard/issues/872)) ([c82877b](https://github.com/coltoneshaw/homedashboard/commit/c82877b0750369083143d44375810bce9e59ebfc))
* a parent picks again and keeps logging by hand on a goal that follows another module ([#841](https://github.com/coltoneshaw/homedashboard/issues/841)) ([d69a548](https://github.com/coltoneshaw/homedashboard/commit/d69a5489f45db1f9183c98d4a7fe13b0e467d699))
* a parent picks again and logs by hand on a goal that follows another screen ([#913](https://github.com/coltoneshaw/homedashboard/issues/913)) ([3aa36b3](https://github.com/coltoneshaw/homedashboard/commit/3aa36b31c4fef39614d068f87a5c0f53793f0ada))
* a saved size its widget no longer offers is drawn at the nearest offered size ([#972](https://github.com/coltoneshaw/homedashboard/issues/972)) ([67afc9e](https://github.com/coltoneshaw/homedashboard/commit/67afc9e1d6c6925d414b854b08a66328a07271a8))
* a sync runs once across copies, and the day change is said once ([#809](https://github.com/coltoneshaw/homedashboard/issues/809)) ([9de4a43](https://github.com/coltoneshaw/homedashboard/commit/9de4a438ee28ef5e793b5d9bf4e61f7346c0e6db))
* a taken color, person name or screen name is refused with its own problem type ([#865](https://github.com/coltoneshaw/homedashboard/issues/865)) ([8df5a90](https://github.com/coltoneshaw/homedashboard/commit/8df5a902c70f76c58ad657a3dadea5951bbe1863))
* a target or a rhythm that changes is judged from the next window, and what it replaced is kept ([#986](https://github.com/coltoneshaw/homedashboard/issues/986)) ([e0d7bf5](https://github.com/coltoneshaw/homedashboard/commit/e0d7bf512c1b4abb73470844eefdfafa9a313e18))
* a tile links and a page goes back only to a page the reader may open; pages wait for the server's list; Page not found is a page of the wall ([#777](https://github.com/coltoneshaw/homedashboard/issues/777)) ([408f745](https://github.com/coltoneshaw/homedashboard/commit/408f7459f58d739855697685eac04a0fb11e1a59))
* a to-do removed, a goal made for someone, a film asked for and a notice cleared are in the person's log ([#914](https://github.com/coltoneshaw/homedashboard/issues/914)) ([dcab81e](https://github.com/coltoneshaw/homedashboard/commit/dcab81effdf82bdf3fa151fe168423d1a550b54d))
* a widget may ask for a family tile drawn light with the family's dot ([#936](https://github.com/coltoneshaw/homedashboard/issues/936)) ([315b4b8](https://github.com/coltoneshaw/homedashboard/commit/315b4b836dbfff149b05a55f9d9c84d6d7a86a7a))
* Add goal starts from a template a module declares ([#898](https://github.com/coltoneshaw/homedashboard/issues/898)) ([9314289](https://github.com/coltoneshaw/homedashboard/commit/9314289d77b0152d622d7592f0fe80df983237f8))
* Add goal takes a type a module offers ([#803](https://github.com/coltoneshaw/homedashboard/issues/803)) ([1c66e46](https://github.com/coltoneshaw/homedashboard/commit/1c66e46b4c607ceb8a516020f35a5ae155c1bef0))
* Admin, House marks which things ask for a parent's PIN ([#816](https://github.com/coltoneshaw/homedashboard/issues/816)) ([8cb71eb](https://github.com/coltoneshaw/homedashboard/commit/8cb71eb8ba18601932fdd7b5f0212c7bcfdb0aa9))
* an API refusal names the field a validation error is about and keeps its bare sentence ([#871](https://github.com/coltoneshaw/homedashboard/issues/871)) ([ad0a867](https://github.com/coltoneshaw/homedashboard/commit/ad0a86719d56600f3e3c50fd8291e02138b10cad))
* an integration change is told on every copy over the bus, so each copy's House drops its kept pictures ([#845](https://github.com/coltoneshaw/homedashboard/issues/845)) ([ffff6a3](https://github.com/coltoneshaw/homedashboard/commit/ffff6a398e8a2064819ccc03e65473bf2955174f))
* arranging a board is a corner pill and quiet controls on the picked tile ([#859](https://github.com/coltoneshaw/homedashboard/issues/859)) ([39ce783](https://github.com/coltoneshaw/homedashboard/commit/39ce783bcfb46cbabda5cccd00be3d4dac82c846))
* Everyone's day says what is out of sight with Earlier and Later strips ([#911](https://github.com/coltoneshaw/homedashboard/issues/911)) ([93e18a4](https://github.com/coltoneshaw/homedashboard/commit/93e18a4f01dc9146dd0c3fa2fd71099c90edbb5d))
* first-time setup steps: household, you, family, this screen, done, and finish setting up ([#890](https://github.com/coltoneshaw/homedashboard/issues/890)) ([aeedf1a](https://github.com/coltoneshaw/homedashboard/commit/aeedf1aa7601ab8c599d1013715e553e12b2192e))
* first-time setup takes the household name, and onboarding has a step a parent moves ([#855](https://github.com/coltoneshaw/homedashboard/issues/855)) ([d38e952](https://github.com/coltoneshaw/homedashboard/commit/d38e95292dc5085f77b6d7c12d1d9d6427066102))
* Fitness Add lift, Add run and Other, filled from the next session ([#908](https://github.com/coltoneshaw/homedashboard/issues/908)) ([f085f9e](https://github.com/coltoneshaw/homedashboard/commit/f085f9e30deb757132270901df2b50ef4ec74233))
* Fitness for the wall or a kid is one wide tile that says it is for the parents ([#950](https://github.com/coltoneshaw/homedashboard/issues/950)) ([293aed9](https://github.com/coltoneshaw/homedashboard/commit/293aed9f5c5d4b6a5e98e086ec1581e65c3aca00))
* Fitness Lifts tile: each lift's last weight, best and day, in the gallery ([#802](https://github.com/coltoneshaw/homedashboard/issues/802)) ([408f745](https://github.com/coltoneshaw/homedashboard/commit/408f7459f58d739855697685eac04a0fb11e1a59))
* Fitness Next and One lift tiles ([#870](https://github.com/coltoneshaw/homedashboard/issues/870)) ([0947f39](https://github.com/coltoneshaw/homedashboard/commit/0947f39546131559dd0ca5dee9204d384ceb5242))
* Fitness other sessions ([#780](https://github.com/coltoneshaw/homedashboard/issues/780)) ([6c4b576](https://github.com/coltoneshaw/homedashboard/commit/6c4b57654ddc5f79da5854a187d0ad664f920735))
* float icon buttons, small and translucent with a larger press area ([#829](https://github.com/coltoneshaw/homedashboard/issues/829)) ([28046fa](https://github.com/coltoneshaw/homedashboard/commit/28046faa363f412c77f3636619df81f106f05859))
* home.Sayable, the things Talk may add from a typed sentence ([#930](https://github.com/coltoneshaw/homedashboard/issues/930)) ([beba9db](https://github.com/coltoneshaw/homedashboard/commit/beba9db5f9b3b7b3e52a46df1dfa802a5b6ee37c))
* How often on Edit goal, and one question about the streak when it changes ([#979](https://github.com/coltoneshaw/homedashboard/issues/979)) ([0f4fee7](https://github.com/coltoneshaw/homedashboard/commit/0f4fee70a9765997d9aabc2f2b5d8b0913ff5659))
* idle photos crop toward the face the server found ([#907](https://github.com/coltoneshaw/homedashboard/issues/907)) ([cfa5e5b](https://github.com/coltoneshaw/homedashboard/commit/cfa5e5b1f50824ee9fb78971f00661ee12f2285a))
* idle photos focus on a face when Immich's key may read faces ([#785](https://github.com/coltoneshaw/homedashboard/issues/785)) ([2e3d85e](https://github.com/coltoneshaw/homedashboard/commit/2e3d85e7961bf59421cfd7113808ca553705e2a3))
* kids and the wall see stars only in the Chores race ([#866](https://github.com/coltoneshaw/homedashboard/issues/866)) ([d75a954](https://github.com/coltoneshaw/homedashboard/commit/d75a95418282369cd873508fb29c5dc2199d0cb4))
* Meals brings a grocery saying for Talk ([#957](https://github.com/coltoneshaw/homedashboard/issues/957)) ([8e94aaf](https://github.com/coltoneshaw/homedashboard/commit/8e94aaf2a20fc0e0fb1f7f7c51aaba06a3faac9d))
* Meals names the week it shows ([#837](https://github.com/coltoneshaw/homedashboard/issues/837)) ([e983a8b](https://github.com/coltoneshaw/homedashboard/commit/e983a8b6716fec957b17ea7b3e3a5ef5af4aee62))
* Meals steps to another week (Last week, This week, Next week) ([#814](https://github.com/coltoneshaw/homedashboard/issues/814)) ([cf955ce](https://github.com/coltoneshaw/homedashboard/commit/cf955ce991425811100111f5a9b2e3677275ab1d))
* Money offers its two goal types and four ready-made goals ([#881](https://github.com/coltoneshaw/homedashboard/issues/881)) ([a6e52aa](https://github.com/coltoneshaw/homedashboard/commit/a6e52aad48f5794f1ef6749b99d7f7ce20abed41))
* Money's category tiles say it in a sentence, with thicker bars and aligned columns ([#933](https://github.com/coltoneshaw/homedashboard/issues/933)) ([ca31043](https://github.com/coltoneshaw/homedashboard/commit/ca31043d1b760bc2460a574d560bdbbb9035d255))
* Money's tiles are redrawn: lead and light tiles, per-day, amounts and why a bill waits ([#953](https://github.com/coltoneshaw/homedashboard/issues/953)) ([f0faf41](https://github.com/coltoneshaw/homedashboard/commit/f0faf4129b9925c9ea2658359d626bf5d183fd2b))
* Movies keeps the order of an answer against a Sync in Postgres, so two copies agree ([#811](https://github.com/coltoneshaw/homedashboard/issues/811)) ([39088d2](https://github.com/coltoneshaw/homedashboard/commit/39088d22b0b90f2a4dafec08815e6bd2bfd3e98a))
* one copy of the server runs the timer jobs, by a lock on its own connection ([#772](https://github.com/coltoneshaw/homedashboard/issues/772)) ([c9155a1](https://github.com/coltoneshaw/homedashboard/commit/c9155a17536cdbd19ae687a5c85804704b2508a0))
* platform seams for a route that only reads ([#800](https://github.com/coltoneshaw/homedashboard/issues/800)) ([86628fd](https://github.com/coltoneshaw/homedashboard/commit/86628fd900578a88eaeed75d669f00caecb2526d))
* poster cards fill their tile, with +N more as the last cell ([#961](https://github.com/coltoneshaw/homedashboard/issues/961)) ([12da8e7](https://github.com/coltoneshaw/homedashboard/commit/12da8e7aaa6c0b7dc4ea36028542df96939a0ec8))
* Read to me on the wall: tap the words of a chore, a dinner or an event to hear it ([#899](https://github.com/coltoneshaw/homedashboard/issues/899)) ([8cdcbdd](https://github.com/coltoneshaw/homedashboard/commit/8cdcbdd32a953f41b9fc1b115f5babddfc856c37))
* read to me, the server makes the sound ([#833](https://github.com/coltoneshaw/homedashboard/issues/833)) ([fd211a2](https://github.com/coltoneshaw/homedashboard/commit/fd211a20d66952714ae0492101eb0d0ba7396a07))
* steps bar, flow bar, taken colors and big choices in the design system ([#827](https://github.com/coltoneshaw/homedashboard/issues/827)) ([ee3b385](https://github.com/coltoneshaw/homedashboard/commit/ee3b385f6fcb1f5d66a4e1e76a6625698d107431))
* Talk and Read are plain dock icons; Talk is its own module's sheet; idle album held back for any person present ([#1009](https://github.com/coltoneshaw/homedashboard/issues/1009)) ([12a9d55](https://github.com/coltoneshaw/homedashboard/commit/12a9d556d6cafda0674ade96c4d7d4bf92d066a5))
* Talk may add a to-do (the tasks module's saying) ([#948](https://github.com/coltoneshaw/homedashboard/issues/948)) ([7d37600](https://github.com/coltoneshaw/homedashboard/commit/7d376003a7a46b2feb11b95046c4184b13122682))
* Talk offers a bare list as a guess, and the sheet is a dialog at the wall ([#997](https://github.com/coltoneshaw/homedashboard/issues/997)) ([7773e6d](https://github.com/coltoneshaw/homedashboard/commit/7773e6d2b49e1fba9d454a4632c8483d5babce84))
* Talk places a typed sentence as groceries and to-dos and adds what is kept (server) ([#951](https://github.com/coltoneshaw/homedashboard/issues/951)) ([1bdc52c](https://github.com/coltoneshaw/homedashboard/commit/1bdc52cad276881bb0d22b69455881a69ea78c1f))
* Talk to me and Read to me sit last in the dock page list ([#998](https://github.com/coltoneshaw/homedashboard/issues/998)) ([f8ef258](https://github.com/coltoneshaw/homedashboard/commit/f8ef2586d69c0fbfa3b86da12a189c1f6ca1bb52))
* Talk to me in the dock opens the Talk sheet while the voice module is on ([#963](https://github.com/coltoneshaw/homedashboard/issues/963)) ([b49269a](https://github.com/coltoneshaw/homedashboard/commit/b49269ace12b2fab6bffdbfe125591b4c8dbbd41))
* Talk's sheet: type a sentence, see what it makes, add what is kept ([#965](https://github.com/coltoneshaw/homedashboard/issues/965)) ([3fab5c7](https://github.com/coltoneshaw/homedashboard/commit/3fab5c7a8d056f984418aac4924113a66f9dc1e8))
* the board draws the pick around whatever a widget draws while arranging ([#904](https://github.com/coltoneshaw/homedashboard/issues/904)) ([ce06815](https://github.com/coltoneshaw/homedashboard/commit/ce06815c8d395910cc433f97d0ade504ded190c7))
* the Chores board starts with each person's jobs whole, the signed-in person first ([#946](https://github.com/coltoneshaw/homedashboard/issues/946)) ([a0d4a2b](https://github.com/coltoneshaw/homedashboard/commit/a0d4a2b1581502541a3b05b2d330d2e424914742))
* the Chores star race draws stars only when no place is sent ([#879](https://github.com/coltoneshaw/homedashboard/issues/879)) ([7822fb1](https://github.com/coltoneshaw/homedashboard/commit/7822fb1a9505bf1d94c8615255a55d2ef8f5fc5c))
* the coming shelf answers what Seerr could not get apart from films on their way ([#981](https://github.com/coltoneshaw/homedashboard/issues/981)) ([3da7294](https://github.com/coltoneshaw/homedashboard/commit/3da729463f80bbff5781fadbb60279be2ef037db))
* the event bus is bridged over Postgres LISTEN/NOTIFY so a change on one copy reaches streams on every copy ([#781](https://github.com/coltoneshaw/homedashboard/issues/781)) ([23f5361](https://github.com/coltoneshaw/homedashboard/commit/23f536189da0ad1104ca1b6df16dde1d2f667c4f))
* the Fitness board starts with the next session first, then each parent's lifts and log ([#934](https://github.com/coltoneshaw/homedashboard/issues/934)) ([bab4ef2](https://github.com/coltoneshaw/homedashboard/commit/bab4ef27746f7b8f52f7f7dfa14bafa81c7a1332))
* the household has a name a parent sets in Admin, and the session carries it to an enrolled screen ([#789](https://github.com/coltoneshaw/homedashboard/issues/789)) ([f1489f6](https://github.com/coltoneshaw/homedashboard/commit/f1489f6a89673b488fe72a9179ffc2bf42675f6f))
* the household's name heads the faces and is set in Admin, Household ([#912](https://github.com/coltoneshaw/homedashboard/issues/912)) ([4da651b](https://github.com/coltoneshaw/homedashboard/commit/4da651bc857fa8af86968cc6f0c9b79684a1260b))
* the idle photos say whether the wall is answered the same as this reader ([#982](https://github.com/coltoneshaw/homedashboard/issues/982)) ([ccde304](https://github.com/coltoneshaw/homedashboard/commit/ccde304819920651d4d9b1cae3fe5982ce46ec55))
* the Movies requests drop 1x2; a board saved at it draws them at 2x1 ([#1010](https://github.com/coltoneshaw/homedashboard/issues/1010)) ([193f8ac](https://github.com/coltoneshaw/homedashboard/commit/193f8acc803711e1d2eb03ef9e3c1d085a4b7014))
* the Our goals tile takes a module setting, so a module's page can show its own goals ([#942](https://github.com/coltoneshaw/homedashboard/issues/942)) ([06b0ad7](https://github.com/coltoneshaw/homedashboard/commit/06b0ad742bcffa3b884353b8887d59b45a5240bf))
* the request log line names the route, the bytes and the page ([#925](https://github.com/coltoneshaw/homedashboard/issues/925)) ([2e8d219](https://github.com/coltoneshaw/homedashboard/commit/2e8d21936222b60baa58fc5a2dcce849917a2c0a))
* the setup code and its guess counts are kept in Postgres, so every copy agrees ([#887](https://github.com/coltoneshaw/homedashboard/issues/887)) ([d3ce283](https://github.com/coltoneshaw/homedashboard/commit/d3ce283febfaf5b3e07be0bfd65430e155e1fc12))
* the speech compose profile builds Piper on the household's box ([#792](https://github.com/coltoneshaw/homedashboard/issues/792)) ([#846](https://github.com/coltoneshaw/homedashboard/issues/846)) ([115c845](https://github.com/coltoneshaw/homedashboard/commit/115c8459d29ced831ad8dda7601ae0e128c1894f))
* the tall Fitness Next tile reads the coming sessions in one call ([#919](https://github.com/coltoneshaw/homedashboard/issues/919)) ([c60357e](https://github.com/coltoneshaw/homedashboard/commit/c60357e411ee95636a66e3fe4c7ffc9b4f763299))
* the wall says when it is out of date, and since when ([#815](https://github.com/coltoneshaw/homedashboard/issues/815)) ([150d087](https://github.com/coltoneshaw/homedashboard/commit/150d087117ed12b8127d521ba1f82e98182aec17))
* touch size for shared parts, batch 2 (buttons, switches, fields, steppers, chips, close X) ([#795](https://github.com/coltoneshaw/homedashboard/issues/795)) ([408f745](https://github.com/coltoneshaw/homedashboard/commit/408f7459f58d739855697685eac04a0fb11e1a59))
* ValueBars writes a word under each bar and an amount over the ones that matter ([#941](https://github.com/coltoneshaw/homedashboard/issues/941)) ([b9df264](https://github.com/coltoneshaw/homedashboard/commit/b9df2644ff7d57ee5a4e2577d2b62ec87a8af02a))
* ValueBars, a short history as bars with the latest active ([#820](https://github.com/coltoneshaw/homedashboard/issues/820)) ([f2c3f3c](https://github.com/coltoneshaw/homedashboard/commit/f2c3f3c8030a39def2ba7e2f305a68e9c6db583e))
* What stars can buy draws compact cards before it leaves a row out ([#935](https://github.com/coltoneshaw/homedashboard/issues/935)) ([8edb2d0](https://github.com/coltoneshaw/homedashboard/commit/8edb2d0745205e8311d381142b1136dcb0eb5020))


### Fixes

* a design specimen wider than the screen scrolls in its own box, not the page ([#836](https://github.com/coltoneshaw/homedashboard/issues/836)) ([a5c18ad](https://github.com/coltoneshaw/homedashboard/commit/a5c18ad7ee29089566b8c5e0e71c5385db61ea82))
* a failed request says one plain sentence when the server sent none ([#801](https://github.com/coltoneshaw/homedashboard/issues/801)) ([408f745](https://github.com/coltoneshaw/homedashboard/commit/408f7459f58d739855697685eac04a0fb11e1a59))
* a floor sizes only its tile in place, moving it on rather than leave a count ([#1002](https://github.com/coltoneshaw/homedashboard/issues/1002)) ([4fa34dd](https://github.com/coltoneshaw/homedashboard/commit/4fa34dda09101b03cbf0fe076de822df0838888b))
* a form's numbers share a row in a group, a choices list never scrolls inside its form, and a unit has room for its letters ([#932](https://github.com/coltoneshaw/homedashboard/issues/932)) ([527c447](https://github.com/coltoneshaw/homedashboard/commit/527c44780c2cb4023efd97d1d69175c5d3dea7c7))
* a goal tile steps down to its title alone before it cuts a line ([#858](https://github.com/coltoneshaw/homedashboard/issues/858)) ([d4cb6dd](https://github.com/coltoneshaw/homedashboard/commit/d4cb6dda96a49f5ec613f9c362d3b2ecf09926a5))
* a growing tile settles at the fewest rows that hold it ([#987](https://github.com/coltoneshaw/homedashboard/issues/987)) ([dd8bbe7](https://github.com/coltoneshaw/homedashboard/commit/dd8bbe7a2526defdf210ca34233eea2eb2e484e3))
* a House camera card is 96px, so a one-row Cameras tile draws a camera ([#799](https://github.com/coltoneshaw/homedashboard/issues/799)) ([408f745](https://github.com/coltoneshaw/homedashboard/commit/408f7459f58d739855697685eac04a0fb11e1a59))
* a kid giving a to-do to someone else is told only a parent can ([#999](https://github.com/coltoneshaw/homedashboard/issues/999)) ([2fd648a](https://github.com/coltoneshaw/homedashboard/commit/2fd648a99283acb04add1fafa46ebd1f3fad37bb))
* a list that shows no row asks for room for its first row and the line ([#973](https://github.com/coltoneshaw/homedashboard/issues/973)) ([30730a4](https://github.com/coltoneshaw/homedashboard/commit/30730a4f9af96b399a69f98d434d537e878048f5))
* a list with room for no row whole shows its first row shortened, and a touch-sized icon button is the touch size in every kind ([#888](https://github.com/coltoneshaw/homedashboard/issues/888)) ([52e9df2](https://github.com/coltoneshaw/homedashboard/commit/52e9df250bee9a0982e2623d991ac605864ca797))
* a long Sheet title takes its own line above the header's buttons on a phone ([#835](https://github.com/coltoneshaw/homedashboard/issues/835)) ([f4d9a39](https://github.com/coltoneshaw/homedashboard/commit/f4d9a397ca76122291b97abc4003df3798107205))
* a Money goal reads $186 of $300, and a parent sees each amount in its log ([#924](https://github.com/coltoneshaw/homedashboard/issues/924)) ([f30fbc4](https://github.com/coltoneshaw/homedashboard/commit/f30fbc40abc71233b8dc655f7807f8440164707b))
* a narrow tile keeps its label and controls on one line, and a list that shows nothing is drawn at a taller size it offers ([#918](https://github.com/coltoneshaw/homedashboard/issues/918)) ([5a74583](https://github.com/coltoneshaw/homedashboard/commit/5a745833062502338da3183d774a4008f1924f99))
* a past day with no dinner says so in a short card; a dinner with no picture is a coral tile ([#990](https://github.com/coltoneshaw/homedashboard/issues/990)) ([6806a19](https://github.com/coltoneshaw/homedashboard/commit/6806a19054eb294f404efa43838aed48b6ec5fe7))
* a person tile holds its place while the family loads; the wall goes to Today once the photos cover it ([#910](https://github.com/coltoneshaw/homedashboard/issues/910)) ([165a95d](https://github.com/coltoneshaw/homedashboard/commit/165a95d0c9bda77ecd3ccd52d534df361fe03289))
* a person's page has no Back to Today; the dock is the way back ([#831](https://github.com/coltoneshaw/homedashboard/issues/831)) ([76ad407](https://github.com/coltoneshaw/homedashboard/commit/76ad407f6ab2c9f07c18616fc7c9f1eb58b8c139))
* a PIN pad closed without a PIN says nothing, once in lib/api and useChange ([#826](https://github.com/coltoneshaw/homedashboard/issues/826)) ([40a62cc](https://github.com/coltoneshaw/homedashboard/commit/40a62cca9647b480f21f37bd26610368102cddfe))
* a sign-out on its way waits for the list of pages instead of failing, and the photos stay up until what is under them is ready ([#962](https://github.com/coltoneshaw/homedashboard/issues/962)) ([71f66d8](https://github.com/coltoneshaw/homedashboard/commit/71f66d88a8b6b48665275ed328c7d13c0864e362))
* a tile that presses as a whole can be picked while arranging ([#895](https://github.com/coltoneshaw/homedashboard/issues/895)) ([22fac35](https://github.com/coltoneshaw/homedashboard/commit/22fac35902f678a3d451676f791e14f32494ce04))
* a tile that waits long says so and offers Try again ([#978](https://github.com/coltoneshaw/homedashboard/issues/978)) ([f182498](https://github.com/coltoneshaw/homedashboard/commit/f18249814db06b39fd78069486748fc369e24aa6))
* a timed sign-out shows the clock on the dark ground, then the wall's photos, with no failure words or blank ([#988](https://github.com/coltoneshaw/homedashboard/issues/988)) ([e0923db](https://github.com/coltoneshaw/homedashboard/commit/e0923db2064b15ce98e18c2874b4ea91727c9af5))
* a wall whose script loads but stops short of its end loads again at once ([#823](https://github.com/coltoneshaw/homedashboard/issues/823)) ([c3fc430](https://github.com/coltoneshaw/homedashboard/commit/c3fc430e29ee85eb909049ffc956e542c5b44ae5))
* big choices stack full width when the row is tight, and stay one height ([#945](https://github.com/coltoneshaw/homedashboard/issues/945)) ([e800bee](https://github.com/coltoneshaw/homedashboard/commit/e800beeaf954f6fc1a9b3637c08cbcb85f42d30b))
* clear PIN takes the PIN lock, a removed screen gets no PIN session, a setup redeem beaten to the screen answers 404 ([#779](https://github.com/coltoneshaw/homedashboard/issues/779)) ([c9155a1](https://github.com/coltoneshaw/homedashboard/commit/c9155a17536cdbd19ae687a5c85804704b2508a0))
* Dinners this week shows whole rows or the line, never a cut row ([#844](https://github.com/coltoneshaw/homedashboard/issues/844)) ([48b1d5f](https://github.com/coltoneshaw/homedashboard/commit/48b1d5fb1b002ffc05add153fb979e580a516c07))
* Done is the one way out for a parent on the wall; the PIN box says Parent's PIN ([#822](https://github.com/coltoneshaw/homedashboard/issues/822)) ([ad78541](https://github.com/coltoneshaw/homedashboard/commit/ad78541159c3147777238a4b318d768e1cc7317c))
* Everyone's day shows Earlier and Later only when an hour label is cut, and 2 more stays under the name ([#966](https://github.com/coltoneshaw/homedashboard/issues/966)) ([022619d](https://github.com/coltoneshaw/homedashboard/commit/022619d444483a610a0fd71941d04b35ba1f9c03))
* Family movie night at 2x1 draws the poster at the tile's height with the title beside it ([#828](https://github.com/coltoneshaw/homedashboard/issues/828)) ([588c3a6](https://github.com/coltoneshaw/homedashboard/commit/588c3a62ba6e0200894b0462c8750ba9757a3b27))
* Fi's 2x2 jobs spread over the room and What stars can buy draws a denser row ([#971](https://github.com/coltoneshaw/homedashboard/issues/971)) ([a621060](https://github.com/coltoneshaw/homedashboard/commit/a6210609c8d74d13fb3f848f9c975047764c0d56))
* Fi's jobs on a person's page draws a denser row before it leaves a job out ([#980](https://github.com/coltoneshaw/homedashboard/issues/980)) ([b2b1a92](https://github.com/coltoneshaw/homedashboard/commit/b2b1a926fbafee9820193ad5b6a1b289bd698ec5))
* Fitness one last session; lift history bounded in SQL ([#847](https://github.com/coltoneshaw/homedashboard/issues/847)) ([56986c6](https://github.com/coltoneshaw/homedashboard/commit/56986c60b0c38dc830df9950204c7c9b23450c67))
* Form choices rows draw a check box and are touch height ([#853](https://github.com/coltoneshaw/homedashboard/issues/853)) ([3797487](https://github.com/coltoneshaw/homedashboard/commit/379748793180d4bbd0bd825bb04c38678bc6ee06))
* Jobs this week spreads its rows and the Star race draws smaller rows before it leaves one out ([#944](https://github.com/coltoneshaw/homedashboard/issues/944)) ([329975b](https://github.com/coltoneshaw/homedashboard/commit/329975b30df027dc7031c0f7752ccec469de0c9f))
* Meals counts, the pencil, the Mealie link and the servings buttons are touch size ([#920](https://github.com/coltoneshaw/homedashboard/issues/920)) ([463b0b2](https://github.com/coltoneshaw/homedashboard/commit/463b0b2da1fa7358cba51548f9ce9e715b75684d))
* Money in and out says nothing in yet in words and never draws the 999% cap ([#996](https://github.com/coltoneshaw/homedashboard/issues/996)) ([e049ec7](https://github.com/coltoneshaw/homedashboard/commit/e049ec7e26fe5131e8cc01a74327c6ccfd471103))
* Money wording from the walkthrough ([#794](https://github.com/coltoneshaw/homedashboard/issues/794)) ([1f2f974](https://github.com/coltoneshaw/homedashboard/commit/1f2f974ab6e6381b87a56d741153f73add900f77))
* Movies Friday fills every size, and On its way lists only what is coming ([#956](https://github.com/coltoneshaw/homedashboard/issues/956)) ([7eeca1d](https://github.com/coltoneshaw/homedashboard/commit/7eeca1d1c9c8eb32ebb0ef4d3394561c9deb5100))
* moving goals at once no longer deadlocks; no route leaves a series in two areas ([#838](https://github.com/coltoneshaw/homedashboard/issues/838)) ([1e23600](https://github.com/coltoneshaw/homedashboard/commit/1e236009944c61c9c917a3f8181eebefadbcbca6))
* My day is a fit list, and a kid's starts 2x1 ([#974](https://github.com/coltoneshaw/homedashboard/issues/974)) ([b1ade4e](https://github.com/coltoneshaw/homedashboard/commit/b1ade4ec77091c48ac2854c919025c6b7e7bc07c))
* no empty board when the reader changes ([#897](https://github.com/coltoneshaw/homedashboard/issues/897)) ([2d9b255](https://github.com/coltoneshaw/homedashboard/commit/2d9b2559eef22199ee11c6388264b5199329f2a3))
* one PIN guess per screen in flight across copies ([#810](https://github.com/coltoneshaw/homedashboard/issues/810)) ([992f16a](https://github.com/coltoneshaw/homedashboard/commit/992f16a5e0052db0e7ecc2da52b3f7d06db484b5))
* parent add from the host takes a free color, and says so when all eight are taken ([#929](https://github.com/coltoneshaw/homedashboard/issues/929)) ([3518b8d](https://github.com/coltoneshaw/homedashboard/commit/3518b8d85d98ee83bd427a7cdf61f0dd949ed1e1))
* seeded Movies requests are asked by the sample kids, not by an outside user name ([#832](https://github.com/coltoneshaw/homedashboard/issues/832)) ([c92ff0f](https://github.com/coltoneshaw/homedashboard/commit/c92ff0f66d49aaa891a3fd9d3481b2ef378b1abb))
* sound counts as on when the browser lets it run, with no tap ([#817](https://github.com/coltoneshaw/homedashboard/issues/817)) ([0e89eda](https://github.com/coltoneshaw/homedashboard/commit/0e89edad5d7ab229e02cff24db1d6bf04262a8c5))
* Talk tells a refused item in the endpoint's own words ([#995](https://github.com/coltoneshaw/homedashboard/issues/995)) ([f0f75dd](https://github.com/coltoneshaw/homedashboard/commit/f0f75ddab2513fc5286dbe58a8428a884e8511b9))
* Target and Starts at name the unit of their goal type ([#880](https://github.com/coltoneshaw/homedashboard/issues/880)) ([7952ab2](https://github.com/coltoneshaw/homedashboard/commit/7952ab2dd8b6c1e223b00b3caa53eea236243901))
* the arranging buttons keep their glass, so nothing under them shows through ([#940](https://github.com/coltoneshaw/homedashboard/issues/940)) ([40a690c](https://github.com/coltoneshaw/homedashboard/commit/40a690ca1becf561711f2ced606ae61d9c37bc69))
* the dock's tabs are 44 px, and take the free room with their words ([#821](https://github.com/coltoneshaw/homedashboard/issues/821)) ([7393de2](https://github.com/coltoneshaw/homedashboard/commit/7393de25e127134bf2a7468c9318f8170167905b))
* the OAuth refresh runs under the account row's lock, so two copies never spend a rotating token ([#778](https://github.com/coltoneshaw/homedashboard/issues/778)) ([c9155a1](https://github.com/coltoneshaw/homedashboard/commit/c9155a17536cdbd19ae687a5c85804704b2508a0))
* the streak is kept or started again only when how often changes (M1) ([#958](https://github.com/coltoneshaw/homedashboard/issues/958)) ([5d9a4b4](https://github.com/coltoneshaw/homedashboard/commit/5d9a4b4c4e330c1e7c5bc344503bc5885e5fd3ac))
* This week's day headings fit the tile at 390 while arranging ([#840](https://github.com/coltoneshaw/homedashboard/issues/840)) ([2c7353e](https://github.com/coltoneshaw/homedashboard/commit/2c7353ebb72876dfa5ffdcb4ec57eda0ffd0459e))
* Today and Calendar tiles give up whole rows when short; This week draws the agenda on a short tile ([#896](https://github.com/coltoneshaw/homedashboard/issues/896)) ([9f9f7eb](https://github.com/coltoneshaw/homedashboard/commit/9f9f7ebafae3a14d329623867a6c69fb4e02282d))
* Tomorrow's plan fills its tile, What's next is not cut, and the To do rows share the room ([#967](https://github.com/coltoneshaw/homedashboard/issues/967)) ([862f871](https://github.com/coltoneshaw/homedashboard/commit/862f871439339dd539712f199e5a0507b50cd1f3))
* touch size for Goals rows ([#834](https://github.com/coltoneshaw/homedashboard/issues/834)) ([1a90f8e](https://github.com/coltoneshaw/homedashboard/commit/1a90f8edd9e3189b2482b771ad039053c0c0a5c0))
* What's next says No more events when the calendar is done, not All done ([#989](https://github.com/coltoneshaw/homedashboard/issues/989)) ([73d7aa9](https://github.com/coltoneshaw/homedashboard/commit/73d7aa9d2e135715b45ad8ab2b459d30863779aa))


### Performance

* the coming sessions read a person's history once, not a few queries for each session ([#939](https://github.com/coltoneshaw/homedashboard/issues/939)) ([d957f43](https://github.com/coltoneshaw/homedashboard/commit/d957f4377490d9f045dbd3b38c879600ce5c09a6))


### Docs

* American spelling in the goals docs and visibility.md ([#842](https://github.com/coltoneshaw/homedashboard/issues/842)) ([adc497d](https://github.com/coltoneshaw/homedashboard/commit/adc497d482d011843bb8826d1133dfc4189a25ea))
* Read to me's first start, as measured in one CI run ([#903](https://github.com/coltoneshaw/homedashboard/issues/903)) ([10e23d4](https://github.com/coltoneshaw/homedashboard/commit/10e23d4199b258c6a720640c38144b3eeb003c49))
* rules for more than one copy; the example's plants are rows ([#788](https://github.com/coltoneshaw/homedashboard/issues/788)) ([27fb6c3](https://github.com/coltoneshaw/homedashboard/commit/27fb6c39626e2dd33869fe4d0fda8ffba14c4c76))
* the kiosk guide says what sound on a wall needs ([#812](https://github.com/coltoneshaw/homedashboard/issues/812)) ([ead4347](https://github.com/coltoneshaw/homedashboard/commit/ead4347320c51c32584a9d82d36389fe94c22c82))
* the kiosk guide says what the autoplay flag does now ([#818](https://github.com/coltoneshaw/homedashboard/issues/818)) ([63e9e35](https://github.com/coltoneshaw/homedashboard/commit/63e9e3516548c5da855638326ddf5256808d0925))

## [0.11.0](https://github.com/coltoneshaw/homedashboard/compare/v0.10.0...v0.11.0) (2026-12-24)


### Features

* a big number in a Chores tile is not a heading; each tile has one (Chores) ([#763](https://github.com/coltoneshaw/homedashboard/issues/763)) ([719f138](https://github.com/coltoneshaw/homedashboard/commit/719f1382b2f98ad6e9a17e9bcf5f36b10e056cfc))
* a browser too old for the wall says so, and the app runs back to Safari 14.1 and Chrome 85 ([#720](https://github.com/coltoneshaw/homedashboard/issues/720)) ([61f6707](https://github.com/coltoneshaw/homedashboard/commit/61f6707e0cdeae8ac9a6098308b9903281695bf8))
* a done job says whether this reader may take it back (Chores) ([#705](https://github.com/coltoneshaw/homedashboard/issues/705)) ([e84e4fb](https://github.com/coltoneshaw/homedashboard/commit/e84e4fba65e18437135f1c62284791a9b0f36e22))
* a done job's lock comes from the server's canUntick (Chores) ([#739](https://github.com/coltoneshaw/homedashboard/issues/739)) ([0bc9be4](https://github.com/coltoneshaw/homedashboard/commit/0bc9be4504e8d6af404c5f55f94aa0d8853d5d24))
* a leave alert for a calendar given to named people is for them and the parents (Calendar) ([#745](https://github.com/coltoneshaw/homedashboard/issues/745)) ([4335e23](https://github.com/coltoneshaw/homedashboard/commit/4335e23d09d582b79424b6233ab63fac92955973))
* a module is told when its integration changes; House drops kept pictures on it ([#744](https://github.com/coltoneshaw/homedashboard/issues/744)) ([4335e23](https://github.com/coltoneshaw/homedashboard/commit/4335e23d09d582b79424b6233ab63fac92955973))
* a notice can be for named people and the parents (platform) ([#734](https://github.com/coltoneshaw/homedashboard/issues/734)) ([69a5cef](https://github.com/coltoneshaw/homedashboard/commit/69a5cef2801e10806098d8fbf318a37c84e3043c))
* a second made board with the same name is refused ([#746](https://github.com/coltoneshaw/homedashboard/issues/746)) ([3665c2b](https://github.com/coltoneshaw/homedashboard/commit/3665c2b9be08eb94c5f41868514f6cf15dd8edaf))
* Admin Themes copies a preset into a custom theme a parent edits ([#695](https://github.com/coltoneshaw/homedashboard/issues/695)) ([17d48b9](https://github.com/coltoneshaw/homedashboard/commit/17d48b9c5a62eaf04b1c0bdbed9221952d6c73b6))
* Admin Visibility draws a locked rule as locked ([#731](https://github.com/coltoneshaw/homedashboard/issues/731)) ([98a45e4](https://github.com/coltoneshaw/homedashboard/commit/98a45e43377caa287d89acc4668836f900f9a2c9))
* boards, the gallery and the warm pass follow the server's widgets ([#723](https://github.com/coltoneshaw/homedashboard/issues/723)) ([719f138](https://github.com/coltoneshaw/homedashboard/commit/719f1382b2f98ad6e9a17e9bcf5f36b10e056cfc))
* Calendar's time to leave setting and who sees an event ([#698](https://github.com/coltoneshaw/homedashboard/issues/698)) ([e368606](https://github.com/coltoneshaw/homedashboard/commit/e36860652ee7eb3f042fe918575607bc6c221b8a))
* every board fits its window with pages and dots; House and Meals follow ([#701](https://github.com/coltoneshaw/homedashboard/issues/701)) ([6e64bb7](https://github.com/coltoneshaw/homedashboard/commit/6e64bb7185a56498088725a3ba76cf3c4aceb4ed))
* Fitness edits a workout whole; notes and timed sets ([#714](https://github.com/coltoneshaw/homedashboard/issues/714)) ([7038971](https://github.com/coltoneshaw/homedashboard/commit/70389718076f21b07e4daafeeb5a8e43f59a57db))
* Fitness next session, strength next weight and the live answer ([#760](https://github.com/coltoneshaw/homedashboard/issues/760)) ([4335e23](https://github.com/coltoneshaw/homedashboard/commit/4335e23d09d582b79424b6233ab63fac92955973))
* Fitness page and tiles from the week (score, week, log per parent) ([#752](https://github.com/coltoneshaw/homedashboard/issues/752)) ([719f138](https://github.com/coltoneshaw/homedashboard/commit/719f1382b2f98ad6e9a17e9bcf5f36b10e056cfc))
* Fitness regular workouts; plan days and workouts name them ([#740](https://github.com/coltoneshaw/homedashboard/issues/740)) ([14e32bc](https://github.com/coltoneshaw/homedashboard/commit/14e32bc7888dc985069876567c73cf0d0e3547f6))
* Fitness workout sheet: a session in full, edit its name and note, remove it ([#793](https://github.com/coltoneshaw/homedashboard/issues/793)) ([72d4757](https://github.com/coltoneshaw/homedashboard/commit/72d47571dc88f158f732e54e0babcd4227fb0c5b))
* Form parts 2: row note, word for zero, figure, open-ended choice, disabled text ([#774](https://github.com/coltoneshaw/homedashboard/issues/774)) ([185c0f8](https://github.com/coltoneshaw/homedashboard/commit/185c0f8d2210c8bcf924963055a429de719a2dbb))
* Form takes numbers, durations and an Each set list in a repeated group row ([#747](https://github.com/coltoneshaw/homedashboard/issues/747)) ([719f138](https://github.com/coltoneshaw/homedashboard/commit/719f1382b2f98ad6e9a17e9bcf5f36b10e056cfc))
* goal skips, time away from Chores' trips, and the year grid ([#697](https://github.com/coltoneshaw/homedashboard/issues/697)) ([a499ecd](https://github.com/coltoneshaw/homedashboard/commit/a499ecd6c4c96644b69b6777c84e320c78b9f95d))
* Goals skips and the year grid on the goal sheet ([#758](https://github.com/coltoneshaw/homedashboard/issues/758)) ([719f138](https://github.com/coltoneshaw/homedashboard/commit/719f1382b2f98ad6e9a17e9bcf5f36b10e056cfc))
* House cameras show their pictures, and apiBlob reads bytes routes ([#736](https://github.com/coltoneshaw/homedashboard/issues/736)) ([1c64ba5](https://github.com/coltoneshaw/homedashboard/commit/1c64ba5f1ac77765f46074024535a179296354ac))
* House fits its window; long tiles keep the whole rows that fit and open the rest ([#741](https://github.com/coltoneshaw/homedashboard/issues/741)) ([719f138](https://github.com/coltoneshaw/homedashboard/commit/719f1382b2f98ad6e9a17e9bcf5f36b10e056cfc))
* House reads and changes the house through the server (House) ([#696](https://github.com/coltoneshaw/homedashboard/issues/696)) ([540a877](https://github.com/coltoneshaw/homedashboard/commit/540a87707be8326a42ee5524d3e37dbd4bd08dd8))
* Mealie as an optional service in the compose deploy ([#773](https://github.com/coltoneshaw/homedashboard/issues/773)) ([d78df5b](https://github.com/coltoneshaw/homedashboard/commit/d78df5bc8e650cf8158ee44024ec9f5bd9c41501))
* Meals Add what we need scales to the servings; Reload only when the recipe changed; stock form touch size ([#738](https://github.com/coltoneshaw/homedashboard/issues/738)) ([0bc3cff](https://github.com/coltoneshaw/homedashboard/commit/0bc3cff662e97664ef1c06c7ef99d7ca05738edf))
* Meals copies a week's dinners onto another week ([#757](https://github.com/coltoneshaw/homedashboard/issues/757)) ([4335e23](https://github.com/coltoneshaw/homedashboard/commit/4335e23d09d582b79424b6233ab63fac92955973))
* Meals Copy to next week copies the week's dinners (parents) ([#798](https://github.com/coltoneshaw/homedashboard/issues/798)) ([83430ac](https://github.com/coltoneshaw/homedashboard/commit/83430ac864165abc460d29203931da4cf57ad499))
* Meals draws a get-ahead step this reader may not tick as locked; Admin shows the step count ([#703](https://github.com/coltoneshaw/homedashboard/issues/703)) ([2e76202](https://github.com/coltoneshaw/homedashboard/commit/2e762020e434c20a2c9154de786705dd71adaba4))
* Meals draws a ticked prep step the reader may not take back as done and locked ([#759](https://github.com/coltoneshaw/homedashboard/issues/759)) ([719f138](https://github.com/coltoneshaw/homedashboard/commit/719f1382b2f98ad6e9a17e9bcf5f36b10e056cfc))
* Meals Save for this dinner keeps a dinner's servings (parents) ([#769](https://github.com/coltoneshaw/homedashboard/issues/769)) ([f96ea7d](https://github.com/coltoneshaw/homedashboard/commit/f96ea7d8090bf19533e055edf4791aa8894e4784))
* Meals sends canUntick on prep steps and sets a day's servings on its own ([#716](https://github.com/coltoneshaw/homedashboard/issues/716)) ([e4b13b8](https://github.com/coltoneshaw/homedashboard/commit/e4b13b8e8837e3edeafcc45c215f6c0afc59e5fd))
* Money in and out tile and metric, and categories that might be building up in Admin ([#707](https://github.com/coltoneshaw/homedashboard/issues/707)) ([0b3358a](https://github.com/coltoneshaw/homedashboard/commit/0b3358a741059a0428b7a7fd36e69f4332c266ac))
* Money tiles join the default board; the flow tile fits its months ([#749](https://github.com/coltoneshaw/homedashboard/issues/749)) ([d148b48](https://github.com/coltoneshaw/homedashboard/commit/d148b485d0a0d8f71dc4d663d926f3276ba72762))
* Ring draws words in its middle when a caller gives them ([#755](https://github.com/coltoneshaw/homedashboard/issues/755)) ([719f138](https://github.com/coltoneshaw/homedashboard/commit/719f1382b2f98ad6e9a17e9bcf5f36b10e056cfc))
* routes.ts writes the routes that answer bytes as Blob routes ([#715](https://github.com/coltoneshaw/homedashboard/issues/715)) ([21e5de8](https://github.com/coltoneshaw/homedashboard/commit/21e5de8c1e220dd817f75c8f94a6b295f572283d))
* the goal log says who took an entry back ([#796](https://github.com/coltoneshaw/homedashboard/issues/796)) ([612991f](https://github.com/coltoneshaw/homedashboard/commit/612991fc021936797f5ddb145dff9cb4c51a4516))
* the Meals week fits its tile: whole day cards around today, then a button to the whole week ([#719](https://github.com/coltoneshaw/homedashboard/issues/719)) ([77d1358](https://github.com/coltoneshaw/homedashboard/commit/77d1358553d4107cb42be6bf88442ac2ba6564a8))
* the Pillar field says it moves every repeat ([#782](https://github.com/coltoneshaw/homedashboard/issues/782)) ([02dbb1f](https://github.com/coltoneshaw/homedashboard/commit/02dbb1ff05805e6eb8fb31a80c1d183c5abbcbd6))
* the seed gives Jo a trip this week and one behind (Chores) ([#722](https://github.com/coltoneshaw/homedashboard/issues/722)) ([4335e23](https://github.com/coltoneshaw/homedashboard/commit/4335e23d09d582b79424b6233ab63fac92955973))
* the seed leaves a made board, Kitchen, with a saved arrangement ([#742](https://github.com/coltoneshaw/homedashboard/issues/742)) ([4335e23](https://github.com/coltoneshaw/homedashboard/commit/4335e23d09d582b79424b6233ab63fac92955973))
* the Travel week strip, and Add job's stars start at the board's default (Chores) ([#710](https://github.com/coltoneshaw/homedashboard/issues/710)) ([58202ce](https://github.com/coltoneshaw/homedashboard/commit/58202ce82387cb7134bfe3a86600ed51c7f62f4e))
* the wall loads itself again after a fault, and knows how long it has been out of date ([#729](https://github.com/coltoneshaw/homedashboard/issues/729)) ([719f138](https://github.com/coltoneshaw/homedashboard/commit/719f1382b2f98ad6e9a17e9bcf5f36b10e056cfc))
* the wall's main region is busy while a read first loads; a layout guard at seven sizes ([#730](https://github.com/coltoneshaw/homedashboard/issues/730)) ([3296ae9](https://github.com/coltoneshaw/homedashboard/commit/3296ae9814fcbae955b9d8af19d461b83ae60c27))


### Fixes

* a face in Admin is the person's color with dark initials ([#783](https://github.com/coltoneshaw/homedashboard/issues/783)) ([20b6591](https://github.com/coltoneshaw/homedashboard/commit/20b6591eceb40dbe8e307c6b47fd6ff4861afd23))
* a form's foot puts the main action on its own row on a phone ([#717](https://github.com/coltoneshaw/homedashboard/issues/717)) ([653a23c](https://github.com/coltoneshaw/homedashboard/commit/653a23c065923770f3297309eca5e5f15723df6d))
* a kept camera picture does not outlive the connection (House) ([#706](https://github.com/coltoneshaw/homedashboard/issues/706)) ([0f8bfb8](https://github.com/coltoneshaw/homedashboard/commit/0f8bfb884b76d23cdddcf6cf63aa747bc417dd7d))
* a list row's open button is touch size at the wall ([#660](https://github.com/coltoneshaw/homedashboard/issues/660)) ([983bb9b](https://github.com/coltoneshaw/homedashboard/commit/983bb9b8f817ecf76987d588414ba4454265eff7))
* a screen reloads for a new version only once the new files came whole ([#762](https://github.com/coltoneshaw/homedashboard/issues/762)) ([719f138](https://github.com/coltoneshaw/homedashboard/commit/719f1382b2f98ad6e9a17e9bcf5f36b10e056cfc))
* a script cut short with a clean close loads again on a wall that drew before, not too old ([#764](https://github.com/coltoneshaw/homedashboard/issues/764)) ([7b16217](https://github.com/coltoneshaw/homedashboard/commit/7b16217e75b737c18ca89f8de3e4b42950bb676b))
* a wall whose app never arrives loads itself again ([#753](https://github.com/coltoneshaw/homedashboard/issues/753)) ([5058546](https://github.com/coltoneshaw/homedashboard/commit/5058546d95b9b78a430506798b7cfbfc1acdbebd))
* Admin tables stack by their own width and hold at 1024, 768 and 390 ([#737](https://github.com/coltoneshaw/homedashboard/issues/737)) ([2e51999](https://github.com/coltoneshaw/homedashboard/commit/2e519994923392051330fb53f250823f8d3de456))
* Admin Visibility closes the dialog when a refusal shows the line locked ([#754](https://github.com/coltoneshaw/homedashboard/issues/754)) ([5c01356](https://github.com/coltoneshaw/homedashboard/commit/5c01356e93fe0de615c85fd0c77e44c01c57540f))
* Dinner tonight on Today steps down whole things when its tile is short ([#748](https://github.com/coltoneshaw/homedashboard/issues/748)) ([719f138](https://github.com/coltoneshaw/homedashboard/commit/719f1382b2f98ad6e9a17e9bcf5f36b10e056cfc))
* GET /modules always sends widgets, an off module's tiles go to parents alone, and a hidden id is cut on a character (boards) ([#709](https://github.com/coltoneshaw/homedashboard/issues/709)) ([9c3f711](https://github.com/coltoneshaw/homedashboard/commit/9c3f71128bb5b9ece50c39888d229f08e45a0c03))
* House joins a picture fetch only for the same address; a second change in a row is a refusal ([#767](https://github.com/coltoneshaw/homedashboard/issues/767)) ([2c804e7](https://github.com/coltoneshaw/homedashboard/commit/2c804e7ee6b6e1d37940254343cd7c93f320cdb3))
* made boards: More closes after a pick, arranging opens once, the name shows whole ([#712](https://github.com/coltoneshaw/homedashboard/issues/712)) ([27a1d73](https://github.com/coltoneshaw/homedashboard/commit/27a1d73143dee5241a89e00fbe86cbbb7b99ea89))
* moving a goal moves its whole series, so the log judges it by the right area ([#727](https://github.com/coltoneshaw/homedashboard/issues/727)) ([4335e23](https://github.com/coltoneshaw/homedashboard/commit/4335e23d09d582b79424b6233ab63fac92955973))
* packing a board ends on any input ([#771](https://github.com/coltoneshaw/homedashboard/issues/771)) ([45569e0](https://github.com/coltoneshaw/homedashboard/commit/45569e08eb6ebe1de8e5c3266c1fcee1dc662110))
* the busy mark is held one tick after the last first load finishes ([#750](https://github.com/coltoneshaw/homedashboard/issues/750)) ([29755b7](https://github.com/coltoneshaw/homedashboard/commit/29755b77fd4941a5599d523f4721e8896d0fd25a))
* the kid's days left in the month counts the days after today, as the family's tile does ([#790](https://github.com/coltoneshaw/homedashboard/issues/790)) ([4691c54](https://github.com/coltoneshaw/homedashboard/commit/4691c542e725a54f77ec9f2a201f4898f05af5e8))
* the load-again net counts only the app's own parse errors and says the browser may be the cause at the longest wait ([#768](https://github.com/coltoneshaw/homedashboard/issues/768)) ([099153a](https://github.com/coltoneshaw/homedashboard/commit/099153a42c5073c21f209fff2ab5052934112564))
* the sound card and frame take the theme's attention color; American spelling in comments ([#735](https://github.com/coltoneshaw/homedashboard/issues/735)) ([719f138](https://github.com/coltoneshaw/homedashboard/commit/719f1382b2f98ad6e9a17e9bcf5f36b10e056cfc))
* Themes buttons in one order, Seerr callout says it once, Rewards says None for no detail ([#761](https://github.com/coltoneshaw/homedashboard/issues/761)) ([8c2ee33](https://github.com/coltoneshaw/homedashboard/commit/8c2ee33775cb37861afba404e468f11b014a519d))


### Docs

* American spelling of canceled in web comments ([#787](https://github.com/coltoneshaw/homedashboard/issues/787)) ([66a6d5a](https://github.com/coltoneshaw/homedashboard/commit/66a6d5ad683b2de6a883f8b4d7778a14076eaa02))
* api.md says openapi.json is the list of routes, and where PATCH exists ([#725](https://github.com/coltoneshaw/homedashboard/issues/725)) ([193038d](https://github.com/coltoneshaw/homedashboard/commit/193038d3f5769cf271cd685cc6e3af56affb391c))
* kiosk setup guides for a Pi and a tablet ([#728](https://github.com/coltoneshaw/homedashboard/issues/728)) ([4ebcc97](https://github.com/coltoneshaw/homedashboard/commit/4ebcc97df2bae6be8eaaef575406b7d28e01ed30))
* the kiosk guide names the browser minimums, the too-old page and the reload after a fault ([#775](https://github.com/coltoneshaw/homedashboard/issues/775)) ([4a18f8a](https://github.com/coltoneshaw/homedashboard/commit/4a18f8a804cdd75e33ab93a7f16045900b3da7f2))
* the merge rule for a pull request in one Go module ([#732](https://github.com/coltoneshaw/homedashboard/issues/732)) ([8f0a36d](https://github.com/coltoneshaw/homedashboard/commit/8f0a36db2de59b6ec1d773e668aa2281f2137116))

## [0.10.0](https://github.com/coltoneshaw/homedashboard/compare/v0.9.0...v0.10.0) (2026-12-24)


### Features

* a board fits its window, page by page; pages with dots; Money first ([#600](https://github.com/coltoneshaw/homedashboard/issues/600)) ([8d35e8e](https://github.com/coltoneshaw/homedashboard/commit/8d35e8e4b4e9c6ba8019c9573acc00732169d405))
* a board sends a reader only the tiles they may see ([#667](https://github.com/coltoneshaw/homedashboard/issues/667)) ([c8fcf6c](https://github.com/coltoneshaw/homedashboard/commit/c8fcf6cebda7baeb23f4928ec6436be676210b9e))
* a Form can hold a repeated group of rows ([#658](https://github.com/coltoneshaw/homedashboard/issues/658)) ([3156529](https://github.com/coltoneshaw/homedashboard/commit/31565295efaa377e93bb8b3edeee175f2855bf56))
* a grown-up's page has the tile of what waits on a parent (My page) ([#673](https://github.com/coltoneshaw/homedashboard/issues/673)) ([95035d6](https://github.com/coltoneshaw/homedashboard/commit/95035d637ad2cbb010dcbda4f7ab7040ce1e9197))
* a kid's locked page says it is locked; arrange handles and Switch to faces at touch size (My page) ([#663](https://github.com/coltoneshaw/homedashboard/issues/663)) ([903ef54](https://github.com/coltoneshaw/homedashboard/commit/903ef544543e49b9481e9ef3097408829d0e8093))
* a list reads its visibility rules once, and every chain follows its module's tree ([#681](https://github.com/coltoneshaw/homedashboard/issues/681)) ([c5b5a00](https://github.com/coltoneshaw/homedashboard/commit/c5b5a0055222209a5391afa56647233a476610c4))
* a module can ask for a thing's audience when it makes it (kit.Show) ([#643](https://github.com/coltoneshaw/homedashboard/issues/643)) ([d01080b](https://github.com/coltoneshaw/homedashboard/commit/d01080b529b20975fb14e4e974eff2842abc5156))
* a notice says where it came from; a done to-do says who ticked it and when (My page) ([#679](https://github.com/coltoneshaw/homedashboard/issues/679)) ([b0200c4](https://github.com/coltoneshaw/homedashboard/commit/b0200c47e831d508405962d4aad3a0f67d2c8e8a))
* a parent copies a preset into a custom theme the server holds legible ([#642](https://github.com/coltoneshaw/homedashboard/issues/642)) ([d01080b](https://github.com/coltoneshaw/homedashboard/commit/d01080b529b20975fb14e4e974eff2842abc5156))
* a person's card opens their page from the face and name (Today) ([#645](https://github.com/coltoneshaw/homedashboard/issues/645)) ([c3f764d](https://github.com/coltoneshaw/homedashboard/commit/c3f764d9bc94283d38c6181b11266a8894ede0d9))
* a sibling's jobs are locked from canTick; race and My jobs lines from the server (Chores) ([#680](https://github.com/coltoneshaw/homedashboard/issues/680)) ([f79a3a4](https://github.com/coltoneshaw/homedashboard/commit/f79a3a46db248478395823e32370157c4016799a))
* a to-do says when and by whom it was done, and a notice on a person's list says where it came from (My page) ([#649](https://github.com/coltoneshaw/homedashboard/issues/649)) ([e96d163](https://github.com/coltoneshaw/homedashboard/commit/e96d16388c0e39fc3da9b1809566c36ad7829144))
* Admin, Meals edits a dinner's cook and get-ahead steps ([#654](https://github.com/coltoneshaw/homedashboard/issues/654)) ([481b22f](https://github.com/coltoneshaw/homedashboard/commit/481b22f586632fd81907d7ca3c0695f1da92b05f))
* an event's details say who sees it (Calendar) ([#688](https://github.com/coltoneshaw/homedashboard/issues/688)) ([1385589](https://github.com/coltoneshaw/homedashboard/commit/1385589a83173f069a57cc66418abadbb0fcc877))
* Calendar says when it is time to leave for an event ([#641](https://github.com/coltoneshaw/homedashboard/issues/641)) ([d01080b](https://github.com/coltoneshaw/homedashboard/commit/d01080b529b20975fb14e4e974eff2842abc5156))
* Calendar's stepped tiles return to today when the wall goes idle ([#640](https://github.com/coltoneshaw/homedashboard/issues/640)) ([65f1d30](https://github.com/coltoneshaw/homedashboard/commit/65f1d30cdb54dbf6e7df5179dadcaa34d8113944))
* Chores board says what is left today, who is ahead and who may tick; ticks keep their stars (Chores) ([#646](https://github.com/coltoneshaw/homedashboard/issues/646)) ([1ac13e8](https://github.com/coltoneshaw/homedashboard/commit/1ac13e8c3f90229404cb0dfc73c60a7c8b7474d6))
* Chores travel page and Add a trip form for parents ([#656](https://github.com/coltoneshaw/homedashboard/issues/656)) ([5b3f62b](https://github.com/coltoneshaw/homedashboard/commit/5b3f62b936697f8da1c47fe84feccb6e06e5abca))
* Fitness keeps each parent's plan, runs and lifts, and says who is on pace (Fitness) ([#651](https://github.com/coltoneshaw/homedashboard/issues/651)) ([d01080b](https://github.com/coltoneshaw/homedashboard/commit/d01080b529b20975fb14e4e974eff2842abc5156))
* Fitness reads each parent's Strava runs and lifts ([#692](https://github.com/coltoneshaw/homedashboard/issues/692)) ([9cdcf07](https://github.com/coltoneshaw/homedashboard/commit/9cdcf07a63a16930ddc5550ad34609dbb191ac05))
* Friday's film and its picker read and write the server; the last Movies sample data is gone (Movies) ([#631](https://github.com/coltoneshaw/homedashboard/issues/631)) ([bc01bd1](https://github.com/coltoneshaw/homedashboard/commit/bc01bd188d634399444adda04030fb37f310dfc3))
* goals follow a number another module keeps (Goals) ([#648](https://github.com/coltoneshaw/homedashboard/issues/648)) ([d01080b](https://github.com/coltoneshaw/homedashboard/commit/d01080b529b20975fb14e4e974eff2842abc5156))
* House camera pictures and the list of things that can ask for the PIN (House) ([#694](https://github.com/coltoneshaw/homedashboard/issues/694)) ([e30bd6f](https://github.com/coltoneshaw/homedashboard/commit/e30bd6f552213dffdf48755ca6ae138367295a1b))
* House server on Home Assistant, with a PIN a parent chooses per thing (House) ([#653](https://github.com/coltoneshaw/homedashboard/issues/653)) ([62a3339](https://github.com/coltoneshaw/homedashboard/commit/62a3339676e264c0fe11ac2abd0c1accd92acd80))
* made board names are cleaned and a person's page says when it is locked ([#647](https://github.com/coltoneshaw/homedashboard/issues/647)) ([1ba0c8b](https://github.com/coltoneshaw/homedashboard/commit/1ba0c8bdfa20293958a01b1b4901f1159039472d))
* make, name and remove a board (web) ([#650](https://github.com/coltoneshaw/homedashboard/issues/650)) ([daeed96](https://github.com/coltoneshaw/homedashboard/commit/daeed964a28f957711f0ee0b3693eb9112e01162))
* Meals get-ahead steps are to-dos ([#638](https://github.com/coltoneshaw/homedashboard/issues/638)) ([84be263](https://github.com/coltoneshaw/homedashboard/commit/84be2635bd4cec8731d5904ee46c31fbab25c929))
* Meals get-ahead steps tick on Tonight, the week and the dinner ([#687](https://github.com/coltoneshaw/homedashboard/issues/687)) ([364c2e9](https://github.com/coltoneshaw/homedashboard/commit/364c2e9c522645e9c8903f8b8acf8043d068998e))
* Meals keeps who cooks and the get-ahead steps on a recipe ([#627](https://github.com/coltoneshaw/homedashboard/issues/627)) ([e788e28](https://github.com/coltoneshaw/homedashboard/commit/e788e2842091fddf67f18f53efa3aaea4dee932c))
* Money says money in against money out, and asks a parent about quiet categories ([#644](https://github.com/coltoneshaw/homedashboard/issues/644)) ([d01080b](https://github.com/coltoneshaw/homedashboard/commit/d01080b529b20975fb14e4e974eff2842abc5156))
* Money tiles for what waits for a parent and what is coming up ([#637](https://github.com/coltoneshaw/homedashboard/issues/637)) ([f53737f](https://github.com/coltoneshaw/homedashboard/commit/f53737f355620a841eb2f11097c35e729ccf4831))
* put away and bring back a part of the year (Admin, Our year) ([#639](https://github.com/coltoneshaw/homedashboard/issues/639)) ([d2a3200](https://github.com/coltoneshaw/homedashboard/commit/d2a3200aa46ff9acf5626c7b6d418271871ac335))
* the boards behind the dock are fetched before they are opened ([#661](https://github.com/coltoneshaw/homedashboard/issues/661)) ([cdf3882](https://github.com/coltoneshaw/homedashboard/commit/cdf38828f1afdfa1394a93495ba016c31921a0ad))
* the dinner sheet adds what we need to the groceries ([#629](https://github.com/coltoneshaw/homedashboard/issues/629)) ([0c02b3d](https://github.com/coltoneshaw/homedashboard/commit/0c02b3ddee52205e88a912cfbf95a370a8d36908))
* the page title is the page's h1, a tile's label an h2, a big number no heading ([#669](https://github.com/coltoneshaw/homedashboard/issues/669)) ([020115a](https://github.com/coltoneshaw/homedashboard/commit/020115a900911709cc14dabd4100eba343927256))
* the Travel week says who does what after trips; the board sends the default stars; trips on the calendar can be hidden (Chores) ([#678](https://github.com/coltoneshaw/homedashboard/issues/678)) ([9771372](https://github.com/coltoneshaw/homedashboard/commit/9771372c0bb4ae5c13ecd44852f85332927e81d2))


### Fixes

* a hidden album, a module's raw settings and a former person's log stay with who may have them ([#665](https://github.com/coltoneshaw/homedashboard/issues/665)) ([a9071c3](https://github.com/coltoneshaw/homedashboard/commit/a9071c31969631e892464a3018869e6a0402c3f8))
* a module that is switched off offers nothing to other screens ([#676](https://github.com/coltoneshaw/homedashboard/issues/676)) ([def3625](https://github.com/coltoneshaw/homedashboard/commit/def36251fb702bc1fce09d6699aa8473135973fc))
* a real screen never draws the sample family, and a PIN lives for one call ([#686](https://github.com/coltoneshaw/homedashboard/issues/686)) ([f918865](https://github.com/coltoneshaw/homedashboard/commit/f918865d8f1fa6df4d914a474f7c2984b6fe3c32))
* a recipe with no servings says so; names are cleaned ([#630](https://github.com/coltoneshaw/homedashboard/issues/630)) ([b59b335](https://github.com/coltoneshaw/homedashboard/commit/b59b335a8bd1cf47acb2048206060ed4d9fd8404))
* accessibility of shared parts ([#659](https://github.com/coltoneshaw/homedashboard/issues/659)) ([8d2b269](https://github.com/coltoneshaw/homedashboard/commit/8d2b269bd09edd3bf74524fa1c75dbbab55841c7))
* Admin People keeps what the form does not edit ([#685](https://github.com/coltoneshaw/homedashboard/issues/685)) ([ddf6500](https://github.com/coltoneshaw/homedashboard/commit/ddf65003950072f88e3c1a6582d9b88c153433a6))
* Bring back sends once, and a chip tone is typed as the record it is ([#674](https://github.com/coltoneshaw/homedashboard/issues/674)) ([20a8c69](https://github.com/coltoneshaw/homedashboard/commit/20a8c69dc6f435fb29243d41484cdfb0e262fe90))
* Calendar's pressable rows are a touch tall and its parent buttons follow the platform rule ([#670](https://github.com/coltoneshaw/homedashboard/issues/670)) ([4197ca2](https://github.com/coltoneshaw/homedashboard/commit/4197ca2cf162958f68b1695abc6d62fbe34138df))
* canTick is who may tick, not whether the screen is locked ([#683](https://github.com/coltoneshaw/homedashboard/issues/683)) ([c05876c](https://github.com/coltoneshaw/homedashboard/commit/c05876c32329315d67d1ecd664dba64f30eb970c))
* Meals says who may tick a prep step, and small faults ([#693](https://github.com/coltoneshaw/homedashboard/issues/693)) ([8f73533](https://github.com/coltoneshaw/homedashboard/commit/8f7353320d2a9ca8405714ce8754b6519db39b39))
* Money says when a list is not yours to see; coming up is seeded ([#657](https://github.com/coltoneshaw/homedashboard/issues/657)) ([234f4e5](https://github.com/coltoneshaw/homedashboard/commit/234f4e5bcf7b9fae6b964f49eb57a37b329131c9))
* Money sends a group only to who may see it; one rule for owed accounts ([#682](https://github.com/coltoneshaw/homedashboard/issues/682)) ([ad3b3fe](https://github.com/coltoneshaw/homedashboard/commit/ad3b3fe3a60a4d5e6107e22fbebd98053091f768))
* Movies shows the Friday mark, and two small faults ([#662](https://github.com/coltoneshaw/homedashboard/issues/662)) ([26cf512](https://github.com/coltoneshaw/homedashboard/commit/26cf512c98cd19d2a0140ab8746e059912dbbf20))
* Movies tells a film Seerr cannot give from Seerr being down ([#655](https://github.com/coltoneshaw/homedashboard/issues/655)) ([bc0b313](https://github.com/coltoneshaw/homedashboard/commit/bc0b3133eed69e89a226ec7172bc12c289da07e9))
* Rewards' log matches what the family sees, and a former person is not named ([#690](https://github.com/coltoneshaw/homedashboard/issues/690)) ([513f015](https://github.com/coltoneshaw/homedashboard/commit/513f0154cab80f90943f41e0985f2fab6618a91a))
* saving a person in Admin keeps their sign-in name and whether they are active ([#666](https://github.com/coltoneshaw/homedashboard/issues/666)) ([3a8805a](https://github.com/coltoneshaw/homedashboard/commit/3a8805a04bbc2b3395d0bf9a515132cd28b65c62))
* the opened week and the day's columns read whole words at every width ([#652](https://github.com/coltoneshaw/homedashboard/issues/652)) ([b639fae](https://github.com/coltoneshaw/homedashboard/commit/b639fae7462c4aa16b3e5b0e541bdd7b43c79e05))
* the time and date fields' clear buttons have names ([#689](https://github.com/coltoneshaw/homedashboard/issues/689)) ([c8a14f2](https://github.com/coltoneshaw/homedashboard/commit/c8a14f28a0f91ca31f6a54e95d054ad8337c0c37))
* the two new Money tiles are in the server's widget list ([#708](https://github.com/coltoneshaw/homedashboard/issues/708)) ([91dafb5](https://github.com/coltoneshaw/homedashboard/commit/91dafb5cfc8ccf31ade69a753b2134191611fe4c))
* Today's browser test comments say what the card shows now ([#634](https://github.com/coltoneshaw/homedashboard/issues/634)) ([3852d9c](https://github.com/coltoneshaw/homedashboard/commit/3852d9cd88c40ee509e8627a734af990f3f0135e))


### Docs

* `docs/visibility.md` says how a group is held. ([ad3b3fe](https://github.com/coltoneshaw/homedashboard/commit/ad3b3fe3a60a4d5e6107e22fbebd98053091f768))

## [0.9.0](https://github.com/coltoneshaw/homedashboard/compare/v0.8.0...v0.9.0) (2026-12-24)


### Features

* a log entry says whether it is new for its owner (isNew) ([#609](https://github.com/coltoneshaw/homedashboard/issues/609)) ([6fa50ea](https://github.com/coltoneshaw/homedashboard/commit/6fa50ea7f1ca039764622279f8d677cf1096ed6f))
* a parent's PIN on the pad shows who is here at once (web) ([#601](https://github.com/coltoneshaw/homedashboard/issues/601)) ([4373dd5](https://github.com/coltoneshaw/homedashboard/commit/4373dd55702bdd2f06e1767d3ca66226ce29550c))
* a parent's PIN typed on the pad signs them in; their session stands behind saves ([#587](https://github.com/coltoneshaw/homedashboard/issues/587)) ([dc384d4](https://github.com/coltoneshaw/homedashboard/commit/dc384d4ffd81b85c3f1c3baab0ae0d7e84d25a9c))
* a person's Log sheet from the To do tile (My page) ([#603](https://github.com/coltoneshaw/homedashboard/issues/603)) ([cc10896](https://github.com/coltoneshaw/homedashboard/commit/cc1089698d34744f226aeacf30e79d604df762bb))
* a person's log, written by the platform (My page) ([#582](https://github.com/coltoneshaw/homedashboard/issues/582)) ([acc51c5](https://github.com/coltoneshaw/homedashboard/commit/acc51c5b218cd3b903515ee178250671d3a38ad3))
* a Seerr user maps to a person, so their requests show a face (Movies) ([#605](https://github.com/coltoneshaw/homedashboard/issues/605)) ([212b9c8](https://github.com/coltoneshaw/homedashboard/commit/212b9c8b7be22c803d63975f954755e3f13b5cf7))
* a set key reads as saved with Replace, and a new key or address is checked at once ([#588](https://github.com/coltoneshaw/homedashboard/issues/588)) ([d8c8a04](https://github.com/coltoneshaw/homedashboard/commit/d8c8a049f93f685106e2b9e3275575059fa6d48e))
* Admin, Meals lists the dinners from Mealie ([#617](https://github.com/coltoneshaw/homedashboard/issues/617)) ([526d3fe](https://github.com/coltoneshaw/homedashboard/commit/526d3fe6ce4b1b910e7f0d9d1951a5dd0194aa35))
* Admin, Movies maps each Seerr user to a person (Movies) ([#619](https://github.com/coltoneshaw/homedashboard/issues/619)) ([0451e25](https://github.com/coltoneshaw/homedashboard/commit/0451e252d3a00ec21088460c76b2825263c4273c))
* ingredient lines Mealie never parsed are read into amount, unit and name (Meals) ([#593](https://github.com/coltoneshaw/homedashboard/issues/593)) ([3710144](https://github.com/coltoneshaw/homedashboard/commit/3710144e28ee058a4ea8208f5acf74b19d5db49c))
* Meals adds a recipe's ingredients to the list ([#624](https://github.com/coltoneshaw/homedashboard/issues/624)) ([418a960](https://github.com/coltoneshaw/homedashboard/commit/418a9601a953c27909b0cd724c00647eedf3e70f))
* Meals stock routes ([#615](https://github.com/coltoneshaw/homedashboard/issues/615)) ([9c16a4b](https://github.com/coltoneshaw/homedashboard/commit/9c16a4ba565e73bfe053d9ebde63107502af852b))
* Movies Friday pick ([#618](https://github.com/coltoneshaw/homedashboard/issues/618)) ([bb352ec](https://github.com/coltoneshaw/homedashboard/commit/bb352ec472f38de1c6aae135e0ad2be94dcfdf16))
* Movies home, coming and waiting shelves read the server ([#597](https://github.com/coltoneshaw/homedashboard/issues/597)) ([411857c](https://github.com/coltoneshaw/homedashboard/commit/411857c211cc8b5b01506402fd6dc6cc4551e306))
* Movies parents say Yes or Not this one to a waiting film ([#607](https://github.com/coltoneshaw/homedashboard/issues/607)) ([d1d7fa5](https://github.com/coltoneshaw/homedashboard/commit/d1d7fa5b084383837d32bfd219409c65af292a0f))
* My day and What's next read the server's day ([#602](https://github.com/coltoneshaw/homedashboard/issues/602)) ([876bae3](https://github.com/coltoneshaw/homedashboard/commit/876bae3ff02e3a513bb1233f28bb87b4476382a2))
* one person's day: today's events and dinner (My page) ([#594](https://github.com/coltoneshaw/homedashboard/issues/594)) ([a18e702](https://github.com/coltoneshaw/homedashboard/commit/a18e70294a2398406a0c99b029f11bf3f13c9b73))
* signing in or out keeps the page and what is the same for everyone; no white wake ([#611](https://github.com/coltoneshaw/homedashboard/issues/611)) ([8934256](https://github.com/coltoneshaw/homedashboard/commit/89342561028b7c605a47db941369c158f1bae6b4))
* the card draws the answer to a key or address save and asks for no test of its own ([#612](https://github.com/coltoneshaw/homedashboard/issues/612)) ([f375b7e](https://github.com/coltoneshaw/homedashboard/commit/f375b7e98fa771b90e6fc98f6a65390197ed5ee8))
* the design gallery exists only on a dev build ([#596](https://github.com/coltoneshaw/homedashboard/issues/596)) ([fcdad91](https://github.com/coltoneshaw/homedashboard/commit/fcdad91345ae0eb328efa0f0d132a834e8202595)), refs [#240](https://github.com/coltoneshaw/homedashboard/issues/240)
* the stock screens read the server (Meals) ([#625](https://github.com/coltoneshaw/homedashboard/issues/625)) ([917eedb](https://github.com/coltoneshaw/homedashboard/commit/917eedb847fee1dbb4836a40851753624bd320ba))


### Fixes

* a goal container's dates can be cleared (PUT replaces it whole) ([#606](https://github.com/coltoneshaw/homedashboard/issues/606)) ([f4e2d62](https://github.com/coltoneshaw/homedashboard/commit/f4e2d62a14cc031f55fa61cf003b6154cab4f81a))
* a key or address save answers with the checked state (integrations follow-ups) ([#586](https://github.com/coltoneshaw/homedashboard/issues/586)) ([fba9f13](https://github.com/coltoneshaw/homedashboard/commit/fba9f130ba89ef2c59f1bb02c63e437c356e6edb))
* a person's whole list groups rows by when they are due and says what its number counts (My page) ([#626](https://github.com/coltoneshaw/homedashboard/issues/626)) ([6199d0b](https://github.com/coltoneshaw/homedashboard/commit/6199d0b9b8ca83f941d7d932534116738191374a))
* a request the browser cut off is not logged as a server error ([#613](https://github.com/coltoneshaw/homedashboard/issues/613)) ([e7f8d21](https://github.com/coltoneshaw/homedashboard/commit/e7f8d21e22d78523e698a1d00731fc411a3b1eb7))
* a signed-in kid is sent what Money shows everyone (visibility) ([#590](https://github.com/coltoneshaw/homedashboard/issues/590)) ([5d8aed9](https://github.com/coltoneshaw/homedashboard/commit/5d8aed9d805e75dd9faea2fda6cf2e35bc594091))
* calendar sounds lists only the calendars a reader may see ([#589](https://github.com/coltoneshaw/homedashboard/issues/589)) ([2937294](https://github.com/coltoneshaw/homedashboard/commit/2937294fe1687534d8a65897721f0cbca79575cb))
* Calendar's made-up gallery previews live apart from its live tiles ([#620](https://github.com/coltoneshaw/homedashboard/issues/620)) ([bb6cf5a](https://github.com/coltoneshaw/homedashboard/commit/bb6cf5aee24f13013256a64ad5a55ca151bec15e))
* changing a PIN takes its locks in the one order ([#622](https://github.com/coltoneshaw/homedashboard/issues/622)) ([073bedd](https://github.com/coltoneshaw/homedashboard/commit/073beddb477f5927d0d02bb7893a42decc7ea725))
* films Seerr cannot give are parked after three tries (Movies) ([#592](https://github.com/coltoneshaw/homedashboard/issues/592)) ([7929948](https://github.com/coltoneshaw/homedashboard/commit/79299481af4918f96cc1a84b19831cd095aad22d))
* the pad sign-in decides under the screen's lock; PIN side tests cover the film answers ([#604](https://github.com/coltoneshaw/homedashboard/issues/604)) ([9a14e2d](https://github.com/coltoneshaw/homedashboard/commit/9a14e2dd59bd8113153dc69a845d907b437e757e))
* the What's next title fits or ends in an ellipsis on a whole line ([#608](https://github.com/coltoneshaw/homedashboard/issues/608)) ([71baab2](https://github.com/coltoneshaw/homedashboard/commit/71baab25e82d940ae8349c79886a2be86e388753))


### Docs

* the example module shows one of everything ([#623](https://github.com/coltoneshaw/homedashboard/issues/623)) ([60249e4](https://github.com/coltoneshaw/homedashboard/commit/60249e41004a4a379ceb7a47dc3162aa62d4f551))

## [0.8.0](https://github.com/coltoneshaw/homedashboard/compare/v0.7.0...v0.8.0) (2026-12-23)


### Features

* a parent's yes or not this one approves or declines the ask in Seerr (Movies B6b) ([#579](https://github.com/coltoneshaw/homedashboard/issues/579)) ([5b67bde](https://github.com/coltoneshaw/homedashboard/commit/5b67bde457f98c2a1c91f2a2ce2aa49e2c7094ba))
* a person's To do tile and list sheet explain the number on their face ([#556](https://github.com/coltoneshaw/homedashboard/issues/556)) ([dbe65aa](https://github.com/coltoneshaw/homedashboard/commit/dbe65aa321611bf5666d7373d4314aadefcf8bbe))
* a waiting film says whether this reader may answer it (canAnswer) ([#583](https://github.com/coltoneshaw/homedashboard/issues/583)) ([03c8374](https://github.com/coltoneshaw/homedashboard/commit/03c8374852a392cb9e22ed5507c8cc9576818752))
* Admin's Set up form saves the address and the keys in one write ([#554](https://github.com/coltoneshaw/homedashboard/issues/554)) ([d1c326c](https://github.com/coltoneshaw/homedashboard/commit/d1c326c4e58474148b4c99f9bf82fa412f4cf220))
* asking for a film files a request in Seerr as the right user ([#557](https://github.com/coltoneshaw/homedashboard/issues/557)) ([b271236](https://github.com/coltoneshaw/homedashboard/commit/b271236f8be16179372106f878e03d083301a26b))
* Movies asking for a film from its sheet and a search row ([#580](https://github.com/coltoneshaw/homedashboard/issues/580)) ([9ed5f42](https://github.com/coltoneshaw/homedashboard/commit/9ed5f4223a337c2b7b6fe9fe151859549c92171b))
* Movies search reads the server ([#560](https://github.com/coltoneshaw/homedashboard/issues/560)) ([c886df4](https://github.com/coltoneshaw/homedashboard/commit/c886df40b24de9046040ee69c5f7ddb97452fea0))
* one Set up form for every integration, a card that says what is missing once ([#568](https://github.com/coltoneshaw/homedashboard/issues/568)) ([c47e003](https://github.com/coltoneshaw/homedashboard/commit/c47e0036ca84aeb92fc2cd9b4cfee91485445aac))
* the dinner picker shows each recipe's picture ([#576](https://github.com/coltoneshaw/homedashboard/issues/576)) ([3d69246](https://github.com/coltoneshaw/homedashboard/commit/3d69246e3cfaa6d2902d705682f338535f3e793e))
* the dinner sheet reads the recipe, and dinners show their picture ([#563](https://github.com/coltoneshaw/homedashboard/issues/563)) ([92dc8e4](https://github.com/coltoneshaw/homedashboard/commit/92dc8e43adf0a36beefa014ecd8b880b5816caea))
* the header folds to one row ([#559](https://github.com/coltoneshaw/homedashboard/issues/559)) ([a7bc66c](https://github.com/coltoneshaw/homedashboard/commit/a7bc66cfe9aa6a07d4275db13f1a563b8564b5a5))


### Fixes

* a face counts a notice once ([#569](https://github.com/coltoneshaw/homedashboard/issues/569)) ([8d10351](https://github.com/coltoneshaw/homedashboard/commit/8d10351ce1655647b01b7e3c5bb8d898fa301265))
* Meals follow-ups (a Mealie sync says what it read, a hint when nothing came, the stand-in true to 3.33.0) ([#581](https://github.com/coltoneshaw/homedashboard/issues/581)) ([63c1386](https://github.com/coltoneshaw/homedashboard/commit/63c1386425e8dba1a4c4999af188a084282add95))
* platform follow-ups (isLink on integration fields, optional settings fields, test limits) ([#574](https://github.com/coltoneshaw/homedashboard/issues/574)) ([d7b17f7](https://github.com/coltoneshaw/homedashboard/commit/d7b17f7d740247cde107380abdd02ee80e9c15c9))
* the person page has no Admin link of its own ([#573](https://github.com/coltoneshaw/homedashboard/issues/573)) ([5a3ee48](https://github.com/coltoneshaw/homedashboard/commit/5a3ee48673b94cba2d26575119ca3f8fadf57480))


### Performance

* answers stay fresh for 5 minutes and are kept for 30; who is here is never fresh ([#564](https://github.com/coltoneshaw/homedashboard/issues/564)) ([77116b9](https://github.com/coltoneshaw/homedashboard/commit/77116b98f3645ecb61350db9715799f7c9a1df45))
* goal tiles drawn together read their series in one request ([#575](https://github.com/coltoneshaw/homedashboard/issues/575)) ([8749193](https://github.com/coltoneshaw/homedashboard/commit/8749193ac1079833e6e2c768dc3411f9132447c3))

## [0.7.0](https://github.com/coltoneshaw/homedashboard/compare/v0.6.0...v0.7.0) (2026-12-23)


### Features

* a choice a parent made for a kid reads 'for Fi, by Alex' wherever it is listed ([#528](https://github.com/coltoneshaw/homedashboard/issues/528)) ([920aae0](https://github.com/coltoneshaw/homedashboard/commit/920aae0afc4cee9001cff45571eef880e3168407))
* a parent acting for a kid chooses a reward as the kid; a parent reads a kid's Money tiles on the kid's page ([#520](https://github.com/coltoneshaw/homedashboard/issues/520)) ([86ecf65](https://github.com/coltoneshaw/homedashboard/commit/86ecf65620ff82de33ea0e94354516a4c7365329))
* a parent picks the Immich album from a list in Admin and sees a preview ([#544](https://github.com/coltoneshaw/homedashboard/issues/544)) ([5eb6f32](https://github.com/coltoneshaw/homedashboard/commit/5eb6f3298c457a909a94eb443ec36d14637bb023))
* a parent picks the Immich album from a list in Admin and sees its photos first ([#558](https://github.com/coltoneshaw/homedashboard/issues/558)) ([71f1af4](https://github.com/coltoneshaw/homedashboard/commit/71f1af45f4d4f4fd963fe20824944f32f8271668))
* a person's list is the number on their face, grouped ([#542](https://github.com/coltoneshaw/homedashboard/issues/542)) ([e61b90e](https://github.com/coltoneshaw/homedashboard/commit/e61b90e86d42f4cf8754f7dac399aef4d2bcb242))
* Admin drops the box of variable names; two short lines say where a key comes from ([#553](https://github.com/coltoneshaw/homedashboard/issues/553)) ([22376cb](https://github.com/coltoneshaw/homedashboard/commit/22376cb5ebfc7968708c6ab869c4a9eee4fdfe65))
* Admin Integrations shows the redirect address, tests a connection and says how connecting ended ([#529](https://github.com/coltoneshaw/homedashboard/issues/529)) ([7993551](https://github.com/coltoneshaw/homedashboard/commit/7993551642c3c54f69d428f154636c5dea3e3912))
* Admin says what to do to set an integration up: OAuth help, test connection, where the browser lands, PIN on an address change ([#513](https://github.com/coltoneshaw/homedashboard/issues/513)) ([68697f6](https://github.com/coltoneshaw/homedashboard/commit/68697f681e06b40d23be229199db2c0048b3340c))
* Admin shows a pick the server waits for, with the server's sentence and a list to choose from ([#549](https://github.com/coltoneshaw/homedashboard/issues/549)) ([f994b1e](https://github.com/coltoneshaw/homedashboard/commit/f994b1e6152f726c6797359a969b924ff07f12a3))
* Goals parent buttons show at a bare wall, the save asks for a PIN ([#517](https://github.com/coltoneshaw/homedashboard/issues/517)) ([566394f](https://github.com/coltoneshaw/homedashboard/commit/566394fea1987aa808a0768eaacef8fc9c5ba633))
* Movies mirrors Seerr's requests: what is at home, on its way, waiting and declined ([#545](https://github.com/coltoneshaw/homedashboard/issues/545)) ([35ea298](https://github.com/coltoneshaw/homedashboard/commit/35ea29853a414343f11c066de15f81e6af4ddfb8))
* Movies New releases reads the server shelf with real posters ([#533](https://github.com/coltoneshaw/homedashboard/issues/533)) ([e4fb76f](https://github.com/coltoneshaw/homedashboard/commit/e4fb76f7217e9d43c440eb12ce6584e8d4ae9ca6))
* Movies New releases shelf, filled from Seerr ([#518](https://github.com/coltoneshaw/homedashboard/issues/518)) ([144f011](https://github.com/coltoneshaw/homedashboard/commit/144f011591cbaa4904db1b8c310b01d0faf14fb1))
* Movies search through Seerr, cut to what the reader may see ([#525](https://github.com/coltoneshaw/homedashboard/issues/525)) ([2ed9607](https://github.com/coltoneshaw/homedashboard/commit/2ed96078548f1ba71dbf7ac356f9ff28aa8e1d35))
* one read for many goal series ([#555](https://github.com/coltoneshaw/homedashboard/issues/555)) ([8464920](https://github.com/coltoneshaw/homedashboard/commit/8464920ccaa0a47ad24975a5942319c8d6450118))
* reads just after a tap or key count as activity for a PIN session ([#548](https://github.com/coltoneshaw/homedashboard/issues/548)) ([fcd375e](https://github.com/coltoneshaw/homedashboard/commit/fcd375ea3da811e3458fac8877a2f80880fc54ab))
* recipe pictures from Mealie, kept and served by us ([#538](https://github.com/coltoneshaw/homedashboard/issues/538)) ([e7f5822](https://github.com/coltoneshaw/homedashboard/commit/e7f5822fed156558066ab157048a3a980fdd49b6))
* the film sheet and its poster read the server ([#514](https://github.com/coltoneshaw/homedashboard/issues/514)) ([75ea628](https://github.com/coltoneshaw/homedashboard/commit/75ea628c7d7e8a5b4a7edde8ce0fc504d73e11c8))
* the first parent picks a color and a time zone when setting up ([#511](https://github.com/coltoneshaw/homedashboard/issues/511)) ([e6379cf](https://github.com/coltoneshaw/homedashboard/commit/e6379cfe7881f07c659e4c33f5dab781570aee65))
* the Groceries tile reads the server ([#539](https://github.com/coltoneshaw/homedashboard/issues/539)) ([fc6a57e](https://github.com/coltoneshaw/homedashboard/commit/fc6a57e7b8a6a60bb367ced67da041fa930d3223))
* the layout report counts a line cut under a fade, a cut scroll box and a tile foot under the dock; Star race and Jobs this week through FitList ([#519](https://github.com/coltoneshaw/homedashboard/issues/519)) ([91dddc8](https://github.com/coltoneshaw/homedashboard/commit/91dddc8b5fe1375fc61756e0add787c1062a79ee))


### Fixes

* a connected YNAB with several budgets waits for a pick instead of failing; integration enums are snake_case ([#543](https://github.com/coltoneshaw/homedashboard/issues/543)) ([79f896f](https://github.com/coltoneshaw/homedashboard/commit/79f896f682580db8580236cfd49457ea08be9746))
* a day card's dinner name has room for three lines ([#530](https://github.com/coltoneshaw/homedashboard/issues/530)) ([aa28fc1](https://github.com/coltoneshaw/homedashboard/commit/aa28fc12df8a6b7e8ef8e8ddb5c4cb0b9a0614ae))
* a film's detail is read from Seerr once however its readers meet ([#532](https://github.com/coltoneshaw/homedashboard/issues/532)) ([fecfaa5](https://github.com/coltoneshaw/homedashboard/commit/fecfaa51d00f65d0e33bfebdb56097e0f2fdf17b))
* a FitList's line sits under its last row ([#562](https://github.com/coltoneshaw/homedashboard/issues/562)) ([447ca01](https://github.com/coltoneshaw/homedashboard/commit/447ca014476dc70c621e74a24c0077d2c298e9cc))
* a gate step has a lock mark, the Over time chart has a height ([#522](https://github.com/coltoneshaw/homedashboard/issues/522)) ([e665697](https://github.com/coltoneshaw/homedashboard/commit/e6656975f49c9919f6aab36235dea3a3673d4650))
* a goal's sheet card is as tall as its content, the steps keep one row height ([#546](https://github.com/coltoneshaw/homedashboard/issues/546)) ([24a095b](https://github.com/coltoneshaw/homedashboard/commit/24a095b9f92a7cee2cc9c80d455c45406b4899e8))
* a goal's sheet lists every step, the lock sits after the step ([#527](https://github.com/coltoneshaw/homedashboard/issues/527)) ([a0fcffc](https://github.com/coltoneshaw/homedashboard/commit/a0fcffcfc73cae64bc271d5d8ad52235e49f9ec5))
* a kid refused another kid's Money sees one line, not a notice in every tile ([#547](https://github.com/coltoneshaw/homedashboard/issues/547)) ([75718ea](https://github.com/coltoneshaw/homedashboard/commit/75718ea538fd31079fc18816dc27c0be9568c3b0))
* a parent in Admin gets the PIN pad for a write that needs one ([#552](https://github.com/coltoneshaw/homedashboard/issues/552)) ([e357bcb](https://github.com/coltoneshaw/homedashboard/commit/e357bcbe770b91643acec233bbeed72eba5bc16c))
* a parent signed in goes straight to a kid's Money; the server answers who may read it ([#534](https://github.com/coltoneshaw/homedashboard/issues/534)) ([95ff78c](https://github.com/coltoneshaw/homedashboard/commit/95ff78c8052d5e091994612734544ec206328475))
* Connected. shows only when the server agrees the integration is connected ([#536](https://github.com/coltoneshaw/homedashboard/issues/536)) ([d211672](https://github.com/coltoneshaw/homedashboard/commit/d211672f3a1b6c91efa789eb22f28026d61f24a9))
* every page of a wall idles, Admin included ([#523](https://github.com/coltoneshaw/homedashboard/issues/523)) ([afa5a31](https://github.com/coltoneshaw/homedashboard/commit/afa5a31bf9ec5ea737e38eb08c3fb5a5c3afa666))
* kid Money tiles can be arranged: their widget ids fit the board scheme ([#531](https://github.com/coltoneshaw/homedashboard/issues/531)) ([720a3c0](https://github.com/coltoneshaw/homedashboard/commit/720a3c0e416d314d5096c58753eb9ddc88dfdb91))
* the browser test's evening server no longer sits on the next worker's port ([#537](https://github.com/coltoneshaw/homedashboard/issues/537)) ([8378c5d](https://github.com/coltoneshaw/homedashboard/commit/8378c5db9444892c5b03cf80717df741f25ee51d))
* the design gallery no longer says its content is sample ([#535](https://github.com/coltoneshaw/homedashboard/issues/535)) ([9055b65](https://github.com/coltoneshaw/homedashboard/commit/9055b65cbe79de29cd4e04dafeb5c092bd97af21))
* the idle wall waits for its first pictures and never shows an empty slot ([#516](https://github.com/coltoneshaw/homedashboard/issues/516)) ([2cba851](https://github.com/coltoneshaw/homedashboard/commit/2cba851ce0ac9122939fc8b2743b0e8c2f6e21ae))
* the Meals seed plans the whole week around today ([#524](https://github.com/coltoneshaw/homedashboard/issues/524)) ([f95ecea](https://github.com/coltoneshaw/homedashboard/commit/f95ecea8ea31abec99fff11539833268a5c88eea))


### Performance

* a page mounts only the open sheet, so closed sheets fetch nothing ([#550](https://github.com/coltoneshaw/homedashboard/issues/550)) ([2a71498](https://github.com/coltoneshaw/homedashboard/commit/2a714985ef315394784af6c6a4ecb596f8a74005))


### Docs

* ConnectionState.sample says what it means now ([#540](https://github.com/coltoneshaw/homedashboard/issues/540)) ([22d416e](https://github.com/coltoneshaw/homedashboard/commit/22d416e56fc8b14f8dea69285672c43286cae8e8))

## [0.6.0](https://github.com/coltoneshaw/homedashboard/compare/v0.5.0...v0.6.0) (2026-12-23)


### Features

* dock faces open pages; whoever is signed in sits in a pill beside Done; Pages becomes More ([#507](https://github.com/coltoneshaw/homedashboard/issues/507)) ([e860391](https://github.com/coltoneshaw/homedashboard/commit/e860391c82ee05fe4f76a0b4278c7ec63f8d8bfd))
* parents pick, change and clear a day's dinner ([#509](https://github.com/coltoneshaw/homedashboard/issues/509)) ([23fc94b](https://github.com/coltoneshaw/homedashboard/commit/23fc94ba6e7a55bcf4d9f36991ec240f01c0f3ff))


### Fixes

* a parent chooses rewards and reads Money for a kid at that kid's page ([#502](https://github.com/coltoneshaw/homedashboard/issues/502)) ([5183c99](https://github.com/coltoneshaw/homedashboard/commit/5183c99ed40507fadcfb973c4ef3110e462dfac4))
* a person's card shows only what the server sends; built-in sample cards gone ([#515](https://github.com/coltoneshaw/homedashboard/issues/515)) ([762f83e](https://github.com/coltoneshaw/homedashboard/commit/762f83e60cde3906f86562e74593305b6a26a8da))
* a PIN pad the platform opens sits above the dialog that asked for it ([#512](https://github.com/coltoneshaw/homedashboard/issues/512)) ([0cbc919](https://github.com/coltoneshaw/homedashboard/commit/0cbc919cc7fe4b13385d201ecc4d7ae44678fa44))
* Goals fits at every size: tiles give way a part at a time, checklists through FitList, labels never cut ([#481](https://github.com/coltoneshaw/homedashboard/issues/481)) ([23aa307](https://github.com/coltoneshaw/homedashboard/commit/23aa3071ec11decf452e6331abf179a408139f35))
* Quick to-dos and person cards through FitList, labels that wrap whole ([#482](https://github.com/coltoneshaw/homedashboard/issues/482)) ([9c9ed4d](https://github.com/coltoneshaw/homedashboard/commit/9c9ed4ddfc033e3ee948bee6781602989f2d8cf8))
* This week through FitList, one list on a narrow tile ([#487](https://github.com/coltoneshaw/homedashboard/issues/487)) ([657415d](https://github.com/coltoneshaw/homedashboard/commit/657415d12a9cc35ed7cd3739336e19312bff4713))


### Docs

* docs/api.md says the sentence a proxy parent with no linked person gets on a write that needs a doer. ([5183c99](https://github.com/coltoneshaw/homedashboard/commit/5183c99ed40507fadcfb973c4ef3110e462dfac4))

## [0.5.0](https://github.com/coltoneshaw/homedashboard/compare/v0.4.0...v0.5.0) (2026-12-23)


### Features

* a parent types an integration's key in Admin, kept sealed ([#495](https://github.com/coltoneshaw/homedashboard/issues/495)) ([fc1b93d](https://github.com/coltoneshaw/homedashboard/commit/fc1b93df6779a04750118c24b00b484ae1203ff4))
* a wall wakes from idle on Today ([#508](https://github.com/coltoneshaw/homedashboard/issues/508)) ([683f806](https://github.com/coltoneshaw/homedashboard/commit/683f806fb61faaf7413ac6e4483dd51f470ea331))
* Admin has a place in the dock ([#505](https://github.com/coltoneshaw/homedashboard/issues/505)) ([4fa3673](https://github.com/coltoneshaw/homedashboard/commit/4fa3673d56c05764f8862fc8d363b0a9d8f5fc64))
* Admin, Integrations shows each service's address and keys, and a parent types a key ([#504](https://github.com/coltoneshaw/homedashboard/issues/504)) ([ced0e36](https://github.com/coltoneshaw/homedashboard/commit/ced0e3650e5fd917952da6a5cb88e740c60e5185))
* dinner marks as words in one row, plain outline for days not planned yet ([#477](https://github.com/coltoneshaw/homedashboard/issues/477)) ([174d710](https://github.com/coltoneshaw/homedashboard/commit/174d710153e66cdfe9551becc67fd3f107730a29))
* Meals dinners, Dinner tonight and the week read the server plan ([#501](https://github.com/coltoneshaw/homedashboard/issues/501)) ([5c65ca4](https://github.com/coltoneshaw/homedashboard/commit/5c65ca453fbfdab71b1ac0cc1ba52c454768c1e5))
* Meals keeps a grocery list, and each planned day shows what is left to buy ([#498](https://github.com/coltoneshaw/homedashboard/issues/498)) ([dff1c41](https://github.com/coltoneshaw/homedashboard/commit/dff1c415a79b42d000399f64091af43c173a0500))
* Meals plans one dinner a day, with the dinner source behind it ([#492](https://github.com/coltoneshaw/homedashboard/issues/492)) ([cda703f](https://github.com/coltoneshaw/homedashboard/commit/cda703f1ee4e37b9de0fb62c293df31a450454d1))
* Movies answers one film and its poster, kept from Seerr ([#499](https://github.com/coltoneshaw/homedashboard/issues/499)) ([6770220](https://github.com/coltoneshaw/homedashboard/commit/6770220bdfc8e5bfc4e116065c067e3143228b25))
* Movies keeps films, the age rule, who sees which age and a 150 day purge ([#488](https://github.com/coltoneshaw/homedashboard/issues/488)) ([3d62f8b](https://github.com/coltoneshaw/homedashboard/commit/3d62f8b1d76f579862a2c8d1c3c409f5cae42ebc))
* the idle wall fills every slot from one deck of the whole album ([#503](https://github.com/coltoneshaw/homedashboard/issues/503)) ([5dd115a](https://github.com/coltoneshaw/homedashboard/commit/5dd115ac69b309f827bcd43df475d67fe6591979))


### Fixes

* Admin's page is sent to a parent only ([#489](https://github.com/coltoneshaw/homedashboard/issues/489)) ([f3242a5](https://github.com/coltoneshaw/homedashboard/commit/f3242a552b243cebff69a087db3a34ad3fc9c081))
* an idle slot whose photo goes away drops the old picture at once ([#497](https://github.com/coltoneshaw/homedashboard/issues/497)) ([3622d0c](https://github.com/coltoneshaw/homedashboard/commit/3622d0cd99a617a6b95918557662da1499708976))
* claim and setup keep the setup step across a reload, default to Browser on a phone, shorter words ([#494](https://github.com/coltoneshaw/homedashboard/issues/494)) ([bb6566c](https://github.com/coltoneshaw/homedashboard/commit/bb6566cc6b1186976da6a23bbe796567dbd79e7d))
* Everyone's day fits the hours to its tile, labels wrap whole or count in a named +N ([#493](https://github.com/coltoneshaw/homedashboard/issues/493)) ([67fc137](https://github.com/coltoneshaw/homedashboard/commit/67fc1378129de86d960835a5221576fd832c0b64))
* FitList keeps a floor of whole rows, and the layout report counts a list that shows no row ([#490](https://github.com/coltoneshaw/homedashboard/issues/490)) ([a207d12](https://github.com/coltoneshaw/homedashboard/commit/a207d12659ac8adf77edbfdb44690c74937bf9b5))
* six claim codes per address, quiet codes free their slot and come back, setup takes a color and a timezone ([#500](https://github.com/coltoneshaw/homedashboard/issues/500)) ([920983a](https://github.com/coltoneshaw/homedashboard/commit/920983a7d65fd4f8e056e6cdc00ed2c090cfbec8))

## [0.4.0](https://github.com/coltoneshaw/homedashboard/compare/v0.3.0...v0.4.0) (2026-12-23)


### Features

* FitList cardWidth, narrow cards for a picture with a title ([#468](https://github.com/coltoneshaw/homedashboard/issues/468)) ([2e2f487](https://github.com/coltoneshaw/homedashboard/commit/2e2f4874918d8da52a28551f93cb8a2643e9ebee))
* isWholeOnTap marks a clamp whose words are one press from whole ([#463](https://github.com/coltoneshaw/homedashboard/issues/463)) ([190ac43](https://github.com/coltoneshaw/homedashboard/commit/190ac43ca2b12cf39b52701b8c689c8ac724218b))
* Meals reads recipes from Mealie, with a stand-in Mealie ([#485](https://github.com/coltoneshaw/homedashboard/issues/485)) ([c8e541a](https://github.com/coltoneshaw/homedashboard/commit/c8e541a0d12d0ea2d6c0a00296928d6e28d745a4))
* meals recipes: tables, read routes and the sync's upsert ([#474](https://github.com/coltoneshaw/homedashboard/issues/474)) ([13df414](https://github.com/coltoneshaw/homedashboard/commit/13df414d49356d9364a703c30b7c876fed1b8646))
* Movies connects to Seerr, with a stand-in Seerr ([#478](https://github.com/coltoneshaw/homedashboard/issues/478)) ([ff54e94](https://github.com/coltoneshaw/homedashboard/commit/ff54e949ceec7162d0cbc13f38361a498fd200df))
* Movies sample data uses real family films ([#480](https://github.com/coltoneshaw/homedashboard/issues/480)) ([1f908f1](https://github.com/coltoneshaw/homedashboard/commit/1f908f15f1dee43be25606e43735d96b65043860))
* the + to add a job shows at a bare wall ([#469](https://github.com/coltoneshaw/homedashboard/issues/469)) ([ba7c8d9](https://github.com/coltoneshaw/homedashboard/commit/ba7c8d9f4cb26177e60d67aba058fd27668ae471))
* Up for grabs full screen says its name once and adds a job; one 'Who is it?' ([#484](https://github.com/coltoneshaw/homedashboard/issues/484)) ([c9343da](https://github.com/coltoneshaw/homedashboard/commit/c9343da169a3ac4bf14e16d3b359f6d8e4982d9a))


### Fixes

* attention words are a deeper coral that reads on every surface ([#483](https://github.com/coltoneshaw/homedashboard/issues/483)) ([b9335a5](https://github.com/coltoneshaw/homedashboard/commit/b9335a5067cec99ebaefb0a195eb6cfd863de606))
* Groceries through FitList, and a fade at the foot where it scrolls ([#470](https://github.com/coltoneshaw/homedashboard/issues/470)) ([8756751](https://github.com/coltoneshaw/homedashboard/commit/8756751a07ff01141382c17dc21c46c1ee655aad))
* idle reads an Immich album through the search, as Immich 3.3.5 and 4.0.1 need ([#486](https://github.com/coltoneshaw/homedashboard/issues/486)) ([9c88a76](https://github.com/coltoneshaw/homedashboard/commit/9c88a76ee6729b9a5dffdc5a3977339851270366))
* Movies shelves through FitList, whole poster titles, Friday tile fits at 320 ([#464](https://github.com/coltoneshaw/homedashboard/issues/464)) ([193b0c7](https://github.com/coltoneshaw/homedashboard/commit/193b0c7bb787e23b93bc91c349165e2108341b9d))
* Movies two-line poster titles, narrow cards on phones, no gap above the home shelf ([#475](https://github.com/coltoneshaw/homedashboard/issues/475)) ([3bbf856](https://github.com/coltoneshaw/homedashboard/commit/3bbf856b67c4adc4383adaf643243d290c0d6fcb))
* no 'Anyone' beside Up for grabs ([#479](https://github.com/coltoneshaw/homedashboard/issues/479)) ([68c3d93](https://github.com/coltoneshaw/homedashboard/commit/68c3d932e776d598b1202cefe6fba77d4813fe8e))

## [0.3.0](https://github.com/coltoneshaw/homedashboard/compare/v0.2.0...v0.3.0) (2026-12-23)


### Features

* a calmer Calendar: white tiles, a dark now line, plain month lines, dates in a pale band ([#418](https://github.com/coltoneshaw/homedashboard/issues/418)) ([70de00e](https://github.com/coltoneshaw/homedashboard/commit/70de00ec2e62d2f0ff1a00652a374ed6d31cfb4a))
* a done job row is gray and lighter ([#412](https://github.com/coltoneshaw/homedashboard/issues/412)) ([5eb0829](https://github.com/coltoneshaw/homedashboard/commit/5eb0829d1996407aec764f81721501da8ac62d46))
* a parent adds a job from a person's tile or Up for grabs ([#420](https://github.com/coltoneshaw/homedashboard/issues/420)) ([8fb3504](https://github.com/coltoneshaw/homedashboard/commit/8fb35046dd7cef381ecd5e886f298633eca0561e))
* a parent's PIN in X-Parent-Pin runs one write as the parent ([#419](https://github.com/coltoneshaw/homedashboard/issues/419)) ([8bf7402](https://github.com/coltoneshaw/homedashboard/commit/8bf7402b0f719715b73e8b61e96fe919281353a3))
* a refusal that a parent could undo says parent_needed ([#414](https://github.com/coltoneshaw/homedashboard/issues/414)) ([a0b6dee](https://github.com/coltoneshaw/homedashboard/commit/a0b6dee3e596ae5b4c9753d331d4cff055012064))
* a write only a parent may make asks for a parent's PIN and sends it once ([#425](https://github.com/coltoneshaw/homedashboard/issues/425)) ([81d56a2](https://github.com/coltoneshaw/homedashboard/commit/81d56a2315ad0be04fedb04c8d97a0665c976150))
* add, change and remove a person's to-dos ([#451](https://github.com/coltoneshaw/homedashboard/issues/451)) ([9848f9b](https://github.com/coltoneshaw/homedashboard/commit/9848f9be832f3ca7cf8b65a2809d94e814f4349c))
* add, edit and delete calendar events ([#440](https://github.com/coltoneshaw/homedashboard/issues/440)) ([8983a38](https://github.com/coltoneshaw/homedashboard/commit/8983a386a6ea158b570a895b22341a84d23abc69))
* add, edit and remove a plain to-do for a person ([#444](https://github.com/coltoneshaw/homedashboard/issues/444)) ([9649dd1](https://github.com/coltoneshaw/homedashboard/commit/9649dd17b38a58a27717ba84594855645faee9a5))
* Admin Rewards sets the spin cost, adjusts the bank, shows the ledger and refunds choices ([#399](https://github.com/coltoneshaw/homedashboard/issues/399)) ([9e54d2d](https://github.com/coltoneshaw/homedashboard/commit/9e54d2dbbefa58699a6b29476f379c018acba612))
* Admin, Tasks on the task routes ([#452](https://github.com/coltoneshaw/homedashboard/issues/452)) ([c6ace2e](https://github.com/coltoneshaw/homedashboard/commit/c6ace2e566735aa85759db6f354c6de5ce3999ca))
* back, next and Today on the Calendar's day and week tiles ([#461](https://github.com/coltoneshaw/homedashboard/issues/461)) ([514e14b](https://github.com/coltoneshaw/homedashboard/commit/514e14b6d27d9a16fbae515cfc145fa85c5a79de))
* Dinners this week starts tonight and opens in a sheet ([#462](https://github.com/coltoneshaw/homedashboard/issues/462)) ([4716932](https://github.com/coltoneshaw/homedashboard/commit/47169321e2e49123e098f581c2916b3ce896388e))
* FitList, one list part for a tile's list, a tile that fades at its foot, and Chores through it ([#458](https://github.com/coltoneshaw/homedashboard/issues/458)) ([aa2e602](https://github.com/coltoneshaw/homedashboard/commit/aa2e6029bb7665b832f0a79ebad74b017f80cceb))
* goal entries record who voided them ([#449](https://github.com/coltoneshaw/homedashboard/issues/449)) ([21ed6a3](https://github.com/coltoneshaw/homedashboard/commit/21ed6a36c3d57af48c54b69cee77c140c5568e97))
* integration failures and a full day of wrong PINs are told to parents only ([#441](https://github.com/coltoneshaw/homedashboard/issues/441)) ([28d3baf](https://github.com/coltoneshaw/homedashboard/commit/28d3baf149e254249902f412abd467f21de7ff54))
* notices have an audience, and a parents-only notice reaches only a parent ([#436](https://github.com/coltoneshaw/homedashboard/issues/436)) ([f882169](https://github.com/coltoneshaw/homedashboard/commit/f882169122e6a76f55637a5384bf8455bf8033e0))
* sample to-dos for the sample family ([#405](https://github.com/coltoneshaw/homedashboard/issues/405)) ([#446](https://github.com/coltoneshaw/homedashboard/issues/446)) ([029fca0](https://github.com/coltoneshaw/homedashboard/commit/029fca05e18e511f870ad40e427ddbdbb928f59d))
* tapping anywhere on Dinner tonight opens the recipe ([#424](https://github.com/coltoneshaw/homedashboard/issues/424)) ([282bade](https://github.com/coltoneshaw/homedashboard/commit/282badea125b91c1e67907c0f5362988e9417a8a))
* the add form says why no calendar takes an event ([#448](https://github.com/coltoneshaw/homedashboard/issues/448)) ([8c07b6d](https://github.com/coltoneshaw/homedashboard/commit/8c07b6d88e3a91ff61753d98ed45ed5373a076d0))
* the layout report fails sliced and hidden tile content and prints faults by page and size ([#455](https://github.com/coltoneshaw/homedashboard/issues/455)) ([06bee97](https://github.com/coltoneshaw/homedashboard/commit/06bee97b11cf97de62cca7425a10f479fc8d608e))
* the me module's to-dos on the real /todos routes ([#430](https://github.com/coltoneshaw/homedashboard/issues/430)) ([b73fbf3](https://github.com/coltoneshaw/homedashboard/commit/b73fbf38379de35f9ba37d661a19f477da0044f0))
* the opened week, back, next and Today, and overlapping events that fold ([#432](https://github.com/coltoneshaw/homedashboard/issues/432)) ([4179087](https://github.com/coltoneshaw/homedashboard/commit/4179087f6a10ff43bbaf6d5760364c9a5e0134e7))
* the rewards tile and the wheel on the real shop, with Undo ([#431](https://github.com/coltoneshaw/homedashboard/issues/431)) ([09343b7](https://github.com/coltoneshaw/homedashboard/commit/09343b7fcd5bd73f35585a6f597064254a263af1))
* undo a reward choice, and the shop says how many stars to go ([#421](https://github.com/coltoneshaw/homedashboard/issues/421)) ([94b5755](https://github.com/coltoneshaw/homedashboard/commit/94b5755a431bb6b6a9aae18202b6f2da0f7818d8))
* Undo on a reward choice follows the server's canUndo and undoUntil ([#442](https://github.com/coltoneshaw/homedashboard/issues/442)) ([1a8afb6](https://github.com/coltoneshaw/homedashboard/commit/1a8afb69e512c6ae0b3c9871d36a0d9797a7afd8))
* unlock PIN sign-in on a locked screen from Admin, Devices ([#433](https://github.com/coltoneshaw/homedashboard/issues/433)) ([bd587eb](https://github.com/coltoneshaw/homedashboard/commit/bd587eb09eeab65994a006a74573bfa17f874a42))
* Up for grabs reads and takes real grabs ([#435](https://github.com/coltoneshaw/homedashboard/issues/435)) ([d618ab7](https://github.com/coltoneshaw/homedashboard/commit/d618ab7a92c899f4803a2469e5e5d39271fcf450))


### Fixes

* a calendar says it can be written to only when adding will work ([#445](https://github.com/coltoneshaw/homedashboard/issues/445)) ([201d61a](https://github.com/coltoneshaw/homedashboard/commit/201d61a2f3af2de3cd090ad8f246f53609484538))
* a merged event says whose calendars in one line ([#466](https://github.com/coltoneshaw/homedashboard/issues/466)) ([12304a0](https://github.com/coltoneshaw/homedashboard/commit/12304a0bc43cb5ba7bbc09b2a7fda135626864a0))
* a parent's tick on a person's page credits that person ([#423](https://github.com/coltoneshaw/homedashboard/issues/423)) ([e4b420b](https://github.com/coltoneshaw/homedashboard/commit/e4b420bf4df54dd36f08fdd86cee4e5f34a3e081))
* a person's whole list shows every row ([#460](https://github.com/coltoneshaw/homedashboard/issues/460)) ([d86dda8](https://github.com/coltoneshaw/homedashboard/commit/d86dda8792e488307df1e072aae6c49d865c97df))
* a shared goal number's to-dos reach each owner's list and one tick closes them all ([#427](https://github.com/coltoneshaw/homedashboard/issues/427)) ([2b81001](https://github.com/coltoneshaw/homedashboard/commit/2b810012235286856d8b82e218f350453786537e))
* a test server with room for a big box; the two-undos test prints the server log on a bad answer ([#459](https://github.com/coltoneshaw/homedashboard/issues/459)) ([1688b6d](https://github.com/coltoneshaw/homedashboard/commit/1688b6d6a3afdc2298d2435049fa4315230b20bd))
* a tick, a job or a goal change tells the people list, so each N left updates ([#439](https://github.com/coltoneshaw/homedashboard/issues/439)) ([2981ff2](https://github.com/coltoneshaw/homedashboard/commit/2981ff299323d5143655ab9cdc00b464032a70e6))
* a write waiting for the parent's PIN pad settles when the pad goes away ([#429](https://github.com/coltoneshaw/homedashboard/issues/429)) ([c4a1267](https://github.com/coltoneshaw/homedashboard/commit/c4a1267d71cddf66ce768929ab778424cec93cfe))
* every answer about a screen carries its PIN lock, and unlocking a removed screen is a 404 ([#447](https://github.com/coltoneshaw/homedashboard/issues/447)) ([176d0cf](https://github.com/coltoneshaw/homedashboard/commit/176d0cfad83d3b83376c22ac18ecf0c271437e71))
* goals wording follow-ups, next by never past, entries credit the right person ([#417](https://github.com/coltoneshaw/homedashboard/issues/417)) ([c036342](https://github.com/coltoneshaw/homedashboard/commit/c03634262f33f221d8af9a7f205ba64b6e8aee62))
* Log credits the right person and says no in view; goal sheet and Our year agree with their tiles ([#416](https://github.com/coltoneshaw/homedashboard/issues/416)) ([37851ac](https://github.com/coltoneshaw/homedashboard/commit/37851ac570fec8bbc2cc9ad58367dbccc6e41d19))
* only a parent or a write token raises a notice, and nobody raises an admin one ([#443](https://github.com/coltoneshaw/homedashboard/issues/443)) ([d030da1](https://github.com/coltoneshaw/homedashboard/commit/d030da1bb9ba09b011899ba1f1a4792eb059e77e))
* Speakers wrap track and artist; Cameras fit a short tile ([#467](https://github.com/coltoneshaw/homedashboard/issues/467)) ([26500f4](https://github.com/coltoneshaw/homedashboard/commit/26500f4919583f8bec77ecd7f2049a807f8507dc))
* the bare wall that made a buy can take it back within 5 minutes ([#296](https://github.com/coltoneshaw/homedashboard/issues/296)) ([#438](https://github.com/coltoneshaw/homedashboard/issues/438)) ([20eae80](https://github.com/coltoneshaw/homedashboard/commit/20eae806930cedbbc982fa3525554eea3480e1bb))
* the live stream opens again when who the screen is changes ([#437](https://github.com/coltoneshaw/homedashboard/issues/437)) ([26819bf](https://github.com/coltoneshaw/homedashboard/commit/26819bfe2921ecac5bca2c448331b60b149ede90))
* Where the money went scales to its box at 2560 ([#465](https://github.com/coltoneshaw/homedashboard/issues/465)) ([4c03ec6](https://github.com/coltoneshaw/homedashboard/commit/4c03ec60804dbb5f4615e570383045bd76e9e2ee))
* wrong PINs count per screen in two windows that a kid's right PIN cannot reset ([#426](https://github.com/coltoneshaw/homedashboard/issues/426)) ([e2454a1](https://github.com/coltoneshaw/homedashboard/commit/e2454a18e44da9716e4081f3e2ec1eee045f66cf))


### Performance

* draw each sample picture once per process ([#422](https://github.com/coltoneshaw/homedashboard/issues/422)) ([1289dc4](https://github.com/coltoneshaw/homedashboard/commit/1289dc43988b3c5573a422dae186b93f9ac0e809))


### Docs

* `docs/api.md` has a new "Wrong PINs" section. ([e2454a1](https://github.com/coltoneshaw/homedashboard/commit/e2454a18e44da9716e4081f3e2ec1eee045f66cf))

## [0.2.0](https://github.com/coltoneshaw/homedashboard/compare/v0.1.0...v0.2.0) (2026-12-23)


### Features

* a parent changes who owns and who supports a goal ([#366](https://github.com/coltoneshaw/homedashboard/issues/366)) ([4cb9a36](https://github.com/coltoneshaw/homedashboard/commit/4cb9a36f3ea29fe04393ae5ce8bff344e30db9aa))
* a parent deletes a goal that has nothing logged ([#384](https://github.com/coltoneshaw/homedashboard/issues/384)) ([14f2709](https://github.com/coltoneshaw/homedashboard/commit/14f2709fb30e685319be29693a14848b6ebccaa0))
* a staging build on the stand-ins ([#309](https://github.com/coltoneshaw/homedashboard/issues/309)) ([c4210af](https://github.com/coltoneshaw/homedashboard/commit/c4210afaededdd5263497f125a4ceef54335ce62))
* add a screen with a code ([#293](https://github.com/coltoneshaw/homedashboard/issues/293)) ([2e210af](https://github.com/coltoneshaw/homedashboard/commit/2e210af2741a719c0325bdd0461203baedc91392))
* Add this screen says what to do and copies its code ([#319](https://github.com/coltoneshaw/homedashboard/issues/319)) ([ae5b3d6](https://github.com/coltoneshaw/homedashboard/commit/ae5b3d668e93774f361b81ec5895ea613927ff28))
* add, change and close a goal (G11b) ([#322](https://github.com/coltoneshaw/homedashboard/issues/322)) ([c1b705f](https://github.com/coltoneshaw/homedashboard/commit/c1b705f66f34dbd9433ff2a2bb1154d44f261b3c))
* Admin Chores reads and changes the real jobs ([#354](https://github.com/coltoneshaw/homedashboard/issues/354)) ([c4fe313](https://github.com/coltoneshaw/homedashboard/commit/c4fe313cd270865589c74c6f0e682c7da196f356))
* Admin Rewards reads and changes the real rewards ([#353](https://github.com/coltoneshaw/homedashboard/issues/353)) ([7afb44b](https://github.com/coltoneshaw/homedashboard/commit/7afb44b9060fb0bdb6e40eeaab4d47aacc02b907))
* an open screen picks up a new version by itself ([#335](https://github.com/coltoneshaw/homedashboard/issues/335)) ([c118b68](https://github.com/coltoneshaw/homedashboard/commit/c118b687c07bb628fe20baad4e826652ac9bbc9f))
* Board.savedAt and Goal.createdAt on the wire ([#385](https://github.com/coltoneshaw/homedashboard/issues/385)) ([224eb61](https://github.com/coltoneshaw/homedashboard/commit/224eb610ec99ace24b0b7ca907b77520c8d2ab15))
* Chores hooks and fixtures helper (CH1) ([#304](https://github.com/coltoneshaw/homedashboard/issues/304)) ([1c62653](https://github.com/coltoneshaw/homedashboard/commit/1c62653a1c47921799ec17c65ab6209d24d06f09))
* chores.bank on real data at 1x1 and 2x1 (CH7) ([#326](https://github.com/coltoneshaw/homedashboard/issues/326)) ([cee24dc](https://github.com/coltoneshaw/homedashboard/commit/cee24dcee49d844a471bdfb3b403a9dc762debda))
* chores.week on the chores board at 1x1, 2x1 and 2x2 (CH5) ([#321](https://github.com/coltoneshaw/homedashboard/issues/321)) ([a0de0b7](https://github.com/coltoneshaw/homedashboard/commit/a0de0b7f68360c858181d83c362d2c4c8bf7706a))
* compose deploy docs from the published image, try-out script, smoke test follow-ups ([#318](https://github.com/coltoneshaw/homedashboard/issues/318)) ([af56e75](https://github.com/coltoneshaw/homedashboard/commit/af56e7523f6122f607e1b28fc8e3e0b77c29759e))
* delete a goal made by mistake ([#382](https://github.com/coltoneshaw/homedashboard/issues/382)) ([710b194](https://github.com/coltoneshaw/homedashboard/commit/710b194ac07e73805b0e2ce5299fa8bcb504fc42))
* first-time setup with a code ([#313](https://github.com/coltoneshaw/homedashboard/issues/313)) ([8abc4a8](https://github.com/coltoneshaw/homedashboard/commit/8abc4a8915b14e51615933bc4098f2abf76b5c35))
* goals.all, goals.due and goals.activity list widgets ([#312](https://github.com/coltoneshaw/homedashboard/issues/312)) ([f9b6518](https://github.com/coltoneshaw/homedashboard/commit/f9b65184ebe0bd06cf7bc6a4b5ca49aa01568ff4))
* idle photos dim to a percent set by a parent ([#357](https://github.com/coltoneshaw/homedashboard/issues/357)) ([7f8931a](https://github.com/coltoneshaw/homedashboard/commit/7f8931a99697a7b5ab7aa6949173ce3aaf20c240))
* idle photos read an Immich album, with a stand-in Immich ([#349](https://github.com/coltoneshaw/homedashboard/issues/349)) ([f01d93c](https://github.com/coltoneshaw/homedashboard/commit/f01d93ca5bf5a36e244923336ff483afa952adff))
* idle photos server: sample photo source, list, image bytes, settings ([#343](https://github.com/coltoneshaw/homedashboard/issues/343)) ([ff0eeb6](https://github.com/coltoneshaw/homedashboard/commit/ff0eeb6df22e180b890bac76650a12a9a0e7304f))
* log and undo on goals (G11a) ([#323](https://github.com/coltoneshaw/homedashboard/issues/323)) ([c0d8fd0](https://github.com/coltoneshaw/homedashboard/commit/c0d8fd083b1447865a5b4f5799705cac7ecb3e2b))
* Meals day cards keep their picture at every width ([#325](https://github.com/coltoneshaw/homedashboard/issues/325)) ([5d00943](https://github.com/coltoneshaw/homedashboard/commit/5d0094363ccbdb0bcd50e2486023d2028d2fc852))
* my goals and kept goals read real data (G5) ([#302](https://github.com/coltoneshaw/homedashboard/issues/302)) ([d1b9860](https://github.com/coltoneshaw/homedashboard/commit/d1b98604b3c285265dd664097b9529e1be39f38c))
* my jobs and my stars read the chores board (CH3) ([#334](https://github.com/coltoneshaw/homedashboard/issues/334)) ([f22e576](https://github.com/coltoneshaw/homedashboard/commit/f22e57612dac974a7c07dabc4fc1f3d7e9c0ad9d))
* refuse to start on a schema newer than this build ([#305](https://github.com/coltoneshaw/homedashboard/issues/305)) ([ff85241](https://github.com/coltoneshaw/homedashboard/commit/ff852410a4f95567575374e80e587962263c0187))
* remove every sample mark from the screens ([#329](https://github.com/coltoneshaw/homedashboard/issues/329)) ([d7a91f3](https://github.com/coltoneshaw/homedashboard/commit/d7a91f36f7d84175e0b2579ce4605c6a2f0b1dea)), refs [#271](https://github.com/coltoneshaw/homedashboard/issues/271)
* spentThisWeek, spinLastGot, and adjust tells chores ([#301](https://github.com/coltoneshaw/homedashboard/issues/301)) ([c585199](https://github.com/coltoneshaw/homedashboard/commit/c58519956e7cda837cb78fa7202872789c66e70c))
* summary, note, streaks and dates widgets read real goals (G9) ([#317](https://github.com/coltoneshaw/homedashboard/issues/317)) ([cdd4694](https://github.com/coltoneshaw/homedashboard/commit/cdd4694a8ae4bff41da589f5e69515c8b5ca8927))
* Sunday reset and Money goals read the real goals ([#355](https://github.com/coltoneshaw/homedashboard/issues/355)) ([b2933ec](https://github.com/coltoneshaw/homedashboard/commit/b2933ec0364f1213864682ff5be158a5d10218de))
* the chore plan and the Travel page (server) ([#300](https://github.com/coltoneshaw/homedashboard/issues/300)) ([0bddd85](https://github.com/coltoneshaw/homedashboard/commit/0bddd85957c2d2f67d678253b19f2feccc540135))
* the goal sheet reads a real series and its entries (G7) ([#290](https://github.com/coltoneshaw/homedashboard/issues/290)) ([9dd3e19](https://github.com/coltoneshaw/homedashboard/commit/9dd3e19ffa022dcf458e257a059b24e986f5f78a))
* the idle photos flip, slide and drift ([#367](https://github.com/coltoneshaw/homedashboard/issues/367)) ([910b03f](https://github.com/coltoneshaw/homedashboard/commit/910b03f3c83ac1f789df35db168c6675e2f4f662))
* the idle wall shows a photo collage ([#348](https://github.com/coltoneshaw/homedashboard/issues/348)) ([3e86f77](https://github.com/coltoneshaw/homedashboard/commit/3e86f77f3001c966ed7b725d41460ca2c93c4d18))
* the one-goal widgets read real data (G10) ([#324](https://github.com/coltoneshaw/homedashboard/issues/324)) ([c08d5df](https://github.com/coltoneshaw/homedashboard/commit/c08d5dfe17fabf1a4ac930692f43c1b15f0e5d96))
* the person tile and Chores page on the board (CH2) ([#316](https://github.com/coltoneshaw/homedashboard/issues/316)) ([9089160](https://github.com/coltoneshaw/homedashboard/commit/90891604098a8b8de40c2e10ae56f1a2dee2b320))
* the star race tile on real data ([#401](https://github.com/coltoneshaw/homedashboard/issues/401)) ([640b44d](https://github.com/coltoneshaw/homedashboard/commit/640b44dfd9885106ecd3bc3b87a490d5b134d4a3))


### Fixes

* a closed goal shows the target it asked for and what was done ([#378](https://github.com/coltoneshaw/homedashboard/issues/378)) ([0759879](https://github.com/coltoneshaw/homedashboard/commit/075987957ba862537c14561a1a5228f066abc27c))
* a double tap sends once, and the PIN gates share one pad ([#342](https://github.com/coltoneshaw/homedashboard/issues/342)) ([1b8ef08](https://github.com/coltoneshaw/homedashboard/commit/1b8ef08cb5cd47cf3f4779c623a65a7f7991c8ad))
* a goal of any kind can be added, and Admin says why when it cannot ([#381](https://github.com/coltoneshaw/homedashboard/issues/381)) ([7bd67c8](https://github.com/coltoneshaw/homedashboard/commit/7bd67c815adeab47755822586dda3b6f43fbcfeb))
* a goal's chip takes its words and tone from the server ([#387](https://github.com/coltoneshaw/homedashboard/issues/387)) ([14e42f9](https://github.com/coltoneshaw/homedashboard/commit/14e42f9f6d4779376d0232855d22edf1efeba2a1))
* a measure reads its reading and where it is heading on every line ([#396](https://github.com/coltoneshaw/homedashboard/issues/396)) ([c98128c](https://github.com/coltoneshaw/homedashboard/commit/c98128c7c6a1cc94b1d451a0a1cc9daca5f51509))
* a new goal shows on an arranged Goals page ([#389](https://github.com/coltoneshaw/homedashboard/issues/389)) ([b53c8d7](https://github.com/coltoneshaw/homedashboard/commit/b53c8d7598c157e11bb2b3cb51a912d35cd7f3d0))
* a new goal shows on the Goals page; Our year, the sheet and the tiles read right ([#383](https://github.com/coltoneshaw/homedashboard/issues/383)) ([0fea4f7](https://github.com/coltoneshaw/homedashboard/commit/0fea4f710e6e126e330758fbf94aad73f6c24a00))
* a parent with no person may void an entry; making a goal needs a parent ([#347](https://github.com/coltoneshaw/homedashboard/issues/347)) ([adf2545](https://github.com/coltoneshaw/homedashboard/commit/adf2545385bbb6fad744bc9ed01dc52930e8d533))
* a read its reader dropped is not an error in the log ([#377](https://github.com/coltoneshaw/homedashboard/issues/377)) ([c6be80c](https://github.com/coltoneshaw/homedashboard/commit/c6be80c5ac8fd2f72ad2a718d2ae862066bc47db))
* a repeating goal shows its own target in a short first or last period ([#390](https://github.com/coltoneshaw/homedashboard/issues/390)) ([d93c5b4](https://github.com/coltoneshaw/homedashboard/commit/d93c5b451b80509cd44370655cc36e535cbc10c8))
* a to-do tick can say who it is for ([#411](https://github.com/coltoneshaw/homedashboard/issues/411)) ([51b3f76](https://github.com/coltoneshaw/homedashboard/commit/51b3f7676a9268d4660856350b99dd0adbe30868))
* a trip refuses an inactive stand-in, and travel follow-up tests ([#297](https://github.com/coltoneshaw/homedashboard/issues/297)) ([da38da3](https://github.com/coltoneshaw/homedashboard/commit/da38da359f3ac807fae7eb83b15c819e9398fc3c))
* Admin delete and add refusals stay in view, Admin Goals stacks on a phone, pillars list under their parents ([#391](https://github.com/coltoneshaw/homedashboard/issues/391)) ([2f0dcf8](https://github.com/coltoneshaw/homedashboard/commit/2f0dcf8edef1a85bd53f01e46289e2ebe9fc7349))
* Admin Devices reads and changes the real devices ([#344](https://github.com/coltoneshaw/homedashboard/issues/344)) ([6df0714](https://github.com/coltoneshaw/homedashboard/commit/6df07144dd0fb7fa0cf61d16c8300d15116d8d5c))
* Admin no longer offers webhooks that never fire ([#351](https://github.com/coltoneshaw/homedashboard/issues/351)) ([d3c7a5b](https://github.com/coltoneshaw/homedashboard/commit/d3c7a5b6963eee74dda14b9344b1e89b0ce77fa0))
* an enroll link with a damaged or missing code says so ([#333](https://github.com/coltoneshaw/homedashboard/issues/333)) ([e263c74](https://github.com/coltoneshaw/homedashboard/commit/e263c74509b0f4f5b1d8c4dc9c87de0b37be2513))
* an enroll link works on a locked screen; the command prints it alone on a line ([#331](https://github.com/coltoneshaw/homedashboard/issues/331)) ([1f8ec63](https://github.com/coltoneshaw/homedashboard/commit/1f8ec63656f6c298cbf1b5efcf238b0e3e3e8964))
* an open screen picks up a new version on every page and after a proxy error ([#364](https://github.com/coltoneshaw/homedashboard/issues/364)) ([39e25f5](https://github.com/coltoneshaw/homedashboard/commit/39e25f51675ba2fc9bc81d4b8c5cd01ef4c602ff))
* Arrange never turns on after a refusal, and the test server answers who can arrange ([#341](https://github.com/coltoneshaw/homedashboard/issues/341)) ([469962e](https://github.com/coltoneshaw/homedashboard/commit/469962e71ade14ebe1d2e3d63217ec849ffb4ba9))
* checklist tile shows its steps; gallery previews fit and are honest; phone goal sheet fits its content ([#393](https://github.com/coltoneshaw/homedashboard/issues/393)) ([b26c0b4](https://github.com/coltoneshaw/homedashboard/commit/b26c0b4b27c73e46e5d9243817cf58ab8971ae60))
* CLOCK_FIXED is refused unless APP_ENV is dev or test ([#362](https://github.com/coltoneshaw/homedashboard/issues/362)) ([b664bee](https://github.com/coltoneshaw/homedashboard/commit/b664bee4e48b2f80272e323b8426365eaa253d8c))
* goal sentences agree with the number beside them and name the right period ([#369](https://github.com/coltoneshaw/homedashboard/issues/369)) ([07f8799](https://github.com/coltoneshaw/homedashboard/commit/07f8799b0d0fcdd31c7ae25f289cfcb233043523))
* Goals reads in one column on a phone ([#365](https://github.com/coltoneshaw/homedashboard/issues/365)) ([27110ed](https://github.com/coltoneshaw/homedashboard/commit/27110ed4dfff5933eaf06e3a5a29ffe02f753746))
* idle photo nits from the [#343](https://github.com/coltoneshaw/homedashboard/issues/343) review ([#397](https://github.com/coltoneshaw/homedashboard/issues/397)) ([46017c0](https://github.com/coltoneshaw/homedashboard/commit/46017c0e68874c106b228b7a4f526144cd2f4b18))
* Meals tiles never overlap or cut their content at any width ([#314](https://github.com/coltoneshaw/homedashboard/issues/314)) ([3df6bca](https://github.com/coltoneshaw/homedashboard/commit/3df6bcabb7dad77d1ab3fa050ecc24c677d4f5d9))
* PIN set counts taken answers, locks PIN changes, money hides unseen categories ([#337](https://github.com/coltoneshaw/homedashboard/issues/337)) ([f87b52d](https://github.com/coltoneshaw/homedashboard/commit/f87b52d03d0b7bdfa925e59d55edbf481d5db809))
* PIN sign-ins no longer queue behind the throttle row while hashing ([#310](https://github.com/coltoneshaw/homedashboard/issues/310)) ([2664e21](https://github.com/coltoneshaw/homedashboard/commit/2664e210751b4783b0aeaa15e17dc3a0cf4dd1d8))
* same-network check and trusted proxy ranges behind a reverse proxy ([#330](https://github.com/coltoneshaw/homedashboard/issues/330)) ([675471c](https://github.com/coltoneshaw/homedashboard/commit/675471c435b050f3e2fcd47c94c24f72b6444e2a))
* sample photos are plain landscapes with no label ([#350](https://github.com/coltoneshaw/homedashboard/issues/350)) ([6f4ba5b](https://github.com/coltoneshaw/homedashboard/commit/6f4ba5b3804ece327db052cb4884944d9596ec83))
* Save sends once, Admin goal name opens its sheet, Admin list scrolls, big number words from the server ([#404](https://github.com/coltoneshaw/homedashboard/issues/404)) ([04ce405](https://github.com/coltoneshaw/homedashboard/commit/04ce405d0e3602220e45c8470a2ead939eaa58b8))
* schema refusals are store errors, not driver errors ([#360](https://github.com/coltoneshaw/homedashboard/issues/360)) ([fadb64a](https://github.com/coltoneshaw/homedashboard/commit/fadb64a2a775de3a8d727670f3e011984c7d4cd7))
* server sentences write dates month first ([#361](https://github.com/coltoneshaw/homedashboard/issues/361)) ([b1f1c68](https://github.com/coltoneshaw/homedashboard/commit/b1f1c68215a56a0f3bb165bf2da17a6801b8051e))
* shutdown ends only the event streams, requests in flight finish ([#340](https://github.com/coltoneshaw/homedashboard/issues/340)) ([3b7b73e](https://github.com/coltoneshaw/homedashboard/commit/3b7b73eeef59d2b4390d6779049a177f31b83b04))
* the dock is never cut off by the window ([#327](https://github.com/coltoneshaw/homedashboard/issues/327)) ([34706dd](https://github.com/coltoneshaw/homedashboard/commit/34706dd026611621977c404f8ee71a3013911451))
* the dock stays pinned to the bottom with nothing showing beneath it ([#306](https://github.com/coltoneshaw/homedashboard/issues/306)) ([1cf583b](https://github.com/coltoneshaw/homedashboard/commit/1cf583b7c5b2a8f8e0a344ee2b225781f7a257ff))
* the goals seed names its first pillar for what it is, and shows whole minutes ([#379](https://github.com/coltoneshaw/homedashboard/issues/379)) ([e33e675](https://github.com/coltoneshaw/homedashboard/commit/e33e67515660be89fccad5e3bf9961533167edb8))
* the pace and period refusals say what to do ([#380](https://github.com/coltoneshaw/homedashboard/issues/380)) ([253b676](https://github.com/coltoneshaw/homedashboard/commit/253b676f816909a147a3cc4c374a438532d97e82))
* tile text follows the tile's size and a row is never cut ([#358](https://github.com/coltoneshaw/homedashboard/issues/358)) ([d97a0a0](https://github.com/coltoneshaw/homedashboard/commit/d97a0a025ea2cf196311c0102391db0e10583f6a))
* tiles carry no Sample tag ([#307](https://github.com/coltoneshaw/homedashboard/issues/307)) ([4fe2c13](https://github.com/coltoneshaw/homedashboard/commit/4fe2c131376df697b41f1bd989f9229c5d7abe0a))
* Today's tiles never cut or truncate at any width ([#328](https://github.com/coltoneshaw/homedashboard/issues/328)) ([5628d0d](https://github.com/coltoneshaw/homedashboard/commit/5628d0d3d63cc3ff9c527155466567f354bc3bdb))
* trip stand-in set null, JSONB checks, two read indexes ([#363](https://github.com/coltoneshaw/homedashboard/issues/363)) ([71fdf19](https://github.com/coltoneshaw/homedashboard/commit/71fdf193051a7511575c1d481326cb4cc2e1ae26))
* Visibility draws the server's effective audience and always sends the pick ([#345](https://github.com/coltoneshaw/homedashboard/issues/345)) ([4f8ab53](https://github.com/coltoneshaw/homedashboard/commit/4f8ab53fc5dc887fa0b939a6013ba13555e1d53d))
* Visibility says what is in force, from the one rule the server applies ([#339](https://github.com/coltoneshaw/homedashboard/issues/339)) ([d0f2e6c](https://github.com/coltoneshaw/homedashboard/commit/d0f2e6cf39d27a0249d8d65254bffbe19852af83))
* wire tags say what the store accepts ([#359](https://github.com/coltoneshaw/homedashboard/issues/359)) ([82a9265](https://github.com/coltoneshaw/homedashboard/commit/82a92650e25a44b136dc8ccccccb5d9561c23f14))
* wire types extend the embedded input struct ([#299](https://github.com/coltoneshaw/homedashboard/issues/299)) ([9a8f1c7](https://github.com/coltoneshaw/homedashboard/commit/9a8f1c78446b44109b4e03f7531e51d9665f98f8))
* writes tell every screen that reads what they change ([#346](https://github.com/coltoneshaw/homedashboard/issues/346)) ([3bc99c8](https://github.com/coltoneshaw/homedashboard/commit/3bc99c89571353d29135bf067b8841bee92881c6))
* X-Forwarded-For entries with a port, and a README note on hidden client addresses ([#332](https://github.com/coltoneshaw/homedashboard/issues/332)) ([f9db140](https://github.com/coltoneshaw/homedashboard/commit/f9db140695215fa43fb20a59964033e892827772))


### Docs

* dead pointers, American spelling, no value-quoting store errors ([#375](https://github.com/coltoneshaw/homedashboard/issues/375)) ([73f0664](https://github.com/coltoneshaw/homedashboard/commit/73f066424cab812394d7f08dddb895ee88a75ea2))
* deploy path, upgrading notes and cutover ([#308](https://github.com/coltoneshaw/homedashboard/issues/308)) ([0d20740](https://github.com/coltoneshaw/homedashboard/commit/0d20740d56d71b95148ed2c6a3397ef99463601a))

## 0.1.0 (2026-12-22)


### Features

* a kid's own PIN ask at the wall before their Money ([#170](https://github.com/coltoneshaw/homedashboard/issues/170)) ([8fb640c](https://github.com/coltoneshaw/homedashboard/commit/8fb640c937bd5482441c6097b7c9d67996207d21))
* a parent paints the days and hours a tile, widget or view shows ([#125](https://github.com/coltoneshaw/homedashboard/issues/125)) ([6717d3e](https://github.com/coltoneshaw/homedashboard/commit/6717d3e89d81101af7432dbf71a906d5e6538cc8))
* a stand-in Google Calendar anyone can run ([#242](https://github.com/coltoneshaw/homedashboard/issues/242)) ([#249](https://github.com/coltoneshaw/homedashboard/issues/249)) ([749a192](https://github.com/coltoneshaw/homedashboard/commit/749a192f3e256eac6de154b8fc4c606abfa8d708))
* a stand-in YNAB anyone can run ([#242](https://github.com/coltoneshaw/homedashboard/issues/242)) ([#244](https://github.com/coltoneshaw/homedashboard/issues/244)) ([d547f5c](https://github.com/coltoneshaw/homedashboard/commit/d547f5cb3ab765ebd35f31262e997877d3746629))
* a tile declares its empty-state answers and the checklist test draws it against them (COL-190) ([#122](https://github.com/coltoneshaw/homedashboard/issues/122)) ([a71d2ba](https://github.com/coltoneshaw/homedashboard/commit/a71d2badf05d26f2dda260645b46dd381c812f0a))
* add a 150 px icon size and daylight bar colour tokens to shared/ds ([#99](https://github.com/coltoneshaw/homedashboard/issues/99)) ([f3c7d87](https://github.com/coltoneshaw/homedashboard/commit/f3c7d879506da3d90f5b47ae8209a6c598fa9ae6))
* Admin Goals and Our year on real data (G12) ([#283](https://github.com/coltoneshaw/homedashboard/issues/283)) ([9f5a76c](https://github.com/coltoneshaw/homedashboard/commit/9f5a76c0af42f674983689edbb8da65c82a5626c))
* boards a parent makes, names and removes (server) ([#101](https://github.com/coltoneshaw/homedashboard/issues/101)) ([155b09a](https://github.com/coltoneshaw/homedashboard/commit/155b09a5372a3c9d3b44f4ecc8b3b602b709addb))
* boards and tiles keep a schedule of days and hours ([#90](https://github.com/coltoneshaw/homedashboard/issues/90)) ([0e65ec5](https://github.com/coltoneshaw/homedashboard/commit/0e65ec5880e6a4cb35f3a65c1d7fcb4735a54dad))
* Calendar answer says whose Google calendar is not connected ([#192](https://github.com/coltoneshaw/homedashboard/issues/192)) ([012182b](https://github.com/coltoneshaw/homedashboard/commit/012182b4614ecc0ef9945413c7ed8403f98bb4b8))
* calendar event details say how it repeats, and a change can set how it repeats ([#106](https://github.com/coltoneshaw/homedashboard/issues/106)) ([471b10f](https://github.com/coltoneshaw/homedashboard/commit/471b10fad2465dca0c7ca575e1eb50056128a74d))
* Calendar event list carries the place, and health entries go out as Appointment ([#112](https://github.com/coltoneshaw/homedashboard/issues/112)) ([dc24855](https://github.com/coltoneshaw/homedashboard/commit/dc24855b2528087d48bdbfffebf620e2d1f4a15c))
* Calendar shows merged events and a rolling month ([#78](https://github.com/coltoneshaw/homedashboard/issues/78)) ([a944be6](https://github.com/coltoneshaw/homedashboard/commit/a944be61d02c751bec9c7569089992ee55bb4a83))
* Calendar shows the same event on two calendars once ([#76](https://github.com/coltoneshaw/homedashboard/issues/76)) ([2477439](https://github.com/coltoneshaw/homedashboard/commit/2477439ed2efba19511fd874927711c3de1433bd))
* category bars and day-by-day spending calendar in shared/ds ([#102](https://github.com/coltoneshaw/homedashboard/issues/102)) ([eaa8a95](https://github.com/coltoneshaw/homedashboard/commit/eaa8a9565a85e5114616dea7fb060dc728bce7f3))
* change a goal's owners and supporters ([#288](https://github.com/coltoneshaw/homedashboard/issues/288)) ([70fd1d1](https://github.com/coltoneshaw/homedashboard/commit/70fd1d12e044dbcf3fd640509def246809662670))
* chime card, timer tile with alarm, and sounds admin on the wall (COL-240) ([#124](https://github.com/coltoneshaw/homedashboard/issues/124)) ([cb7d963](https://github.com/coltoneshaw/homedashboard/commit/cb7d96319b194563f469de60ccdfe29994616a5f))
* chores jobs in Admin ([#254](https://github.com/coltoneshaw/homedashboard/issues/254)) ([d947511](https://github.com/coltoneshaw/homedashboard/commit/d947511039998e5183073e153fe5fe936be55c1c)), refs [#217](https://github.com/coltoneshaw/homedashboard/issues/217)
* chores travel: trips excuse or hand over jobs ([#284](https://github.com/coltoneshaw/homedashboard/issues/284)) ([2bf27d8](https://github.com/coltoneshaw/homedashboard/commit/2bf27d8c744dafb95f5ac51b9e71e132a047ed7d))
* claim a screen with a code (server) ([#276](https://github.com/coltoneshaw/homedashboard/issues/276)) ([85b9cc1](https://github.com/coltoneshaw/homedashboard/commit/85b9cc17b5a8cfe2941f7e8a082f1cb05ccbbc34))
* clock and weather tiles (web) (COL-220) ([#132](https://github.com/coltoneshaw/homedashboard/issues/132)) ([4bdd444](https://github.com/coltoneshaw/homedashboard/commit/4bdd4441d4a622d6c4e1ebcf9d8c95de0c9409f0))
* date and time pickers as shared form parts in @/shared/ds ([#199](https://github.com/coltoneshaw/homedashboard/issues/199)) ([e5ee69c](https://github.com/coltoneshaw/homedashboard/commit/e5ee69cbfbfbc94aa328e5fc6ab1f5b00cba4de4))
* drain on SIGTERM, SHUTDOWN_TIMEOUT, no proxy buffering on /events ([#275](https://github.com/coltoneshaw/homedashboard/issues/275)) ([debe42d](https://github.com/coltoneshaw/homedashboard/commit/debe42d7e74c54697601637e0ddfc43a3a15b130)), refs [#266](https://github.com/coltoneshaw/homedashboard/issues/266)
* first boot with a setup code (server) ([#292](https://github.com/coltoneshaw/homedashboard/issues/292)) ([22978b3](https://github.com/coltoneshaw/homedashboard/commit/22978b3b90e8085eda0391838405fe37aabe72ef))
* gallery previews for the Money tiles (COL-161) ([#245](https://github.com/coltoneshaw/homedashboard/issues/245)) ([85f9430](https://github.com/coltoneshaw/homedashboard/commit/85f94308474ee58e05ca4d56f157d9bd9ddb9d30))
* goals are a to-do source, ticked from Today (W2) ([#272](https://github.com/coltoneshaw/homedashboard/issues/272)) ([d70ccbf](https://github.com/coltoneshaw/homedashboard/commit/d70ccbf24ac1356a75d5d278eabd1d7213a308c9))
* Goals read contract test and the StepList, MarkRow and Trend parts (P4.0, P4.1) ([#51](https://github.com/coltoneshaw/homedashboard/issues/51)) ([7c84d0b](https://github.com/coltoneshaw/homedashboard/commit/7c84d0bff9fe9be9dfbdfd7848bcfeb6b80434bc))
* Goals read hooks, query keys and test fixtures (G1) ([#253](https://github.com/coltoneshaw/homedashboard/issues/253)) ([f86934d](https://github.com/coltoneshaw/homedashboard/commit/f86934d50c58bd3a339efd6aee71028e00c22008))
* Goals schema, seed and read API (Goals phase 3) ([#24](https://github.com/coltoneshaw/homedashboard/issues/24)) ([c3f54ee](https://github.com/coltoneshaw/homedashboard/commit/c3f54eea385ad49f9d68b580e360fcd7a84cf140))
* hide widgets whose connection is off from the wall and the gallery ([#107](https://github.com/coltoneshaw/homedashboard/issues/107)) ([c573480](https://github.com/coltoneshaw/homedashboard/commit/c57348026dc67f2bf23686e38dbcf9c9483a66e0))
* household place (Admin setting) and GET /api/v1/sun for the Clock (COL-219) ([#123](https://github.com/coltoneshaw/homedashboard/issues/123)) ([8a82fd2](https://github.com/coltoneshaw/homedashboard/commit/8a82fd29339ac288615dfc8cf1a3f26bc757e80b))
* household place in Admin settings, for the Clock's sunrise and sunset ([#147](https://github.com/coltoneshaw/homedashboard/issues/147)) ([76715ea](https://github.com/coltoneshaw/homedashboard/commit/76715eae9c0d83313104f2147d2f00de531b167b))
* Kubernetes manifests, k8s-check and deploy docs ([#273](https://github.com/coltoneshaw/homedashboard/issues/273)) ([3175672](https://github.com/coltoneshaw/homedashboard/commit/3175672ee6eff9bc238a0f3671451b0e40fed3d3))
* Leave times and Tomorrow's plan tiles on real server data (COL-344) ([#168](https://github.com/coltoneshaw/homedashboard/issues/168)) ([d82db0d](https://github.com/coltoneshaw/homedashboard/commit/d82db0d9b4964af6116995f714956298ed412d1e))
* log a goal entry and void one ([#257](https://github.com/coltoneshaw/homedashboard/issues/257)) ([b44d796](https://github.com/coltoneshaw/homedashboard/commit/b44d7964a9bb0884fa8f57e60f0ee85704b1d829))
* make, change and close a goal, and tick a step (W3) ([#265](https://github.com/coltoneshaw/homedashboard/issues/265)) ([91ae206](https://github.com/coltoneshaw/homedashboard/commit/91ae206a5f7ded50a97603f8c23aa5c1f9c96632))
* make, change, put away and bring back a goal container ([#267](https://github.com/coltoneshaw/homedashboard/issues/267)) ([ac1ffe3](https://github.com/coltoneshaw/homedashboard/commit/ac1ffe3f1db413d334aade2410c608c987b4529c))
* Money offers an account balance and spending to Goals through the typed contract ([#93](https://github.com/coltoneshaw/homedashboard/issues/93)) ([c6af645](https://github.com/coltoneshaw/homedashboard/commit/c6af645080ad09da92de2fc6779aea8ab53d2f54))
* Money sends a kid their own goal and spending money as shares ([#152](https://github.com/coltoneshaw/homedashboard/issues/152)) ([6ef5645](https://github.com/coltoneshaw/homedashboard/commit/6ef5645f21988dd2abda16efd30654b5d1910028))
* Money sends last month's shares, savings pace, goal forecasts and the biggest days (COL-393) ([#198](https://github.com/coltoneshaw/homedashboard/issues/198)) ([0c62a71](https://github.com/coltoneshaw/homedashboard/commit/0c62a71adda635ddcd79debd1b372ef075256984))
* Money sends real amounts to a parent signed in behind the PIN (COL-270) ([#129](https://github.com/coltoneshaw/homedashboard/issues/129)) ([ec813f1](https://github.com/coltoneshaw/homedashboard/commit/ec813f1da16f62bdae9b536b9be63a1438f4af26))
* Money sends spend per day, savings over time and spend share per category (COL-267) ([#111](https://github.com/coltoneshaw/homedashboard/issues/111)) ([86adc70](https://github.com/coltoneshaw/homedashboard/commit/86adc70d4ec1637785d207cfbaafe2c5c777e349))
* Money server side from [#40](https://github.com/coltoneshaw/homedashboard/issues/40) (tables, budget seam, service, API) ([#54](https://github.com/coltoneshaw/homedashboard/issues/54)) ([aa71f6c](https://github.com/coltoneshaw/homedashboard/commit/aa71f6c98c07c01ea0b4efc161a4e05c2b20ebc7))
* Money tiles drawn at each size on the approved Money size sheet (COL-162) ([#207](https://github.com/coltoneshaw/homedashboard/issues/207)) ([3bcd3cd](https://github.com/coltoneshaw/homedashboard/commit/3bcd3cd14f9f810f3e985848ea4093bd5b884524))
* Money tiles redrawn as approved (budget axis, fuller tiles, thicker bars) ([#248](https://github.com/coltoneshaw/homedashboard/issues/248)) ([1913e41](https://github.com/coltoneshaw/homedashboard/commit/1913e4180c9ff9e31fe1f1e7dfed15356c94c3c8))
* Money wall tiles from the version 7 board on real server data (COL-245) ([#109](https://github.com/coltoneshaw/homedashboard/issues/109)) ([cc203e5](https://github.com/coltoneshaw/homedashboard/commit/cc203e51bacaf3ad61fea169c4f6aa24e1551140))
* Money's Admin page on real server data (spending or building up, per category) ([#98](https://github.com/coltoneshaw/homedashboard/issues/98)) ([d78db1e](https://github.com/coltoneshaw/homedashboard/commit/d78db1e80c08ddb6205fe82ed916272d36aa1f6f))
* Money's spending offer on made-up data (P8.3, COL-96) ([#175](https://github.com/coltoneshaw/homedashboard/issues/175)) ([67aa1db](https://github.com/coltoneshaw/homedashboard/commit/67aa1db62db1e57e18bca7cea0623f16074ca04c))
* More for parents · PIN, the quiet line (P4.2, COL-51) ([#196](https://github.com/coltoneshaw/homedashboard/issues/196)) ([4efbc8c](https://github.com/coltoneshaw/homedashboard/commit/4efbc8c78cac72bee3116b54116a6d3566e63528))
* news headlines and stock prices behind seams (server) ([#97](https://github.com/coltoneshaw/homedashboard/issues/97)) ([9e1cb02](https://github.com/coltoneshaw/homedashboard/commit/9e1cb024724a68acc53ee72052e8206d45694db8))
* news headlines and stock prices tiles (web) (COL-226) ([#182](https://github.com/coltoneshaw/homedashboard/issues/182)) ([90d6a70](https://github.com/coltoneshaw/homedashboard/commit/90d6a70eec860e32dc8dfc86820e6ac509e718f6))
* Our year and its tile read real goal containers (G6) ([#261](https://github.com/coltoneshaw/homedashboard/issues/261)) ([24f7143](https://github.com/coltoneshaw/homedashboard/commit/24f71434bc42d519ba3ade0decb806ba58a4316b))
* phone type scale tokens used by the shared text parts below the phone breakpoint (COL-254) ([#136](https://github.com/coltoneshaw/homedashboard/issues/136)) ([560073c](https://github.com/coltoneshaw/homedashboard/commit/560073c04f98265c08108fe58fc5e14dc4e76d5c))
* quantities, scoring kernel, type registry and plug-in seam (Goals phase 2) ([#21](https://github.com/coltoneshaw/homedashboard/issues/21)) ([85fced2](https://github.com/coltoneshaw/homedashboard/commit/85fced28fdb196b5735e57877cff4adf6a5b57d7))
* releases run on the Raspberry Pi (arm64) ([#247](https://github.com/coltoneshaw/homedashboard/issues/247)) ([c0672af](https://github.com/coltoneshaw/homedashboard/commit/c0672afbfbd84b2e70292a97de99211a408e567c))
* rewards and star rules in Admin ([#259](https://github.com/coltoneshaw/homedashboard/issues/259)) ([a9972bf](https://github.com/coltoneshaw/homedashboard/commit/a9972bfdd9dfe1d193a4e7383db7fb1dafce894a))
* RSS and Yahoo clients for the news and stocks tiles (COL-416) ([#213](https://github.com/coltoneshaw/homedashboard/issues/213)) ([1e5a806](https://github.com/coltoneshaw/homedashboard/commit/1e5a806c6b994342fab3a045b7a637f034abf82a))
* shared list-row part, rows-by-size and count-and-noun helpers in shared/ds ([#83](https://github.com/coltoneshaw/homedashboard/issues/83)) ([cd4272a](https://github.com/coltoneshaw/homedashboard/commit/cd4272ac6d512a6b80fa70888cc48391de6724ed))
* shared platform parts every module can use (Goals phase 1) ([#22](https://github.com/coltoneshaw/homedashboard/issues/22)) ([1288758](https://github.com/coltoneshaw/homedashboard/commit/12887581ddbb288b04515791331b34b5cb7a799a))
* shared view switcher and period nav for page headers ([#95](https://github.com/coltoneshaw/homedashboard/issues/95)) ([e2a0a45](https://github.com/coltoneshaw/homedashboard/commit/e2a0a451b3ec16d448096f11a4989f92f8e1bd1f))
* sounds settings on the server ([#100](https://github.com/coltoneshaw/homedashboard/issues/100)) ([79193fc](https://github.com/coltoneshaw/homedashboard/commit/79193fc9ff82f096d4586e232f6763e3376a235d))
* spend stars ([#281](https://github.com/coltoneshaw/homedashboard/issues/281)) ([d33794e](https://github.com/coltoneshaw/homedashboard/commit/d33794e13eb659c3e2f50c9cdce5a9f34aaab05b))
* star race and done jobs ([#282](https://github.com/coltoneshaw/homedashboard/issues/282)) ([723af80](https://github.com/coltoneshaw/homedashboard/commit/723af804e959c6a2c065dc94987eca44da776797))
* the goal tile reads a real goal series (G3) ([#291](https://github.com/coltoneshaw/homedashboard/issues/291)) ([69a8e22](https://github.com/coltoneshaw/homedashboard/commit/69a8e2265fd821f783256c4d6ba2763d45ecc982))
* the Goals page and a person's goals read real data (G4) ([#295](https://github.com/coltoneshaw/homedashboard/issues/295)) ([8fdaf92](https://github.com/coltoneshaw/homedashboard/commit/8fdaf92574aed5d81a1694f17b9580c644a8160f))
* the kids Money screen matches the approved board (COL-306) ([#246](https://github.com/coltoneshaw/homedashboard/issues/246)) ([2e41520](https://github.com/coltoneshaw/homedashboard/commit/2e41520dd2c657e8503fdbad40520d6cfafb13a3))
* the kids' Money tiles on their own page ([#164](https://github.com/coltoneshaw/homedashboard/issues/164)) ([e527e91](https://github.com/coltoneshaw/homedashboard/commit/e527e910035b8581433a641999a722ef1fe38af3))
* the wall opens a PIN session for one named kid ([#151](https://github.com/coltoneshaw/homedashboard/issues/151)) ([b10e669](https://github.com/coltoneshaw/homedashboard/commit/b10e66962bafeea7001bb1e29fc798bb0aa2c146))
* the wall shows each tile only at its set times, and arranging shows the day ([#94](https://github.com/coltoneshaw/homedashboard/issues/94)) ([0764e5b](https://github.com/coltoneshaw/homedashboard/commit/0764e5bc9bec2e3b7fd1b3731cb6200ee97c28bc))
* the web half of the plug-in seam, goalOffers and goalTemplates (COL-84) ([#236](https://github.com/coltoneshaw/homedashboard/issues/236)) ([da2a531](https://github.com/coltoneshaw/homedashboard/commit/da2a531e24642af4ddc106b82186ae9c4cff45b6))
* tick a chore ([#274](https://github.com/coltoneshaw/homedashboard/issues/274)) ([f504e9e](https://github.com/coltoneshaw/homedashboard/commit/f504e9eabc934015747b197b61ca9d3d1491ea0b))
* Today serves leave times and tomorrow's plan from the calendar (server) ([#139](https://github.com/coltoneshaw/homedashboard/issues/139)) ([4ac656d](https://github.com/coltoneshaw/homedashboard/commit/4ac656db391a764e7be75fc1c3cbc2b84b959eb0))
* useFollowed returns loading, failed, nothing linked, gone or the value ([#82](https://github.com/coltoneshaw/homedashboard/issues/82)) ([a2a631f](https://github.com/coltoneshaw/homedashboard/commit/a2a631f36ea53011f74dd0446fb579115722f47c))
* weather reading for the tiles and sun times (server) ([#96](https://github.com/coltoneshaw/homedashboard/issues/96)) ([3f1c54d](https://github.com/coltoneshaw/homedashboard/commit/3f1c54da777dd8ae62023dfafdbb51892ebbe5a7))
* WidgetTile locked and not-shown states for 423 and 403 reads ([#84](https://github.com/coltoneshaw/homedashboard/issues/84)) ([2c3fd35](https://github.com/coltoneshaw/homedashboard/commit/2c3fd358b5f290385fe8e50c32e6e82da8d63748))
* WidgetTile not-connected state, with House and Movies moved onto it ([#85](https://github.com/coltoneshaw/homedashboard/issues/85)) ([8b3b21e](https://github.com/coltoneshaw/homedashboard/commit/8b3b21e8de1502e6a4db0869607282ed5994a3bf))


### Fixes

* a kid signed in is sent the Money page in the page list ([#255](https://github.com/coltoneshaw/homedashboard/issues/255)) ([0227d85](https://github.com/coltoneshaw/homedashboard/commit/0227d85c8a5f01d773919eb613eb0c888990dc8b))
* a kid's Money page asks only for the kid's read and board (COL-386) ([#200](https://github.com/coltoneshaw/homedashboard/issues/200)) ([7f087ed](https://github.com/coltoneshaw/homedashboard/commit/7f087edc8da7eebc95810ae59e724e4dd6758a35))
* a kid's Money screen says 'Back to everyone', as the picture does (COL-384) ([#183](https://github.com/coltoneshaw/homedashboard/issues/183)) ([6d7a672](https://github.com/coltoneshaw/homedashboard/commit/6d7a672416f82bd20f3a3c8eb75bd86ab2b6318e))
* a refresh in flight no longer overwrites a reconnected OAuth account ([#243](https://github.com/coltoneshaw/homedashboard/issues/243)) ([acc8b91](https://github.com/coltoneshaw/homedashboard/commit/acc8b91909ef4926ade449e45adc4d4fda704776))
* a seeded build shows its sample calendar and sample budget, marked as sample (COL-389) ([#201](https://github.com/coltoneshaw/homedashboard/issues/201)) ([fd1884d](https://github.com/coltoneshaw/homedashboard/commit/fd1884dd15861e5330deff4e93f4d9cb73234051))
* American spelling in Go strings, docs and README ([#268](https://github.com/coltoneshaw/homedashboard/issues/268)) ([7f9ff06](https://github.com/coltoneshaw/homedashboard/commit/7f9ff0646f7d35d1ece2c204c5e41722a23a3395))
* American spelling in the words on screen ([#269](https://github.com/coltoneshaw/homedashboard/issues/269)) ([2b373a8](https://github.com/coltoneshaw/homedashboard/commit/2b373a8283314720a825d3f3763a384e5af6aef4))
* an enrol link works once, and the browser that uses it gets a device token of its own ([#162](https://github.com/coltoneshaw/homedashboard/issues/162)) ([153ac90](https://github.com/coltoneshaw/homedashboard/commit/153ac9002e45439b281ebf80fa3983a7ded3e28e))
* app sample data uses made-up friends, trips and events ([#165](https://github.com/coltoneshaw/homedashboard/issues/165)) ([bcb0930](https://github.com/coltoneshaw/homedashboard/commit/bcb0930720a000b04762e2b31f8e213304f3fcec))
* balance the household guard message and refuse HOUSEHOLD_OK from MAKEFLAGS ([#110](https://github.com/coltoneshaw/homedashboard/issues/110)) ([4f40d79](https://github.com/coltoneshaw/homedashboard/commit/4f40d79e6fe106be47f05f6b817611eeb18cb265))
* boards fold without overlap or giant tiles ([#287](https://github.com/coltoneshaw/homedashboard/issues/287)) ([7d4775b](https://github.com/coltoneshaw/homedashboard/commit/7d4775b14e3d3af04892952bea707d956a9fe81e))
* Calendar merge and rolling month match the approved screens (COL-277) ([#134](https://github.com/coltoneshaw/homedashboard/issues/134)) ([e691aac](https://github.com/coltoneshaw/homedashboard/commit/e691aac0d280af8fbd587cca2a4c75e7d3cb6cd3))
* cap a wall row so a few tiles are not stretched to the screen height (COL-401) ([#212](https://github.com/coltoneshaw/homedashboard/issues/212)) ([a82f4d0](https://github.com/coltoneshaw/homedashboard/commit/a82f4d037c54b02b3f6a4611ee6b54ccf155dd18))
* clock gallery sample sets the period Now now requires ([#158](https://github.com/coltoneshaw/homedashboard/issues/158)) ([6d65a88](https://github.com/coltoneshaw/homedashboard/commit/6d65a882df4d1339c4087d3ac6a1e4308bb00684))
* close the two Makefile guard gaps from the [#41](https://github.com/coltoneshaw/homedashboard/issues/41) security review ([#87](https://github.com/coltoneshaw/homedashboard/issues/87)) ([19d3b84](https://github.com/coltoneshaw/homedashboard/commit/19d3b84fa40f09445a4ee5fe9ced86799efe0018))
* close two OAuth connect gaps from the YNAB security review ([#128](https://github.com/coltoneshaw/homedashboard/issues/128)) ([00e36c6](https://github.com/coltoneshaw/homedashboard/commit/00e36c67e4c73ba68317b997ceef5eb07a9d84e3))
* drain off in the dev loop, manifests wired to it, [#273](https://github.com/coltoneshaw/homedashboard/issues/273) nits ([#279](https://github.com/coltoneshaw/homedashboard/issues/279)) ([160b322](https://github.com/coltoneshaw/homedashboard/commit/160b322467d91710836ea336da4d71ff57056a1c))
* draw Money and stock amounts through Figure so the eye hides them (COL-396) ([#206](https://github.com/coltoneshaw/homedashboard/issues/206)) ([26a52f7](https://github.com/coltoneshaw/homedashboard/commit/26a52f7fbd5d05cdf081a711ef0a0e55f1219038))
* e2e smoke test checks the seeded calendars, not an empty list ([#92](https://github.com/coltoneshaw/homedashboard/issues/92)) ([98ab459](https://github.com/coltoneshaw/homedashboard/commit/98ab459dce40f10561907c973d4d601e64851a89))
* entry lists ignore archived goals when setting isMoreForParents (COL-347) ([#143](https://github.com/coltoneshaw/homedashboard/issues/143)) ([2a4c42e](https://github.com/coltoneshaw/homedashboard/commit/2a4c42e620063866deb54eaef3430a7d2ff61af2))
* entry lists' isMoreForParents no longer follows the reader's range and person filters ([#140](https://github.com/coltoneshaw/homedashboard/issues/140)) ([5271e1a](https://github.com/coltoneshaw/homedashboard/commit/5271e1afe8880cba83ab4c3fd7e52fc194fcdd13))
* event stream tests no longer share one ping interval ([#117](https://github.com/coltoneshaw/homedashboard/issues/117)) ([dd1a418](https://github.com/coltoneshaw/homedashboard/commit/dd1a41814a512979f1cf23902d3447d6d2c546f0))
* follow-ups from the goal and container reviews ([#277](https://github.com/coltoneshaw/homedashboard/issues/277)) ([e5149fb](https://github.com/coltoneshaw/homedashboard/commit/e5149fb84f2a793d5076d3cb673c896d4a8e5f99))
* Goals page on the phone has plain family tiles, 14px badges and a More menu (COL-392) ([#214](https://github.com/coltoneshaw/homedashboard/issues/214)) ([3a49d89](https://github.com/coltoneshaw/homedashboard/commit/3a49d89720dd1c7a6bd4d8e1f19c3eb1d39e995e))
* harden outside OAuth token calls ([#70](https://github.com/coltoneshaw/homedashboard/issues/70)) ([2c6d3ab](https://github.com/coltoneshaw/homedashboard/commit/2c6d3ab8754de418b957123c01121f21737dcda9))
* household-check refuses any variable, --eval or MAKEFILES from the environment (COL-325) ([#130](https://github.com/coltoneshaw/homedashboard/issues/130)) ([9a67224](https://github.com/coltoneshaw/homedashboard/commit/9a672244afccdfecf402eaac31a35b23b31e0c32))
* Leave times size, day strip colours and Tomorrow's plan columns match the schedule pictures ([#126](https://github.com/coltoneshaw/homedashboard/issues/126)) ([38e4d4e](https://github.com/coltoneshaw/homedashboard/commit/38e4d4e66190eb7b5da578cc805af323495f194d))
* main is red: the clock tile sample has no period (COL-357) ([#160](https://github.com/coltoneshaw/homedashboard/issues/160)) ([23630e9](https://github.com/coltoneshaw/homedashboard/commit/23630e935dc447edad2d03592c25cd867b8a0432))
* Make it last tile keeps its big words together at laptop size (COL-366) ([#172](https://github.com/coltoneshaw/homedashboard/issues/172)) ([9fa7d26](https://github.com/coltoneshaw/homedashboard/commit/9fa7d26f8076aadedd2c0de8ad6603265dc9c0cf))
* merge queue judges the PR's own checks and approves the held CI run after a branch update ([#104](https://github.com/coltoneshaw/homedashboard/issues/104)) ([39f1be2](https://github.com/coltoneshaw/homedashboard/commit/39f1be2f739ef284da4fe622606545844bf9d277))
* Money tiles hold at every width, and a kid is not offered the parents tiles ([#294](https://github.com/coltoneshaw/homedashboard/issues/294)) ([8b5a0c5](https://github.com/coltoneshaw/homedashboard/commit/8b5a0c594e6bcad4c4c514f557f9d4e50d3a07ec))
* Money year tile has tests for loading, error and gone (COL-165) ([#195](https://github.com/coltoneshaw/homedashboard/issues/195)) ([830e4b7](https://github.com/coltoneshaw/homedashboard/commit/830e4b76d1a15572f986941f14a3a734e55924f9))
* Money's balance offer matches P8.2: Invalid and Refuse, spec names, worked-back tests (COL-95) ([#173](https://github.com/coltoneshaw/homedashboard/issues/173)) ([1225db8](https://github.com/coltoneshaw/homedashboard/commit/1225db8b129e3ab526d8704646a32c540a22e2d4))
* Money's goal offers lock their audience to parents ([#113](https://github.com/coltoneshaw/homedashboard/issues/113)) ([0bd973b](https://github.com/coltoneshaw/homedashboard/commit/0bd973bd65823d0a612fdb82ee0e3c6f8fee4d33))
* progress bars, tracks and segments 6 px tall at most in shared/ds ([#108](https://github.com/coltoneshaw/homedashboard/issues/108)) ([b2c82bc](https://github.com/coltoneshaw/homedashboard/commit/b2c82bc098a426d5a439d53482c5743eaec39145))
* sample pages show this week and today, and say they are sample data (COL-324) ([#167](https://github.com/coltoneshaw/homedashboard/issues/167)) ([cc86c19](https://github.com/coltoneshaw/homedashboard/commit/cc86c19ea8f5453af54cc9bab0f0687553f49a38))
* send API answers with Cache-Control: no-store (COL-327) ([#131](https://github.com/coltoneshaw/homedashboard/issues/131)) ([ddf427a](https://github.com/coltoneshaw/homedashboard/commit/ddf427a32f245e967fe137c51203737624e1dcc8))
* shared tile, list-row and header parts cut long text with an ellipsis; the dock is one row at 390 px (COL-255) ([#150](https://github.com/coltoneshaw/homedashboard/issues/150)) ([ec686d1](https://github.com/coltoneshaw/homedashboard/commit/ec686d1c7bb0b4b41139599f2e6ba3fb6aee82ff))
* sounds cards and alarm tile match the approved COL-128 design (COL-365) ([#176](https://github.com/coltoneshaw/homedashboard/issues/176)) ([7b0b7c0](https://github.com/coltoneshaw/homedashboard/commit/7b0b7c07b0215553d29c58bbb49ef61dcd6f6708))
* the buys-this-week pills are drawn about 1rem tall, not as hairlines (COL-382) ([#210](https://github.com/coltoneshaw/homedashboard/issues/210)) ([b3525d4](https://github.com/coltoneshaw/homedashboard/commit/b3525d485e270046acf159c3929fdf11ec1cefbd))
* the buys-this-week tile draws pills with the weekday letters underneath (COL-382) ([#193](https://github.com/coltoneshaw/homedashboard/issues/193)) ([a169977](https://github.com/coltoneshaw/homedashboard/commit/a1699770dee1819e02465bc3286fc6588fc9d661))
* the days-left tile draws one pill per day left (COL-381) ([#189](https://github.com/coltoneshaw/homedashboard/issues/189)) ([a131724](https://github.com/coltoneshaw/homedashboard/commit/a1317249c57af045e9d08d4d53fe4a4a360c68f2))
* the dock fits every tab at laptop size (COL-404) ([#208](https://github.com/coltoneshaw/homedashboard/issues/208)) ([199c2ed](https://github.com/coltoneshaw/homedashboard/commit/199c2ed8c32e3f12e68d7db342bb187723871a4f))
* the dock holds at every width ([#285](https://github.com/coltoneshaw/homedashboard/issues/285)) ([4c46e02](https://github.com/coltoneshaw/homedashboard/commit/4c46e02ae0ba4ee24c514daea08c51277bd820d9))
* the dock's right-edge fade turns off at the end of the row (COL-362) ([#166](https://github.com/coltoneshaw/homedashboard/issues/166)) ([caa5b6c](https://github.com/coltoneshaw/homedashboard/commit/caa5b6cd94028fd3c38a0257e1d09547c03260c9))
* the empty-page notice names only connections Admin can set up; join the states row to the route table (COL-337) ([#146](https://github.com/coltoneshaw/homedashboard/issues/146)) ([8c7a1e9](https://github.com/coltoneshaw/homedashboard/commit/8c7a1e971e670703f5a161f1b2aafc107c46a19f))
* the enrol link opens a page that enrols the device, and / opens the wall (COL-323) ([#156](https://github.com/coltoneshaw/homedashboard/issues/156)) ([db7f71f](https://github.com/coltoneshaw/homedashboard/commit/db7f71f3b0eca20c5549631557ce6759ac6e3b6a))
* the goal month strip shows all twelve months at 390 px (COL-351) ([#154](https://github.com/coltoneshaw/homedashboard/issues/154)) ([d4325c7](https://github.com/coltoneshaw/homedashboard/commit/d4325c7821d2d5b4775965a5aa9618b89011e6b5))
* the goal ring on a kid's Money screen draws its progress arc dark (COL-379) ([#187](https://github.com/coltoneshaw/homedashboard/issues/187)) ([4bab47e](https://github.com/coltoneshaw/homedashboard/commit/4bab47e46bec1aceb86d7160dbda260ea5c15a59))
* the Goals year, Sunday reset, stock and Money goals say they are sample data ([#178](https://github.com/coltoneshaw/homedashboard/issues/178)) ([4ddc284](https://github.com/coltoneshaw/homedashboard/commit/4ddc28445fd9a9d01377b3e4491ae27e608e884e))
* the kid's PIN ask draws the page frame dimmed behind it ([#194](https://github.com/coltoneshaw/homedashboard/issues/194)) ([07d4498](https://github.com/coltoneshaw/homedashboard/commit/07d44981f1a52fc6afe2081d5ce8a31ef7b8aa01))
* the page header clock reads 7:30 at 19:30 ([#141](https://github.com/coltoneshaw/homedashboard/issues/141)) ([f5bf245](https://github.com/coltoneshaw/homedashboard/commit/f5bf24571d24ea1de9fbcdf96df9ef57608381e6))
* the parent amounts test uses the Fi and Alex personas, so main is green again ([#149](https://github.com/coltoneshaw/homedashboard/issues/149)) ([50bf38f](https://github.com/coltoneshaw/homedashboard/commit/50bf38f13b1d979d489289d43c9db480fab570b3))
* the phone calendar month shows all seven days, and its sheet is shot after the fade (COL-352) ([#197](https://github.com/coltoneshaw/homedashboard/issues/197)) ([ea57b03](https://github.com/coltoneshaw/homedashboard/commit/ea57b03fbb64daa457a621fcbabaae6e678b0f1d))
* the sample kids have a PIN, so a kid's Money page can be opened after a seed ([#180](https://github.com/coltoneshaw/homedashboard/issues/180)) ([f39e28f](https://github.com/coltoneshaw/homedashboard/commit/f39e28f1ffc9c7825d2d4cf2e29990da4f304fad))
* the saving streak tile draws plain pills for unsaved months (COL-380) ([#190](https://github.com/coltoneshaw/homedashboard/issues/190)) ([b9922a0](https://github.com/coltoneshaw/homedashboard/commit/b9922a0451f0c2ae4a8b0f9a6f8e79791e247f56))
* the seed connects nobody's Google calendar, so a seeded build says its calendar is sample ([#232](https://github.com/coltoneshaw/homedashboard/issues/232)) ([fd74597](https://github.com/coltoneshaw/homedashboard/commit/fd74597ce7f9e3227a417b34ed62f156ebc2b9b4))
* the seed family uses the Alex, Jo, Fi and Wren personas ([#142](https://github.com/coltoneshaw/homedashboard/issues/142)) ([12ecbea](https://github.com/coltoneshaw/homedashboard/commit/12ecbea712dc625602b634c53d78dd314d4f2a7f))
* the seed gives the sample kids their Money categories (COL-385) ([#186](https://github.com/coltoneshaw/homedashboard/issues/186)) ([10d043b](https://github.com/coltoneshaw/homedashboard/commit/10d043bac8b85deada5acc7e37e0d99c2d945c65))
* the stand-in token endpoints check the redirect address ([#250](https://github.com/coltoneshaw/homedashboard/issues/250)) ([6cadf46](https://github.com/coltoneshaw/homedashboard/commit/6cadf469e002ad58570fcd40d0c1aadca48e715f))
* tiles on a squares board span up to the grid's width (COL-395) ([#205](https://github.com/coltoneshaw/homedashboard/issues/205)) ([69dd5ca](https://github.com/coltoneshaw/homedashboard/commit/69dd5ca70a37053b7547184e18d4d027fae58c31))
* Today's starting board makes a card for each real person, not the sample family (COL-342) ([#145](https://github.com/coltoneshaw/homedashboard/issues/145)) ([108d7c0](https://github.com/coltoneshaw/homedashboard/commit/108d7c0ccd72c8be172848ec413adab37929eb1a))


### Docs

* a face's PIN pad opens only for that person ([#211](https://github.com/coltoneshaw/homedashboard/issues/211)) ([9a86b20](https://github.com/coltoneshaw/homedashboard/commit/9a86b20adfff0bba752ab9f8b067d841542732a6))
* a goal that reads real budget amounts is parents only (COL-302) ([#118](https://github.com/coltoneshaw/homedashboard/issues/118)) ([6f480cf](https://github.com/coltoneshaw/homedashboard/commit/6f480cf2d716dc3e927fb935774b4dd69c67219e))
* a reason on a skip or time away goes only to a parent (COL-319) ([#148](https://github.com/coltoneshaw/homedashboard/issues/148)) ([4448148](https://github.com/coltoneshaw/homedashboard/commit/44481488b7680c4aee4a8dbaa5889b4c17609ec5))
* add P5.3's refusal sentences to the phase 5 table ([#88](https://github.com/coltoneshaw/homedashboard/issues/88)) ([d2ff033](https://github.com/coltoneshaw/homedashboard/commit/d2ff033f2ce0e0948543e1abc12d844dedb6884a))
* approved designs and size sheets in docs/design ([#234](https://github.com/coltoneshaw/homedashboard/issues/234)) ([9638d60](https://github.com/coltoneshaw/homedashboard/commit/9638d60f16cf19e64b8f7e4776f31d3459d928a7))
* Colton's four standing widget rules in the tile checklist, widgets guide and checklist test (COL-256) ([#169](https://github.com/coltoneshaw/homedashboard/issues/169)) ([d6846f8](https://github.com/coltoneshaw/homedashboard/commit/d6846f86ef92dd9ca2888674207935296a045d47))
* design mockups use the Alex, Jo, Fi and Wren personas, not the real family names ([#120](https://github.com/coltoneshaw/homedashboard/issues/120)) ([eff694e](https://github.com/coltoneshaw/homedashboard/commit/eff694ea9bb610dc216d006e6beff67c9f401983))
* each size a tile lists is its own designed view (COL-241) ([#116](https://github.com/coltoneshaw/homedashboard/issues/116)) ([92cfe3e](https://github.com/coltoneshaw/homedashboard/commit/92cfe3e83b8d456768976f66e86ddc511cb9a115))
* Goals architecture and a phased build plan ([#20](https://github.com/coltoneshaw/homedashboard/issues/20)) ([e751116](https://github.com/coltoneshaw/homedashboard/commit/e751116d7b5ae6ef444d0d2d55662ab181a671ce))
* phone tile screenshots use the Alex, Jo and Fi personas (COL-311) ([#161](https://github.com/coltoneshaw/homedashboard/issues/161)) ([f3dd4b3](https://github.com/coltoneshaw/homedashboard/commit/f3dd4b32c121c6e1a51696e89380493c4d7a5226))
* record OwnerIDs in the Goals decisions (P6.3) ([#171](https://github.com/coltoneshaw/homedashboard/issues/171)) ([27d17c0](https://github.com/coltoneshaw/homedashboard/commit/27d17c0fd3d70889abf2da4f1fb156210264e522))
* rewrite the plan to the module queue ([#69](https://github.com/coltoneshaw/homedashboard/issues/69)) ([789f421](https://github.com/coltoneshaw/homedashboard/commit/789f421b84d2734546609569eec1651e449bdebb))
* ship.md says how pull requests merge since 22 December ([#209](https://github.com/coltoneshaw/homedashboard/issues/209)) ([7c5576c](https://github.com/coltoneshaw/homedashboard/commit/7c5576cdef36d0f45516ecc95975bb00330d5773))
* ship.md says pull requests merge directly, with no queue ([#157](https://github.com/coltoneshaw/homedashboard/issues/157)) ([4962957](https://github.com/coltoneshaw/homedashboard/commit/49629574cf9f549eb9844f578af6fb92e7907e68))
* stale lines fixed and two dead docs removed ([#235](https://github.com/coltoneshaw/homedashboard/issues/235)) ([5479e3c](https://github.com/coltoneshaw/homedashboard/commit/5479e3c5cf1f96055dc0c5c7565f7c9e47caef07))
* the kids Money board with the sample family ([#241](https://github.com/coltoneshaw/homedashboard/issues/241)) ([b732306](https://github.com/coltoneshaw/homedashboard/commit/b732306925c203dbf2718cce1a6e6d0b4649624b))
* the real household domain is replaced by a placeholder in deploy and docs ([#179](https://github.com/coltoneshaw/homedashboard/issues/179)) ([6aaf888](https://github.com/coltoneshaw/homedashboard/commit/6aaf8888087c97604edeef44b23e7840c9ba42cb))
* tile checklist and shared parts audit ([#55](https://github.com/coltoneshaw/homedashboard/issues/55)) ([fb5ef52](https://github.com/coltoneshaw/homedashboard/commit/fb5ef5271c480a568045a38cdaf4269c80993ccd))
* tile states sheet names the owner, not a real name ([#177](https://github.com/coltoneshaw/homedashboard/issues/177)) ([41d83ad](https://github.com/coltoneshaw/homedashboard/commit/41d83ad4f7aaccb345d2454df11c6db00d056cde))
* V2 board screenshots use the Alex, Jo and Fi personas (COL-311) ([#155](https://github.com/coltoneshaw/homedashboard/issues/155)) ([8f889aa](https://github.com/coltoneshaw/homedashboard/commit/8f889aaa27e83fea4290fab7af30809bcc8f5214))
* V2 boards use made-up dates, trips and friends (COL-360) ([#163](https://github.com/coltoneshaw/homedashboard/issues/163)) ([fc3eb09](https://github.com/coltoneshaw/homedashboard/commit/fc3eb09fcc68aa163c4c8e2c8fbc27174428f279))
