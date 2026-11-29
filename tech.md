# tech.md: network documentation generator (Netscribe)

**Version: v0 (draft)** (2026-11-25)

Changelog:
- v0 (amendment 82) - slice 50, part 1: a scan can be cancelled and a hand-drawn link can be edited. `POST /api/scans/{id}/cancel` (`scans:run`) answers 202 with the scan; `Scanner.Cancel(id)` cancels the context of the running scan, which ends as the new status `cancelled` (not `failed`: `FinishScan` accepts it, nothing is applied, `missed_scans` stay as they were, no failure notice, and the overview does not count it among the finished scans); a scan that is not running, or is not the one that runs, answers 409 `the scan is not running`, an unknown one 404. Audit `scan_cancel`. The Overview page shows a Cancel button while the last scan runs. `PATCH /api/links/{id}` (`devices:write`) takes `{aPort, bPort}` (either may be left out) and answers 200 with `{link}`; the devices may be named but a different one is 400 `the devices of a link cannot be changed`; a link found by a scan answers 409 `the link was found by a scan, not drawn by hand`; ports another link of the two devices has are 409. A link has no label of its own, so "the label" of the spec is read as the two ports. Audit `link_update`. The link bar of the topology page has an "Edit ports" form. The migration of the scan mode, named `0021_scan_mode.sql` in the spec, is `0022_scan_mode.sql` because 0021 is `device_aliases`. Not built yet: quick scans (`mode`, `scan.quickInterval`) and the schedules.
- v0 (amendment 81) - slice 49, part 4: the merge of two devices is built, and slice 49 is complete. Migration `0021_device_aliases.sql` makes `device_aliases(value PRIMARY KEY, device_id)`. `POST /api/devices/{id}/merge` takes `{intoId, version, intoVersion}` (both versions are the ones the person saw, so a stale one is 409) and answers 200 with `{device}`, the target. `Store.MergeDevices` does it in one transaction: interfaces, services, history (`device_presence`), containers and links move to the target (a row the target already has stays and the other goes with the device; a link between the two disappears; link ends stay in id order), tags are the union (more than 12 is 400 and nothing changes) and fields the target's plus the other's with new names (more than 10 is 400), the target's empty text details, group, position and kind (only while it is `unknown`) are filled from the other device, `first_seen` becomes the older, `last_seen` the newer, an empty MAC or address is taken over, and the version rises by one. Every MAC and address of the removed device that the target does not end up with is written to `device_aliases`, and so are the aliases the removed device had. Refused with 400: a device into itself, a missing target, and a target that hosts containers (the spec does not say what a "container host row" is; it is read here as a device that has rows in `containers`, so the containers of the removed device move only to a device that has none). The lookup of `ApplyResult` (`findDevice6`) asks `device_aliases` last, for the MAC, the address and the IPv6 address in turn; a device found that way keeps its own MAC and addresses, so the scan does not turn it into the removed device and back. The panel has a "Merge" button with a dialog that names what moves and says there is no undo; the audit action is `device_merge` ("device 5 into device 7"). The form limits now match the server: owner and location 100, serial 64, 10 fields with names of 30 and values of 200.
- v0 (amendment 80) - slice 49, part 3: the details are shown and edited, and exported. Markdown and HTML (so the PDF too) get a "Device details" table (device, owner, location, serial, warranty until, tags, fields) that is left out when no device has any detail; the draw.io label of a device gains its owner and location lines. `DeviceForm` has owner, location, serial, a warranty date, tags (one line, split at commas and semicolons) and up to 20 fields of the person's own; it hands over `details` with only what changed, so a form that left them alone never touches them and an emptied value clears the detail. The panel lists what was written, only where something was written. The inventory page has a tag filter (`?tag=`, kept in saved filters), and `listDevices` takes `tag`. Not built yet: the merge (`POST /api/devices/{id}/merge`, `device_aliases`).
- v0 (amendment 79) - slice 49, part 2: the CSV import reads the columns `owner`, `location`, `serial`, `warranty` and `tags` besides the old ones. `tags` is one cell with the tags separated by `;`, every part trimmed and blank parts dropped; the cells are judged by the same `deviceBody.details()` as the form, so a bad warranty date or tag is a problem line of the file (400, nothing is created) and an empty cell is an empty value. `model.ImportRow` gains `Owner`, `Location`, `Serial`, `Warranty` and `Tags` (it is no longer comparable with `==`). The import hint of the panel and the Russian text of the "is not a column" error name the new columns. Not built yet: the exports (Markdown, HTML, draw.io), `DeviceForm.tsx` and the panel, the tag filter in the inventory page, the merge (`POST /api/devices/{id}/merge`, `device_aliases`).
- v0 (amendment 78) - slice 49, part 1: what a person writes about a device. Migration `0020_device_details.sql` adds `devices.owner`, `location`, `serial` and `warranty_until` (all `TEXT NOT NULL DEFAULT ''`) and the tables `device_tags(device_id, tag)` and `device_fields(device_id, name, value, seq)`, both with `ON DELETE CASCADE`; `seq` keeps the order the fields were made in. `model.Device` gains `owner`, `location`, `serial`, `warrantyUntil`, `tags` (lower case, sorted) and `fields`; the two lists are never null. The checks live in `internal/model/details.go` (`CheckOwner`, `CheckLocation`, `CheckSerial`, `CheckWarranty`, `CheckTag`, `CheckTags`, `CheckFields`) and answer in the words the API returns; a repeated tag is dropped, a repeated field name is refused (the name is the key). `POST /api/devices` takes the new fields; `PATCH /api/devices/{id}` takes them too, a `tags` or `fields` list replaces the whole list, and the edit is one transaction under the version check, so a stale version changes neither the columns nor the lists. `GET /api/devices` takes `tag=` (one tag, case folded, a bad one is 400 `tag is not valid`); `q` also looks in owner, location, serial, tags and the values of the fields (not their names). `POST /api/devices/bulk` takes `addTags` and `removeTags`; a device that would end with more than 12 tags is 400 and nothing changes. Saved filters of the inventory accept `tag`. Reads load all tags and all fields in two queries, so the count of queries does not grow with the devices (test). A scan never writes any of it (test). Not built yet: the CSV import columns, the exports, `web/src/components/DeviceForm.tsx` and the panel, the tag filter in the inventory page, the merge (`POST /api/devices/{id}/merge`, `device_aliases`).
- v0 (amendment 77) - slice 48 is built: a wider table of risky services. `model.Risk` gains `code` (a stable lower case id) and `why` (one sentence, at most 120 characters); `RateService` takes the service row and returns the most severe matching risk, one at most, and the first rule of a severity wins. New high rules: Docker API without TLS (tcp 2375), Redis (6379), MongoDB (27017), Elasticsearch (9200), Memcached (tcp and udp 11211). New medium rules: MySQL, PostgreSQL, Microsoft SQL Server, CouchDB, NFS (tcp and udp 2049), rpcbind (tcp and udp 111), rsync, MQTT without TLS and the Windows RPC endpoint mapper, plus an expired TLS certificate (`tls_not_after` in the past) and a banner that starts with `SSH-1.`. The seven old rules keep their ports, severities and sentences. The panel reads the text from the dictionaries under `risk.<code>` and `riskWhy.<code>` and falls back to the server sentence; the title of the badge holds both. A `risky_service` notice names the code: `(high, telnet)`. The metric names do not change. The table stays fixed in code and Netscribe never tries credentials. Not built: no collector stores the SSH identification string today, so the `SSH-1.` rule fires only when a service row carries such a banner.
- v0 (amendment 76) - slice 46 is built: steadier alerts, in three parts (pull requests 157, 158 and this one). (1) `scan.offlineAfter` (default 3, 1 to 20, hot): a device goes offline when it has missed that many completed scans in a row; the count is `devices.missed_scans` (migration 0019), a scan that sees the device sets it to 0, a failed scan and a manual device never count, 1 is the old rule, and a result that does not say (`collector.Result.OfflineAfter` 0) means 1. Presence rows now record whether the scan saw the device, not the stored flag. (2) Five new events: `device_online`, `address_changed` (a `device_changed` whose summary names ip, ip6 or mac; a MAC that changes from one value to another is now part of that summary, a MAC learned for a device that had none is not), `link_down`, `tls_expiring`, `device_flapping`. `notify.flapCount` (default 3, 2 to 20, hot, in the Settings page in the new group Notifications) counts online and offline changes of one device within an hour by the time of the changes; the change that reaches the count is replaced by one `device_flapping` message, and the device is silent until an hour passes without a change. It is on only when `device_flapping` is among the events. `notify.quietHours` (`HH:MM-HH:MM`, local, may cross midnight) holds the messages of that range in memory (1000 lines at most) and sends one summary of at most 200 lines with "and N more were cut" when the range ends, by `Notifier.Run` (every 30 seconds) or by the next scan. `notify.maintenance` is a list of `{from, to, group}` (`2006-01-02T15:04`, local, at most 31 days, a window that is over does nothing): a window with a group mutes the device and service messages of that group, a window without one every device message; a failed scan is never muted and a `link_down` line is muted only by a window for the whole network, because a link change names no device. (3) Channels: `ntfy` (`url`, `topic` a Secret, `token` a Secret and optional; it publishes the JSON form to the server URL, so the topic is in no URL, and cuts the message at 4000 bytes) and `gotify` (`url`, `token` a Secret sent in `X-Gotify-Key`, post to `/message`). The webhook gets `format`: `json` (the old body, the default), `slack` and `teams` (`{"text"}`), `discord` (`{"content"}`, cut at 1900 characters). Every address goes through the same http and https check, the same client (no redirect, 5 second timeout, 4 KB of the answer) and the same error words as before, so no error holds an address, a topic or a token. `GET /api/notifications` also answers `rules` (flapCount, quietHours, maintenance), shown read only in the notifications card with the text "Edit these in the config file". Not built: an editor for quiet hours and maintenance in the panel, and the flapping rule for devices that go offline and online in one scan.
- v0 (amendment 75) - slice 47 is built: the self-signed certificate, in four parts (pull requests 153, 154, 155 and this one). `internal/certgen` makes the leaf certificate (ECDSA P-256, 128-bit serial, at most 825 days and 20 names), writes `tls.crt` (0644) and `tls.key` (0600) through a temporary file and a rename, keeps `.previous` copies with `--force`, refuses a world-writable directory, and serves the pair through a reloader (one check per 30 seconds, a failed read keeps the certificate). `DefaultNames` gives the names when none are given. `netscribe cert generate|show|renew` uses it; `--set` writes `tls.certFile` and `tls.keyFile` through `setup.SetTLSFiles` (which offers the restart) and the panel uses `setup.ConfigureTLS` (which never restarts, because the restart would end the request). When root runs the command the files go to the owner of the config, so the service account can read the key. `GET /api/tls` and `POST /api/tls/self-signed` need `system:manage`; the audit action is `tls_generate`. The wizard asks "Serve https with a self-signed certificate?" inside the choice "The panel serves TLS itself" (default no) and keeps a pair that is in the `tls` directory already; it writes the files through the same `Env` as the rest of the wizard, so a test never touches `/etc`. The Settings page has the TLS card. The check `tls.cert` says "self-signed" when the certificate is. Two places follow the code and not the first text of the slice: (1) a wrong password answers 403, as the backup route does, and a missing or badly coded one 400; (2) no token holds `system:manage`, so `GET /api/tls` answers 403 to a token, not 200 as the text said. English text avoids the hyphenated word the dictionary test forbids, so the card says "signed by itself"; the server sentence keeps "self-signed" and the Russian dictionary translates both. Not built: a `--tls-self-signed` flag for the unattended setup (the question exists only in the interactive wizard).
- v0 (amendment 74) - the review of the program and the Russian interface, decided by the owner. (1) Slices 46 to 60 are added to section 16: steadier alerts (offline grace, flapping, quiet hours, maintenance windows, more events and channels), the self-signed certificate (command, wizard and panel card), a wider table of risky services, device details and merging, scan control and schedules, inventory export and comparing scans, uptime and trends, SNMP v3, CDP, forgetting old devices, encrypted secrets and backups, release image, SBOM and signatures, access by group, LDAP and remote scan agents. They take the open questions 6, 9, 10, 12, 13 and 16 of section 18, and name the ones that stay open. Slices 44 and 45 had no section; their text is in amendments 62 and 63. The migrations of the new slices are numbered from 0019. (2) The Russian interface is complete: the dictionaries already held every key, but the panel printed English sentences that the server writes. `web/src/i18n/server.ts` and `server.ru.ts` now give a Russian text for them by the exact English sentence or by a pattern (change feed, classifier reasons, health checks with the titles by check id, the settings catalog, the notes of the risk rules, the messages about a CSV file, the validation errors, the API reference with its group names); a sentence that is not known stays as the server wrote it. `apiErrorText` handles the five errors that carry a number or a name, the audit page shows the action codes and results in words (45 actions, with the code in the tooltip, and the filter now lists every action the server writes), `Saving...` of the device form was a literal and is a key, and `audit.ok`, `audit.denied`, `audit.error`, `health.ok` and the Wake on LAN button are translated. `server.test.ts` reads `internal/setup/settings.go`, `internal/model/risk.go`, `internal/health/health.go` and `internal/api/routedocs.go` and fails when a fixed sentence has no Russian text. The server, the exports, the notifications, the CLI and the logs stay English as slice 37 says. (3) Section 18 is brought up to date: the questions that were answered are closed.
- v0 (amendment 73) - the under development notice at the top of both README files (amendment 72) is removed: the owner considers the planned development complete. Settings, commands and screens can still change between releases, and the release notes say how.
- v0 (amendment 72) - the phone layout of the redesign (amendment 69) is tightened: the overview tiles are two in a row below 640 px, and the minimap of the topology and of the clusters is hidden below 640 px, where it covered half of the canvas. Both README files open with a block quote that says the project is under development, that settings, commands and screens may change between releases and that the release notes should be read before an instance that is relied on is updated.
- v0 (amendment 71) - the update of the panel no longer rolls back a healthy program. The service reports its version on `/healthz` as the build stamps it (`0.13.0`) and the helper compared it as plain text with the release tag (`v0.13.0`), so every update through the panel failed its check and was put back after 60 s; the tests hid it because their fake answered with the tag. The helper now compares the two without the `v`, a probe cut short by the end of the wait no longer replaces the reason of the one before it in the message of the rollback, and the update dialog says that the program is updated only when the helper has finished (`running` and `waiting` keep it waiting), not when the new version first answers. A program older than this fix still rolls back by its own helper: it is updated once with `sudo netscribe update` and the panel works from then on.
- v0 (amendment 70) - the end to end server of `scripts/e2e.sh` sets `export.noSandbox: true` (amendment 64). On the CI runner Chrome's sandbox failed to start after about 52 s, the try without it came after that, and the PDF of the large network passed the 60 s of the server and answered 503, so `e2e` (and with it the release gate) failed on and off, for the push to main of PR 146 twice. The fallback itself (a failed first try, then a print without the sandbox) stays tested in `internal/render`. The default of the setting for users does not change.
- v0 (amendment 69) - the panel is redesigned at the owner's request from three screenshots (the old topology page, a NOC console, a router manager); the old look is gone and the new one replaces the visual restrictions of amendments 32 and 36 where they contradict it. Palette: a blue black dark set (`#05070D` page, `#0B1019` cards, `#101726` menus and inputs, `#141C2E` muted, `#1B2640` hover, `#070A12` sidebar) with one blue accent, a light theme to match, and status tokens (`--ok`, `--warn`). Light: two soft glows fixed to the window (`.aurora` on `body`), cards are glass plates with a top highlight (`.surface`), the particle network stays behind them. Shell: the menu is a list of rounded icon tiles, each with a hue of its own (`web/src/lib/nav.ts`), the current page is a filled pill with a glow, the two groups fold with a caret, and the foot of the menu holds a meter of online devices, the version (still glowing when a release waits) and the user card; the top bar carries the breadcrumb, readouts of the network (devices, online, offline, new; `HeaderStats`, counts from `/api/overview` read every 30 s by `useOverview`) and the theme button. Every page opens with `PageTitle` (tile, title, one line; keys `pageSubtitle.*`, English and Russian). Figures are monospace (`.readout`); the overview tiles carry an icon and a color; the chart of scans is an area chart with a fill. Topology: a device is a card with an icon tile, name, monospace address and status, a container a compact card. Gradients are allowed only for the plates, the aurora, the active pill and the heading; everything else of amendment 36 stays. Web only: no route, table or contract changed.
- v0 (amendment 68) - the gate of CI is four jobs that run side by side: `lint` (gofmt, vet, golangci-lint, `sqlc diff`, eslint, prettier, typecheck), `test-go` (`make test-go`, with the race detector), `test-web` (`make test-web`) and `build` (verified and tidy dependencies, `make build`). A small job named `gate` waits for the four (`needs`, `if: always()`) and fails unless every one passed, so the branch rule that asks for the check `gate` is unchanged. Before, one job ran them one after the other in about 8 minutes. The lint and codegen tools (`golangci-lint`, `sqlc`) are cached in `~/go/bin`, keyed by the Go version and the two tool versions; building them took about 94 s on every run. For a local run nothing changes: `make gate` and `make test` do what they did (`test` is now `test-go` and `test-web`, which can also be run alone).
- v0 (amendment 67) - the 55 s limit on the PDF of the large network is removed from `large.spec.ts` (the e2e job failed on main after PR 143: 56.5 s, of which about 35 s was Chrome starting on the runner; amendments 58 to 60 had already loosened it twice). The test still checks status 200, the content type and the `%PDF-` mark, so a render that sticks fails (the server answers 504 at 60 s), and the time is still printed as a notice. It measured the speed of the runner, not of Netscribe.
- v0 (amendment 66) - single sign-on is tested against a real Authentik (`scripts/oidc-authentik.sh`, `make oidc-authentik`, job `oidc-authentik`, Authentik 2026.8.5 in containers: blueprint, login flow, sign in, role `operator` from the group `netscribe operators`). It found one defect of Netscribe: the `email` scope of Authentik sends a fixed `email_verified: false`, so the default of asking for a verified address refused every sign-in with `provider: authentik`. `requireVerifiedEmail` now defaults to off for `authentik` as for `entra` (an explicit `true` still works; accounts are found by the subject of the provider, never by the address). A refused sign-in is now also a warning in the service log (`single sign-on refused`, with the reason), not only an audit record. The setup of the test needed two things that the docs of a provider made by a blueprint or the API must know: `grant_types` of the OAuth2 provider is empty by default and the authorize request then fails with `invalid_request` ("Invalid grant_type for provider"), and the `query` of the flow executor is one percent-encoded value. Entra is still tested by claim shapes only.
- v0 (amendment 65) - containers in the cluster view, the part of slice 44 that amendment 62 left out. A closed cluster's card adds the number of containers its devices run ("12 devices, 10 online, 4 containers", shown only when there are some). An open cluster holds the containers too: in its grid every device is followed by its containers (by name, then id) in the next cells, each container is the same node as in the device view (`ContainerNode`) with the same edge to its host, coloured by the state, and the frame is as large as the cells need. The tooltip of a device in an open cluster now counts its containers (it was 0). A click on a container opens its panel as in the device view, and `/?container=<id>` opens the cluster of its host, as `/?device=<id>` does for a device. A closed cluster draws no container, and a container whose host is not in the list is left out. Positions stay made from the grouping and are never saved. Tests: the cases of `clusters.test.ts` for counts, cells, edges, the size of the frame and closed clusters; the card test shows the count.
- v0 (amendment 64) - `export.noSandbox` (bool, off by default), the choice left open by amendment 61. On: PDFs are printed without Chrome's sandbox from the first try, so the failed try that cost about ten seconds once after each start does not happen. Off: unchanged, the sandbox is tried first and the print is repeated without it when Chrome says it cannot start with it, and a print that then works makes the later prints skip the try (`noSandboxFromNowOn`). The setting is declared where every setting is: `config.ExportConfig`, the registry of `internal/setup/settings.go` (group Export, hot, so the console and the panel offer it and a change needs no restart), the getters of `panel.go`, `render.Options.NoSandbox` and `render.ChromePDFWith`, the `netscribe export` command, `netscribe.example.yaml`, the README and docs/installation and troubleshooting (English and Russian). The choice is not recorded as a finding about the system. The default stays off because the sandbox is one more wall, even though the page is made by Netscribe with every value escaped and the browser runs without script and network.
- v0 (amendment 63) - slice 45: single sign-on with Keycloak, Authentik and Microsoft Entra ID, decided by the owner. Added to `auth.oidc`: `provider` (`keycloak`, `authentik`, `entra`, `generic` or empty), `emailClaim`, `requireVerifiedEmail`. `provider` checks the issuer where mistakes are made: keycloak needs `/realms/` in it, authentik needs `/application/o/SLUG/` with the slash at the end (the text must equal the one of the discovery document), entra needs `https://login.microsoftonline.com/TENANT-GUID/v2.0` (also `.us` and `login.partner.microsoftonline.cn`) and refuses `common`, `organizations`, `consumers`, a domain name and the v1 issuer, because a token of another tenant must never be accepted; for entra `requireVerifiedEmail: true` is refused, as its tokens carry no `email_verified`. The e-mail is read from `emailClaim` if set, else from `email` (entra: `email`, then `preferred_username` when it holds an `@`); `email_verified` is required unless `requireVerifiedEmail` says no or the provider is entra, and it counts as true when sent as the text "true". The e-mail is still never the key of an account: that is the issuer and the subject (amendment 52), so the weaker check for entra rests on its single-tenant issuer. `roleClaim` takes a path through nested objects (`realm_access.roles`), a name with dots is tried whole first. Tests: claim shapes of the three providers through the in-process provider (`oidc_test.go`), the issuer rules (`oidc_test.go` of config), and a real Keycloak in CI (`scripts/oidc-keycloak.sh`, `make oidc-keycloak`, job `oidc-keycloak`: an imported realm, curl through its login form, the role from `realm_access.roles` and then from `groups`, a second sign in, a wrong password). Authentik and Entra were not run against a real server; docs/sso.md says so. Docs: `docs/sso.md` and `docs/sso.ru.md` (setup of each provider, what was tested, the reasons of `oidc_login_failed`).
- v0 (amendment 62) - slice 44: the cluster view of the topology, decided by the owner (open item 3 of amendment 53). It is built in the web app alone: no route, no table, no change of the exports. The Topology page has two choices, Devices and Clusters, and the visitor's choice is kept in `localStorage` (`netscribe.topology.view`); with no choice the page opens as clusters above 60 devices (`CLUSTER_AUTO_ABOVE`) and as devices below. Clusters are made from the group of a device, or from its kind (the second choice "Gathered by"); with fewer than two groups among the devices the page gathers by kind, because one cluster of everything says nothing. A closed cluster is a card with its name, its VLAN, the number of devices and how many are online, and its most frequent kinds; a click (or Enter) opens it into a frame that holds its devices in a grid, the other clusters staying closed; its header closes it again and "Close all" closes every one. Several can be open. The links of closed clusters are drawn as one edge between the two cards with the count of links as its label, a link inside a closed cluster is not drawn, and a link between two devices that are both on the screen is the real link with its ports. Containers are not shown in this view. The positions are made from the grouping (rows of clusters up to 2400 px, then a new row; `layoutClusters`), are the same for the same input and are never written to the server: nothing can be dragged or connected here, so the layout of the device view stays as somebody arranged it. A device that is selected (the panel, or `/?device=<id>`) opens its cluster and the view moves to it; a cluster that was just opened is brought into view. The cluster cards are buttons with `aria-expanded`. Tests: `lib/clusters.test.ts` (grouping, order, aggregation, layout without overlap), `ClusterNode.test.tsx`, the cluster tests of `Topology.test.tsx`, and `large.spec.ts` (600 devices gathered into a few cards, one opened, all closed). The tests of the device canvas on the large network ask for the device view first.
- v0 (amendment 61) - the seconds of a PDF are explained. One log line per print (PR 137: `pdf printed`, `pdf done`, `export built`, and `pdf sandbox is not usable`, shown by `scripts/e2e.sh` as the notice "pdf phases") gave, for 600 devices (a document of 644 KB, a PDF of 6.5 MB) in CI: building the document 67 ms, loading it 0.5 s, printing 3.7 s, starting Chrome 8 to 10 s, and **a first try with the sandbox that fails after 9.7 s** with "No usable sandbox" (Ubuntu 23.10 and later restrict unprivileged user namespaces with AppArmor), after which `printPDF` prints again without the sandbox, as designed. That failed try is the uneven part: 7.5 s, 18.7 s and 45.9 s of the earlier runs are one failed Chrome start of a different length plus the print. The time does not come from the number of devices. Done: after one print needed no sandbox, `noSandboxFromNowOn` makes the next prints of the process skip the failing try (tested), and the failed try is logged with its time and the first line of its error. Not done, on purpose: no test of system files to skip the sandbox at once, because on Ubuntu with a Chrome that has its own AppArmor profile the sandbox works although the restriction is on, and the print would be made weaker for no reason. For the owner: the first PDF of a process on such a system costs one failed start (about 10 s in CI); a setting `export.noSandbox` (off by default) would remove it for people who accept that, and Chrome with a profile or a system that allows the namespaces needs nothing. The device count has no effect found, so the question of the 2000 devices (amendments 57, 58, 60) is open again only as a measurement of the print time at 2000 devices, 3.7 s at 600.
- v0 (amendment 60) - amendment 58 is withdrawn in one point. It said the PDF of 2000 devices takes about 46 s. The run that gave 45903 ms was read as the 2000 device run by the time each spec had run before the export; a later run of the ordinary 600 device test took 45891 ms, almost the same, and failed the budget of 45 s of amendment 57. The times of the PDF of 600 devices in CI are now 7.5 s, 18.7 s and 45.9 s, and nothing says that the time grows with the number of devices; the 2000 device time is not known. The renderer (`internal/render/pdf.go`) has no fixed wait that explains 45.9 s, and the cause is not found. The budget of the e2e test is raised to 55 s (the server gives up at 60 s) so that it fails when the render sticks and not by chance of the runner; the time stays in the notice "e2e timings". The three options of amendment 58 are no longer a decision to take: find first where the 45.9 s go (Chrome starting, the page loading, the print, or the wait for the one print at a time), then decide. A device count in the note would have kept this from being guessed.
- v0 (amendment 59) - the second factor e2e flake is found and fixed: it was a race in the spec, not in the server or the page. The notices of two failing CI runs showed the server answering `login/totp` 200 at once; the capture added in PR 134 showed the page signed in and standing on `/` (the topology), not on the account page the spec waits for. `signIn()` does `page.goto("/login")` right after the click on "Sign out"; the panel itself sends a signed out visitor to `/login` with the page it came from in the router state, and a sign in returns there. When the spec's `goto` runs before that redirect, the state is lost and the sign in lands on `/`. The spec now waits for the URL `/login` after "Sign out". The earlier suspects are cleared: recovery code hashing (65 ms, amendment 54) and the server answer. The timing notice and the capture of the page's state stay in the spec, they cost nothing. Open item 4 of amendment 53 is closed once this has passed several runs.
- v0 (amendment 58) - the PDF of 2000 devices was measured once in CI on a temporary branch (PR 132, closed, nothing kept): **about 46 s**, against the server limit of 60 s. The same test on 600 devices took 7.5 s in that run and 18.7 s in the run of amendment 57, so a runner varies by more than two times and one number proves little. Read together: the PDF of a large network works, but at 2000 devices it leaves about a quarter of the limit, and a slower machine would hit the limit and give the 504 of the export. The test of 600 devices at 45 s stays as a guard against a regression; it does not guard the 2000 case. Decision left to the owner, three ways: (a) raise `PDFTimeout` (60 s now) to 120 s and say so in the docs; (b) cut the PDF for a big network to the groups and the count per group, as the topology does, above a number of devices; (c) leave it and document that a PDF of more than about 1500 devices may time out. This record chooses none. The step "which spec belongs to which notice" of the measurement was read from the time each spec had run before the export (about 22 s before in the full run, under 2 s in the one-spec run), because the notice does not carry the device count; add it to the note if the number is measured again.
- v0 (amendment 57) - the PDF export budget of slice 43 is in the e2e job (`large.spec.ts`, run by `make e2e-large`): it exports the generated network of 600 devices as PDF through `GET /api/export/pdf`, checks the status, the type and the `%PDF-` header, and fails above 45 s (the server gives up at 60 s). The runner has Google Chrome, so `FindChrome` needs no `export.chromePath`; on a machine with none the test is skipped, and in CI (`CI` set) a 503 fails it. Measured once in CI: **18.7 s for 600 devices**. That is a finding: the render time grows with the network, and 2000 devices would probably pass the limit of 60 s. Whether the PDF should be cut (a top view with the groups, as for the topology) or the limit raised is a decision for the owner, not taken here. The step timer moved to `note()` in `web/e2e/helpers.ts`; `scripts/e2e.sh` prints its file as the notice "e2e timings". Open item 2 of amendment 51 is now only the 2000 device inventory run and the scan apply budget at 2000 devices.
- v0 (amendment 56) - roles from a real `groups` claim are tested. The second phase of `scripts/oidc-dex.sh` starts a second Dex with only the `mockCallback` connector (it signs a person in with the group `authors` and shows no form), restarts the service with `scopes: [openid, profile, email, groups]`, `roleClaim: groups`, `roleMap: {authors: operator}` and `allowedEmailDomains: [kilgore.trout]`, and checks that the new user is an operator. It passed on the first run. This closes the part of open item 6 that amendment 55 left open; what remains for single sign-on is a Keycloak, Authentik or Entra ID of the owner, and a browser test of the link.
- v0 (amendment 55) - single sign-on is tested against a real provider. `scripts/oidc-dex.sh` (make `oidc-dex`, CI job `oidc-dex`) runs Dex v2.41.1 in a container with one static user and the service with `auth.oidc` pointed at it, and curl plays the browser: `/api/auth/oidc/login`, the Dex login form, the callback, a session at `/`. It checks that the first sign in makes a viewer named from the e-mail, that a second sign in finds the same user, and that a wrong password at Dex never reaches the service. It passed on the first run. Open item 6 of amendment 53 is therefore closed except for a browser test of the "Sign in with" link, which the unit test of the page already covers, and for role mapping with a real `groups` claim (Dex static users carry no groups; that is left to a Keycloak or Authentik of the user). The job is not in the required checks of the branch protection; adding it there is the owner's setting.
- v0 (amendment 54) - the second factor e2e flake: the hash count is cleared. A log line with the number of hashes and the time of a recovery code check was run once in the CI e2e job (PR 124, closed and not merged, no code kept): one hash took about 65 ms (63 and 65 ms, 1 hash each, 10 and 9 unused codes), so ten hashes are under one second, far from the 45 s wait of the spec. `checkSecondFactor` is not the cause and needs no change. Open item 4 of amendment 53 stays open, with this narrower question: where does the time go at the recovery code sign in, in the browser (the page, the request, the limiter, the redirect) rather than on the server? Next measurement: record the time of each request of the spec with Playwright's response events and print them as CI notices on a failure.
- v0 (amendment 53) - status record after slice 36. Done: slice 36 (amendment 52, PR 119, released as v0.10.0), the go-jose security bump 4.1.4 to 4.1.6 (PR 120), tests of the identity SQL in `internal/store/identities_test.go` (PR 121), and `internal/auth/authtest`, the provider that runs inside a test, with whole-flow tests through the real router, service and store in `internal/api/oidc_flow_test.go` (PR 122). Slice 36 is therefore not an open item any more. Still open, in the order to take them: (1) slice 42, the lab network scan e2e test, and `e2e` as a required check; (2) slice 43, the PDF export budget and the 2000 device runs; (3) the decision on a cluster view of the topology; (4) the second factor e2e flake; (5) the gate that failed and passed on rerun; (6) a test of single sign-on against a real provider (Keycloak or Authentik) and a browser test of the "Sign in with" link, which need a provider container or the user's own provider in CI. On the flake: the wrong code in that spec is six digits, so `checkSecondFactor` returns before any hash; only the recovery code is checked against up to ten hashes. A wait of 45 s for ten hashes is far above any plausible hash time, so the hash count is probably not the cause, and a server change was not made on that guess. The next step is to measure: log the time of `VerifyRecovery` and of each step of the spec in a CI run. No release since v0.10.0 (tests and docs only).
- v0 (amendment 52) - slice 36 is built: single sign-on with OIDC. `auth.oidc` (`name`, `issuer`, `clientId`, `clientSecret` Secret, `redirectUrl`, `scopes`, `allowedEmailDomains`, `autoCreate`, `defaultRole`, `roleClaim`, `roleMap`) is read at start; a block with no issuer is off, a bad one rejects the config (`https` only, `http` for loopback; `defaultRole` never admin). Migration `0018_identities` (numbered 0018 because 0016 and 0017 were taken) adds `user_identities(issuer, subject, user_id, email)`; the key is issuer and subject, never the e-mail. `internal/auth/oidc.go` runs the authorization code flow with PKCE (S256), state and nonce through `go-oidc` v3 and `oauth2`, the only new dependencies of the plan; the provider is asked at the first sign-in and kept, with a 10 second timeout, a 1 MiB answer limit and no redirect to another host. Routes (all public): `GET /api/auth/providers`, `GET /api/auth/oidc/login` (sets the cookie `netscribe_oidc`, HttpOnly, SameSite=Lax, 10 minutes, path `/api/auth/oidc/`), `GET /api/auth/oidc/callback`. Every refusal ends at `/?sso=failed` and every success at `/`; the callback reads no `next` or `redirect`. The page `/oidc/done` of the plan was dropped: the page at `/` needs no cookie, and its first API call is same site. Failed returns count into the sign-in limit, good ones are given back. A user is created only with `autoCreate` and an e-mail domain in `allowedEmailDomains`; the e-mail must be verified; a local user is never taken over by an e-mail match. The role is read at every sign-in (best mapped value, else `defaultRole`), a change revokes the sessions through `UpdateUser`, the last administrator keeps the role. An account made by single sign-on has an empty `password_hash`: `Login`, `ChangePassword` and `ConfirmPassword` answer as for a wrong password, so such a person cannot take a backup or switch off a second factor until an administrator sets a password. The local second factor is not asked after single sign-on, the provider's applies. Audit: `oidc_login`, `oidc_login_failed` (the detail is a short reason), `oidc_user_create`. The default button label is `SSO`, because the interface style test forbids the word "sign-on".
- v0 (amendment 51) - status record: what is done and what is still open, written so a new session can start from it.
  Done since amendment 46: dependabot PRs 91, 92 and 93 merged and the branch `tmp/ci-debug` deleted; slice 42 parts 1 and 2 (Playwright config, `make e2e`, `scripts/e2e.sh`, the CI job `e2e`, a lint rule against `waitForTimeout`, specs for sign in, sign out, the Settings scan interval, the language switch, 390 px width, the second factor and the trust filter; the second factor spec is `zz-second-factor.spec.ts` so it runs last); the Settings crash fix (`needRestart` was `null`), released as v0.9.1; slice 43 parts 1 to 6 (`seed --devices --links --services --scans`, the query count test, `make e2e-large` with `large.spec.ts`, render budgets, API read budgets, scan apply budget at 500 devices); the inventory row limit of 200 with a Show more button, released as v0.9.2; the topology level of detail at far zoom (`data-lod="far"`), released as v0.9.3; the dev dependency advisories for minimatch and zod. Tried and closed: a wider layout for large layers (PR 115), because the fit zoom stayed at about 0.1.
  Still open, in the order to take them:
  1. Slice 42: the lab network scan e2e test (needs `deploy/compose.lab.yaml` inside CI); `e2e` as a required check, only after the second factor flake is understood.
  2. Slice 43: the PDF export budget (Chrome is not in the gate, so it belongs in the e2e job); the 2000 device inventory run; the scan apply budget at 2000 devices (dropped because the gate runs tests under the race detector).
  3. Decision needed: a cluster view of the topology for networks of hundreds of devices (group by device group or kind, expand on click). The icon block view shows the shape but not names. Not a slice yet.
  4. Slice 36, OIDC sign in: needs `go-oidc` and `oauth2` in `go.mod` and a `go.sum`; the sandbox has no Go module downloads, so `go.sum` must be produced where there is network.
  5. The second factor e2e flake: failed in about one of four CI runs at the recovery code sign in, passed in 20 repeated runs. Likely cause, not proven: each wrong or recovery code is checked against up to ten slow hashes in `checkSecondFactor`. The spec has 120 s and 45 s waits now. A server side fix (fewer hashes per attempt) is not done.
  6. The gate has failed and passed on rerun several times without a readable cause; one cause was found each for gofmt and for a budget under the race detector.
  7. No release since v0.9.3 (tests and docs only); the next shipped change gets a tag, under the user's own name.
- v0 (amendment 50) - slice 43, parts 5 and 6, and the topology at scale. `internal/api/large_test.go` reads nine endpoints on 500 devices, 499 links and 3000 services (`/api/devices` with a search and a trust filter, `/api/topology`, `/api/overview`, a device history, `/api/services`, `/api/changes`, `/api/scans`): 200, under 10 s and under a size limit each. `internal/store/large_test.go` applies two scans of 500 devices in a row (all rows new, then all updated) in 60 s each; the 2000 device case was dropped because the gate runs tests under the race detector (about ten times slower) and it failed there. Topology: the cause of the fit zoom of about 0.1 at 600 devices is the size of the drawing (about 5000 px of canvas in a 1280 by 560 window), not a narrow layout; a wider layout was tried (PR 115) and closed, CI showed the zoom unchanged. What shipped (PR 116, v0.9.3): below zoom 0.35 `DeviceNode` draws an icon block tinted by the online state, with no text, tooltip or badge (marker `data-lod="far"`), and the text returns on zoom in; on a phone width the small demo network also fits at a far zoom, so e2e waits for a node, not for a device name. Still open: clustering by group for networks of hundreds of devices (open question 1 of amendment 49 is answered in part: readable at fit needs a cluster view, not a layout), the PDF export budget (Chrome is not in the gate), the 2000 device inventory run, and the unexplained second factor e2e flake.
- v0 (amendment 49) - slice 43, parts 3 and 4, and a finding. Finding: the inventory put every device into the page; it now draws 200 rows and 200 more at each "Show more" click (`ROW_STEP` in `web/src/pages/Inventory.tsx`, released as v0.9.2). `make e2e-large` (`E2E_DEVICES=600`, the CI step after `make e2e`) seeds a generated network and runs `web/e2e/large.spec.ts`: 200 rows then 400 in the inventory, a drag on the topology pane with no long task over 500 ms, and a bulk edit of 201 devices answered 400. `internal/render/large_test.go` checks the layout of 500 and 2000 devices (every position distinct, 10 s) and the SVG, Markdown, draw.io and HTML exports of 500 devices, 499 links and 3000 services (30 s and 32 MiB each); the budgets are wide multiples meant to catch a quadratic step. Open question 1: at 600 devices the fit-to-view zoom of the topology is at the 0.1 floor, so nodes are tiny until the visitor zooms; a grouped or clustered view is not decided. Open question 2: the second factor e2e test failed in about one of four CI runs at the recovery code sign in and passed in 20 repeated runs; the cause is not found, so `e2e` stays out of the required checks. Not built yet: budgets for `GET /api/devices`, `/api/topology`, `/api/overview`, scan apply, the PDF export and the 2000 device inventory run.
- v0 (amendment 48) - slice 42, part 2, and slice 43, parts 1 and 2: the e2e specs for the second factor (set up, code asked at sign in, wrong code refused, recovery code accepted, turned off; the file sorts last so a failure cannot leave the account locked for other specs) and for the trust filter on the inventory; `seed --devices N --links M --services S --scans K` makes a generated network with no random source, so the same arguments give the same data; `internal/store/large_test.go` counts the statements of `ListDevices`, `ListLinks`, `ListServices`, `Topology` and `Overview` at 50 and at 500 devices and requires the same count. Not built yet: the lab scan e2e test, `e2e` as a required check, the time budgets of slice 43 and its browser checks (inventory paging past 200 rows, topology at 500 nodes, the 201 device bulk edit refused).
- v0 (amendment 47) - slice 42, part 1, is built: Playwright end to end tests. `web/playwright.config.ts` (one worker, `retries: 0`, trace and screenshot kept on failure), `web/e2e/` (sign in with a right and a wrong password, sign out, redirect of an anonymous visitor, the scan interval saved and refused on the Settings page, the language switch, the width of 390 pixels), `scripts/e2e.sh` and `make e2e` (a temporary config with the schedule and every discovery source off, the demo network and the account `dev` from `cmd/seed`), the CI job `e2e` (uploads `web/e2e-results` when a test fails), and an ESLint rule that forbids `waitForTimeout` in `web/e2e`. Not built yet: the lab scan test, the unknown devices filter, the second factor setup, and `e2e` as a required check. The first run found a bug: `PUT /api/settings` answered `needRestart: null` when no changed key needed a restart, and the Settings page crashed reading its length. `ApplyPanelSettings` now returns empty arrays, with a test.
- v0 (amendment 46) - slice 41 is built: automatic updates and rollback. `updates.auto` (off, patch or minor, default off) and `updates.window` (local `HH:MM-HH:MM`, default `03:00-05:00`, may cross midnight) are config keys and settings; automatic updates need `updates.check: true`, which the config checks. `update.Auto` (`internal/update/auto.go`) looks at the clock every minute and leaves the one word `update` in the helper's request file, as the update button does, only when the mode is not off, the running version is a release (never `dev` or a pre-release), the time is inside the window, no scan runs, 24 hours have passed since the last try, no rollback paused it, and the newest non-pre-release version is allowed by the mode (patch: same major and minor; minor: same major; a new major version never). The last try is kept in `auto-update.json` next to the database and a rollback writes the reason into `auto-paused` there; both are 0600. The helper now copies the old program to `netscribe.previous` beside it before it replaces anything, restarts the service and waits up to 60 seconds for `/healthz` to answer with the new version, then puts the old program back, restarts and writes the state `rolled back` into `status.json`; a failed checksum replaces nothing and does not roll back. `/healthz` carries the version in the header `X-Netscribe-Version`, only for a request from this host with no proxy header, so the body stays `ok`. A rollback writes `auto_update_rollback` to the audit log, a request `auto_update_request`, and `POST /api/update/auto/resume` (administrators) writes `auto_update_resume` and lifts the pause. `GET /api/version` returns `auto` with the mode, window, pause and the last record, and the settings page shows it as a card with a Resume button.
- v0 (amendment 45) - slice 40 is built: better detection. The classifier scores instead of taking the first match: every rule has a weight (a fourth column, default 50 when missing so old files load), the weights of the matching rules add up per kind, the best kind wins at 40 or more with a lead of 10 over the next, otherwise the device stays unknown and the reasons list the candidates. The shipped rules use weights of 80 for sysDescr, 70 mDNS, 60 HTTP, 55 SSDP and nmap types, 50 certificates, 45 DHCP, 40 for services, ports, vendor and nmap OS families; two new rule fields, `tls` and `dhcp`, read the certificate names and the DHCP vendor class and host name. `devices.kind_score` and `devices.kind_reasons` (migration `0017_detection`, numbered 0017 because 0017 was free) hold the verdict; a kind a person set is never touched. The `TLSCerts` collector does a handshake without verification on every open TLS port (443, 465, 636, 993, 995, 8443 or a service named https), keeps subject, the first 5 names, issuer, dates and the SHA-256 fingerprint in `services.tls_*`, sends no data and reads nothing but the certificate; `discovery.tlsCerts` (default true) turns it off. The change feed gains `tls_changed` (a new fingerprint on a service that had another) and `tls_expiring` (first scan that sees less than 14 days left). The `DHCP` listener (`discovery.dhcpListen`, default false) reads DISCOVER, REQUEST and INFORM broadcasts through an AF_PACKET socket that is never written to, on the interfaces of the scan targets, at most 50 packets a second, and hands host name, vendor class and the parameter list to the scan; the setup writes the CAP_NET_RAW drop-in when it is on and a check warns when the right is missing. The three discovery switches also appear on the settings page.
- v0 (amendment 44) - slice 39 is built: IPv6. A device keeps one IPv6 address in `devices.ip6` (migration `0016_ipv6`, numbered 0016 because 0016 was free; the column is `NOT NULL DEFAULT ''` like `ip`, not nullable) and is still identified by its MAC; a unique index keeps an address on one device, and an address that moves to another MAC leaves the first. The `NDP` collector (`internal/collector/ndp*.go`) sends one echo to `ff02::1` on every interface that holds an address inside a scan target of either family, reads the neighbour table over rtnetlink and attaches each neighbour to the device with its MAC or creates a device without an IPv4 address. It chooses a stable global or unique local address before others, the one built from the MAC first, link local last; `discovery.ipv6` (default true) turns it off. Scan targets may be IPv6 of /112 or narrower inside `fc00::/7` or `fe80::/10`, or public with `allowPublicTargets`; a wider prefix is refused with a pointer to discovery. IPv6 targets decide which interfaces are scanned and which devices go offline; hosts are found by the neighbour table, not by sweeping. The service scan also connects to the IPv6 address; a port open on both addresses is one service, a port open only on IPv6 is a row with `services.ip` set (the unique key is now device, ip, port, proto). The manual device body, the CSV import (`ip6` column), search, sorting, the change feed, notifications and the exports know the address; an IPv6 literal typed into `ip` is stored as `ip6`.
- v0 (amendment 43) - slice 37 is built: the panel speaks English and Russian. `web/src/i18n` holds `en.ts` (every key), `ru.ts` (the same keys), `t(key, params)` with `{name}` placeholders and Intl plural forms, `tRich` for texts that hold elements, and `formatDateTime`. The language is chosen in the user menu, kept in `localStorage` (`netscribe.lang`), falls back to the browser language and sets `<html lang>`. A known server error shows in Russian (keys `apiError.*`), an unknown one keeps the server text; the audit log, the notifications and the texts of the settings schema stay English because the server writes them. Tests check equal keys and placeholders, the plural forms, the English style rules, and that no component holds a literal text.
- v0 (amendment 42) - slice 38 is built: `POST /api/devices/{id}/wake` (`scans:run`) sends the magic packet of the stored device (collector `Waker`, `internal/collector/wol.go`), the panel gets a "Wake on LAN" button, an "Open" link for web services and a "Copy ssh command" button (`web/src/lib/links.ts`). A refusal (no MAC, no local subnet, public broadcast) answers 422 and does not use up the 10 seconds; the audit action is `device_wake`. A broadcast address is found only for IPv4 subnets of /30 or wider.
- v0 (amendment 41) - the plan gets slices 31 to 43 for the work that remained after slice 30: backup and restore in the panel (31), Prometheus `/metrics` (32), the health page (33), the API reference page (34), a second factor and the list of sessions (35), single sign-on with OIDC (36), the Russian interface (37), Wake on LAN and service links (38), IPv6 (39), scored device detection with TLS certificate and passive DHCP signals (40), optional automatic updates with a rollback (41), Playwright end to end tests (42) and a large network check (43). Each slice names its files, its rules and its acceptance criteria; the new routes, audit actions (`backup_create`, `device_wake`, `totp_enable`, `totp_disable`, `totp_reset`, `totp_failed`, `session_revoke`, `oidc_login`, `oidc_login_failed`, `oidc_user_create`, `auto_update_request`, `auto_update_rollback`) and config keys (`metrics`, `auth.requireTotp`, `auth.oidc`, `discovery.ipv6`, `discovery.dhcpListen`, `discovery.tlsCerts`, `updates.auto`, `updates.window`) are copied into sections 4.3, 7, 9.8 and 9.6 by the slice that builds them. Two decisions to know: slice 36 adds the first dependencies since the plan began (`go-oidc` and `oauth2`) because a hand written token check is a risk, and slice 35 seals the second factor secrets under a key file, so a copy of the database alone does not hold them.
- v0 (amendment 40) - slice 30: saved filters. A person can save the filter of the inventory, the services page or the containers page under a name and apply it again later. A new table `saved_filters` (migration `0014_saved_filters.sql`) holds them per user; the routes `GET /api/filters?page=`, `POST /api/filters` and `DELETE /api/filters/{id}` work on the filters of the person who asks and need only `topology:read`, so a viewer may keep his own views. A filter is a short query string with a fixed list of keys per page, checked on the server. Saving and deleting a filter is not written to the audit log. The inventory, services and containers pages get a "Saved filters" control.
- v0 (amendment 39) - slice 29: groups, bulk edit and CSV import. A new table `device_groups` (name, optional VLAN number, optional address ranges, migration `0013_groups.sql`) and a nullable `devices.group_id`. A device shows one effective group: the one a person set, else the first group (lowest id) whose ranges contain its address. Groups are managed through `GET/POST /api/groups` and `PATCH/DELETE /api/groups/{id}` (reading needs `topology:read`, the rest `devices:write`); `PATCH /api/devices/{id}` takes `groupId` (`0` clears it). `POST /api/devices/bulk` changes `trusted`, `kind` or `groupId` of up to 200 devices in one transaction. `POST /api/devices/import` creates manual devices from a CSV file, all or none, with `?dryRun=true` to check a file first. Search and saved filters are not part of this slice: they move to slice 30.
- v0 (amendment 38) - slice 28: an overview page and the history of a device. A new table `device_presence` (migration `0012_device_presence.sql`) gets one row per scanned, non-manual device for every completed scan, written by `ApplyResult` in the same transaction, and goes away with its scan (`history.keepScans` is the limit). There is no backfill: the history of a device starts at the upgrade. `GET /api/overview` answers the counts of the overview page and `GET /api/devices/{id}/history` answers uptime, IP changes and outages of one device, both for `topology:read`. The web gets the page `/overview` (a new item in the navigation, the landing page does not change) and a tab "History" in the device panel.
- v0 (amendment 37) - slice 27: trusted devices, notifications and risky services (built and reviewed on the branch `dev`, then merged into `main`). A device has a flag `trusted`, set by a person through `PATCH /api/devices/{id}`; manual devices and every device that exists when the migration runs are trusted. The list can be filtered by `trusted=`. A new package `internal/notify` sends one summary message per scan to the channels of the new config block `notify` (`webhook`, `telegram`, `email`) for the events `device_added`, `device_offline`, `port_opened`, `risky_service` and `scan_failed`. Channel addresses, tokens and passwords are `config.Secret`, live only in the config and never reach the page, the audit log or an export. The block applies without a restart. `GET /api/notifications` lists the channels without secrets and `POST /api/notifications/test` sends a test message, both for `system:manage`. A service gets a computed field `risk` from a fixed rule table (`internal/model/risk.go`), `GET /api/services` takes `risky=true`. The default `scan.ports` gain `21`, `23` and `5900` so that the risk rules can fire on a fresh install; a config that lists its own ports is not changed. The audit log gets `notify_test`.
- v0 (amendment 33) - the specification is translated into English (it was in Russian) and the README and the documents in `docs/` got Russian versions (`README.ru.md`, `docs/*.ru.md`). The console and the installer are complete: every menu and question has a way out (`q`, `quit`, `exit`, `b`), every action that changes something asks first, and the console covers scans, devices, export, SSH hosts and the restore of the previous config (slice 22).
- v0 (amendment 36) - slice 26: the panel follows a flat, restrained visual system. It replaces parts of the slice 17 design (the surface gradient and spotlight, the two drifting spots of light, custom radii). Icons come from Phosphor (`@phosphor-icons/react`, `lucide-react` is removed). Backgrounds are flat and the dark ones come only from `#000000 #181818 #1F1F1F #272727 #313131 #131209` (page `#000000`, cards `#181818`, menus and inputs `#1F1F1F`, muted `#272727`, hover `#313131`); the one gradient is the text of the sign in heading (`.hero-heading`, white to `#9B9B9B` in dark, black to `#666666` in light, 680px wide). `.surface` is a flat card with a border all the way round; `spotlight.ts` is deleted. Radius is Tailwind's own scale (the custom `--radius` tokens are removed). Font sizes sit on Tailwind's type scale, spacing on 0, 2, 4, 8, 12, 16, 24, 32, 40, 48, 64, 80 and 96px. Main buttons are `text-base` semibold with 8px and 12px padding, small header buttons are `text-sm`. Every transition uses `cubic-bezier(0.22, 1, 0.36, 1)` (set as the default timing function), 300ms by default, and moves only transform, opacity or colour: the scan progress bar scales instead of changing width, the online beacon and the update glow animate opacity and transform only, skeletons replace "Loading" text. On a narrow screen the menu is a full height blurred panel whose links arrive 60ms apart (24px rise, capped at 400ms), and its toggle icon turns between the two states. Interface copy has no hyphens inside words and headings and buttons are in sentence case. `web/src/design-rules.test.ts` checks these rules on the source. The ambient particle canvas of slice 17 stays: it is not a gradient and it does not touch layout. Not applied, because they belong to a landing page and not to an application: the intake and page structure of part A, the floating top bar, and the tagline reveal section.
- v0 (amendment 35) - slice 25: scan tuning in the config and the panel. Three keys of `scan`, all applied without a restart and shown in the console and on the Settings page: `portTimeout` (how long one TCP connection of the port scan may take, default `500ms`, from `100ms` to `10s`), `concurrency` (TCP connections the port scan holds open at once, default `256`, from `1` to `512`) and `retryAfter` (the wait before a scheduled scan that failed is run again, default `0` = off, otherwise from `1m` to `24h`). The defaults equal the values that were fixed in the code, so an existing config behaves as before. Only a scan started by the schedule is retried, a failed scan that a person started is not; a retry that fails asks for the next one, and a change of `scan.interval` ends the wait. The other limits (ARP, HTTP, SNMP, nmap concurrency) stay fixed, they are safety limits of section 9.6.
- v0 (amendment 34) - slice 24: updates and settings in the panel. The running version sits in the corner of every page; when `GET https://api.github.com/repos/FlexEbat/Netscribe/releases/latest` (the only address the check asks, every six hours, the answer limited to 1 MiB, nothing about the host is sent, switched off by `updates.check: false`) names a newer release, the version glows and a click asks "Update now" or "Not now", with the release notes and links to the release and to all releases. A `dev` build is never reported as outdated. Updating needs root and the service runs sandboxed, so the panel does not update itself: it leaves a request file (`<state dir>/helper.request`, one word, `update` or `restart`) and the path unit `netscribe-helper.path` starts `netscribe-helper.service` as root, which runs `netscribe helper`. The helper reads the file without following a link, deletes it, uses nothing from it but the word, and for `update` installs only the newest release of this repository after checking the SHA-256 sum against `checksums.txt` of the same release, then refreshes the units with the new program (`netscribe update --units`) and restarts the service; it reports in `/run/netscribe-helper/status.json`. Without the helper (Docker, an install from before this slice) the panel shows the command instead of a button. `sudo netscribe` gained "Update" and `netscribe update [--check] [--yes]`. The settings page edits the same settings as `netscribe config` (the groups come from the same table), as one validated change with a `.bak`; the service may write only its config directory for that, through the drop-in `netscribe.service.d/20-panel.conf` (`ReadWritePaths=`), the system stays read-only. `listen`, TLS, trusted proxies and the SSH hosts are not editable in the panel, so a mistake or a hijacked session cannot lock the owner out or change who can reach the panel; secrets (SNMP communities) can be replaced but are never sent to the page. New permission `system:manage`, administrator only, never in a token. `internal/setup` now imports `config` and `update` (the new std-only package `internal/update`). The audit log gets `update_request`, `restart_request` and `settings_change` (keys only, never values).
- v0 (amendment 32) - slice 23: interface design to the owner's brief. Dark minimalism: a near-black background, matte cards, one electric blue accent, the Geist font (npm packages `@fontsource-variable/geist` and `@fontsource-variable/geist-mono`, OFL license, the font files sit in `dist` and are served from the same origin, the CSP did not change), an animated canvas background of dots and thin lines, blocks that appear one after another, a glow under the cursor on a card. This lifts for slice 23 the slice 17 restriction "animations beyond simple transitions": motion is allowed where it gives feedback, and it is always off under `prefers-reduced-motion`. The default theme is now dark (it was `system`): an unknown or empty value in `localStorage` and in `public/theme-init.js` means `dark`, and the `system` choice stays in the user menu. The light theme is kept and built from the same tokens.
- v0 (amendment 31) - slice 22: the second installer. `scripts/get.sh` installs the `netscribe` command through `install.sh --no-service` and runs `netscribe setup`. `setup` checks the machine, proposes scan targets from the interfaces, writes the config, creates the account and the directories, installs Nmap and Chromium when asked, allows ICMP for the service group, installs the unit and drop-in, starts the service, waits for the panel to answer and creates the first administrator. `netscribe doctor` runs the same checks and changes nothing. Without flags `setup` guides a person through the items in a terminal and at the end offers the console, with flags (`--yes`, `--admin`, `--listen`, `--tls-cert`, `--trusted-proxy` and others) it asks nothing. The bare `netscribe` command in a terminal opens the console: `watch` (the watcher of the service, the panel and the host), the checks, the settings, the accounts, the service. `netscribe config` changes any key of the config with a check, a `.bak` copy and the comments kept. The panel address is chosen from four options (`127.0.0.1`, an interface address, `0.0.0.0`, your own), and for an address beyond loopback the protection is asked: a proxy, TLS or an explicit "no TLS". The classic `install.sh` did not change, except that when it runs from `get.sh` it does not print "Next steps". The new package `internal/setup` imports only `config` (and `update` since amendment 34), and there are no dependencies in `go.mod`. The unit is embedded as a copy, `internal/setup/netscribe.service`, and a test compares it with `deploy/netscribe.service`: a binary cannot embed a file outside its own packages.
- v0 (amendment 30) - two rare gate failures under load on the runner are fixed. The keep-alive interval of the event stream (`heartbeat`) became a field of the API server, 25 seconds by default, and in tests it is set by the unexported field `Options.heartbeat`: before, a test wrote to a package variable while the stream handlers could read it, and `-race` caught that now and then. In `TestAPDFWaitingForItsTurnGivesUpWithItsContext` the wait "the first print took the slot" was replaced by a signal from the printer instead of `time.Sleep`: on a slow runner the second print could take the slot of the first and the test hung. A rule about package variables and pauses was added to section 10. The causes were found by reading the code, the CI logs were not available.
- v0 (amendment 29) - the lockout after failed logins is counted per pair (IP, username), not per account. Five failures in a row from one address under one name lock that pair for 15 minutes (even with the right password), the same user from another address signs in freely, so someone who knows only the name cannot lock the owner out. Unknown names are counted the same way. The counters live in memory (after a restart they start again, the per-IP limit stays), and the table is limited to 10,000 entries. A wrong current password in `PUT /api/auth/password` still locks the account itself: it needs a live session. The downside: guessing one name from many addresses is limited only by 5 attempts per address, and the list of common passwords and the 12-character minimum work against it.
- v0 (amendment 28) - a password that equals the service name after digits and signs are dropped (`Netscribe-2026!`) is also rejected as common. The password list is rebuilt by the script `scripts/update-common-passwords.sh`. Frontend tests for `TopologyCanvas`, the graph nodes, `LinkBar`, `PortsDialog` and `DeviceForm`.
- v0 (amendment 27) - two sign-in items are closed. A password must not be in the built-in list of common passwords (`internal/auth/common_passwords.txt`, about 20 thousand entries of 12 characters or more from public leaks, SecLists, MIT), compared without regard to case, the error is `password is too common` (400). Question 8 of section 18 is closed. The per-IP login limit counts only failed attempts: the server counts an attempt before it checks the password (parallel guessing does not get around the limit) and gives it back if the password is right (`Limiter.Refund`). Successful logins neither use up the limit nor reset the failure counter, so honest users behind one address do not get a 429 because of each other. While 10 failures per minute are accumulated from an address, every attempt from it gets 429, including one with the right password.
- v0 (amendment 26) - `Docker.Watch` takes `targets func() []netip.Prefix` instead of a slice and asks for the targets at each connection, `Docker.Retarget()` is added, and `Scanner.SetConfig` calls it when `scan.targets` or `allowPublicTargets` changes. The container host no longer stays the old one after a config reload.
- v0 (amendment 25) - slice 21 is added: code check, port and installation. The flags `serve --listen` and `serve --auto-port`, the check of `listen` in `Validate`, the method `Store.FailRunningScans`, `Service.Recheck` for checking an open event stream, the scripts `scripts/install.sh` and `scripts/install-build-deps.sh`, the unit `deploy/netscribe.service`, and the files `AGENTS.md`, `CONTRIBUTING.md` and `docs/`.
- v0 (amendment 24) - two decisions of amendment 23 are made precise. Apple iOS is told apart from Cisco IOS by the `vendor` attribute of the OS class: the fact `family=apple ios` gives the kind `host`, while Cisco stays `family=ios` and gets no kind. Identifying one device now writes a change to the feed: an entry `device_changed` of the form `Nmap: <device> changed: kind unknown -> router; system - -> Linux 5.4` belongs to the last completed scan, because the feed is kept per scan (`changes.scan_id`). Without a completed scan no entry is made. If the answer changes nothing, no entry is created. The scan feed now also reports a change of the OS string (`system`).
- v0 (amendment 23) - slice 20 is implemented. `family=ios` does not set a kind, because Nmap uses one family name for Apple iOS and Cisco IOS. An empty value of `discovery.nmapScope` counts as `untyped`. The request `POST /api/devices/{id}/identify` takes the same slot as a scan, so during a scan it answers 409. Identifying one device does not write to the change history.
- v0 (amendment 22) - slice 20 is added: refinement of Nmap and of the discovery logic (only devices with an open port, the OS family as a fact, the scope `discovery.nmapScope`, identifying one device from the panel).
- v0 (amendment 21) - slice 19: Nmap is refined (see the section of slice 19). A check against a real Nmap 7.94 showed that the output is parsed as expected, and that without capabilities Nmap ends with `dnet: Failed to open device`, which shows in the log. Nmap puts Linux hosts in `general purpose`, so it does not set a device kind for them, and the main benefit is the OS string.
- v0 (amendment 20) - an optional Nmap source is added (after slice 18, outside the slice numbering). The keys `discovery.nmap` (`false` by default) and `discovery.nmapPath` (empty or an absolute path), and the flag `netscribe scan --nmap` turns it on for one run; scans from the panel and on schedule follow the key. Nmap runs only for devices that none of SNMP, LLDP, HTTP, mDNS and SSDP identified, with fixed arguments (`-O -n -Pn --privileged --top-ports 100 -oX -`) and an address parsed as IPv4, without a shell and with a minimal environment. Only XML is read, and a guess with accuracy below 85 percent is dropped. The classifier gets the field `nmap` (between `ssdp` and `services`), the rules map Nmap types to device kinds, and the type `general purpose` deliberately types nothing. OS detection needs raw sockets, so the feature is unavailable in the Docker image (without Nmap and without capabilities), and the README describes `setcap`. There is no switch in the panel.
- v0 (amendment 19) - slice 18 is merged into `main` (PR #40), this is the last slice of the plan. The HTTP banner is assembled as `Server`, then `X-Powered-By: ...`, `realm: ...` and `CN: ...` joined with `; `, and if there is only `Server`, the banner equals its value. A name from mDNS is written with the suffix `.local`, marked with the source `mdns`, and in the store fills only an empty `hostname`. The same service from the port scanner and from the HTTP stage is merged in the scheduler (`mergeServices`), so that late input does not overwrite the name or the banner. A scan that found no banner clears the old one. The `mdns` rules compare the type for a full match, the other fields for a substring. The UTF-8 check runs before lowercasing: `strings.ToLower` turns bad bytes into U+FFFD and hides them. Multicast leaves from a socket bound to the interface address, and the answer is accepted only from the subnet of that interface. The new keys `discovery.httpHeaders`, `discovery.mdns` and `discovery.ssdp` are on by default and apply after a restart. Migration `0009_service_banner.sql`.
- v0 (amendment 18) - slice 17 is merged into `main` (PR #38). The theme is kept in `localStorage` under the key `netscribe.theme` (`light`, `dark`, any other value means `system`), with a switch in the user menu. The libraries `sonner` and `react-style-singleton` (scroll locking in Radix dialogs) create a `<style>` element at run time, and the CSP `style-src 'self'` forbids it, so a Vite plugin in `web/vite.config.ts` turns that off, the CSS of the toast is included as a file, and the scroll-lock rule lives in `index.css`. The plugin fails the build if the code of these libraries changes. This also fixes the toasts of slice 15, which would have been unstyled under the CSP. Criterion 6 (1280 and 390 pixels) and the absence of a theme flash on reload are checked by hand in a browser. The pages already had loading, empty and error states, and the slice added an error boundary with a retry button around the page.
- v0 (amendment 17) - slice 16 is merged into `main` (PR #33). The config in the container is mounted at `/data/netscribe.yaml` read-only, the working directory of the image is `/data`, so `netscribe user add` inside the container works without the `--config` flags. The file `netscribe.example.yaml` in a clone has mode 0644, so `compose.yaml` runs `serve --allow-loose-permissions`, and `user add` and other commands through `exec` get the same flag while the example is used; your own config is connected through `NETSCRIBE_CONFIG`, a file with mode 0600 and owner uid 65532. The image is based on `distroless/static:nonroot` and has no Chromium, so PDF export is unavailable in it. The Docker client (slice 11) can only do a unix socket, so `docker-socket-proxy` over TCP does not connect without a bridge, and the README describes this. `.dockerignore` and a docker section in `dependabot.yml` are added. The README has no screenshot: it has to be taken from a running panel.
- v0 (amendment 16) - slice 15 is merged into `main` (PR #31). Only `scan`, `snmp`, `ssh`, `docker`, `history` and `export` apply on the fly; a change of `listen`, `database`, `auth`, `tls`, `audit`, `discovery`, `trustedProxies` or `allowPublicTargets` writes a warning to the log and needs a restart, and a file whose old keys fail validation together with the new ones (for example, public targets without `allowPublicTargets`) is rejected as a whole. A new `scan.interval` restarts the scheduler's wait at once, and `0` turns the schedule off. The event `config.reloaded` carries no data, `config.error` carries `{ "error": "..." }`. Audit: the actions `config_reload` and `config_reload_failed`, the user `system`. The Docker watcher gets the scan targets at start and does not see their change on the fly. The status in section 16 is updated.
- v0 (amendment 15) - slice 18 is added to the specification: HTTP headers, mDNS and SSDP. They were forbidden earlier by slice 9 and moved to open question 11. Slice 9 still does not read banners, slice 18 does that after slice 17. The keys `discovery.httpHeaders`, `discovery.mdns` and `discovery.ssdp` and the security rules in section 9.6 are added.
- v0 (amendment 14) - the default ports in `scan.ports` are now `22, 53, 80, 443, 445, 515, 554, 631, 3389, 8080, 9100`: without 515, 554, 631 and 9100 the classification rules of printers and cameras did not fire. The note about this in amendment 13 no longer applies.
- v0 (amendment 13) - slice 9 is merged into `main`. The migration of the slice is called `0006_services.sql`. `GET /api/devices/{id}` answers `{ "device", "interfaces", "services" }`. `collector.Result` got `ServicesPolled`: a service that did not answer again is deleted only for a device whose ports were scanned in this scan. The `services` collector goes last in the chain and passes the ports found to `classify`. The default list `scan.ports` has no 9100, 515, 631 and 554, so the classification rules of printers and cameras fire only when those ports are added to the config. The page `/services` filters by service name, and a service without a name is found by port number.
- v0 (amendment 12) - slice 8 is merged into `main`. The order of collectors after discovery: `probe`, `snmp`, `lldp`, `snmparp`, then `classify`: LLDP has to know the trunk ports before `snmparp` decides which hosts of the FDB to bind to ports. A live host found by `probe` gets the source `probe` (the same rank as `arp`). `collector.Result` got `FDBPolled`: an `fdb` link disappears only if the forwarding table of one of its devices has been read. `snmparp` polls the devices whose `sysServices` has the bridge or router bit. `classify` works on the fields `descr`, `services`, `port`, `vendor` in that order of priority, and an error in `classify_rules.csv` stops the rules from starting instead of silently turning a line off. Open ports are so far known only from `probe` (22, 80, 443): the rules for 9100, 515, 631 and 554 start to fire with slice 9, when the port scan appears. Hosts found by router tables are not polled over SNMP in the same scan.
- v0 (amendment 11) - slice 7 is merged into `main` (PR #21). The migration of the slice is called `0005_interfaces.sql` and creates only `interfaces`: the table `links` appeared in slice 5. `GET /api/devices/{id}` answers `{ "device", "interfaces" }`. `collector.Result` got the field `LinksPolled`: an `lldp` link is deleted only if one of its devices was polled, and a silent device does not lose links. The source of a device is not lowered, the order is `manual`, `ssh`, `snmp`, `arp`. `oui.csv` holds a starter set of known prefixes, and the full IEEE registry goes into the same file without code changes. In `DevicePanel` the tabs are built on `@radix-ui/react-tabs`. If the SNMP and LLDP collectors are connected, a scan has four progress stages instead of three.
- v0 (amendment 10) - slice 6 is merged into `main` (PR #19). A token never opens `users:manage`, `audit:read` and `tokens:manage`: a stolen token cannot create new tokens. Of the `/api/auth/*` routes only `GET /api/auth/me` is open to a token. The rights of a token are the intersection of its scope and the current role of its owner. The messages of slice 6 are added to section 8.
- v0 (amendment 9) - a manual device accepts an optional field `hostname` (up to 255 characters). It is stated explicitly that a manual device with a MAC or IP already taken by another record answers 409. The message `hostname is longer than 255 characters` is added to section 8.
- v0 (amendment 8) - slice 5 is merged into `main` (PR #16). The table `links` is created by the migration of slice 5, not of slice 7, because manual links are needed earlier. Two messages that were not in the list are added to section 8: `port is longer than 64 characters` and `version is required`.
- v0 (amendment 7) - slices 3 and 4 are merged into `main` (PR #13 and #14), and a status row is added to section 16.
- v0 (amendment 6) - slice 4, criterion 3: the guarantee "they do not move" applies to nodes with saved coordinates.
- v0 (amendment 5) - section 15: the "Do not" items apply in their own slice, and links to the slices that implement the deferred work are added in slices 1, 3, 4 and 12. The content of the slices did not change.
- v0 (amendment 4) - the answer of `GET /api/devices` has the form `{ "devices": [...] }`. The login attempt limit is implemented by its own limiter (`internal/auth/ratelimit.go`), and `golang.org/x/time/rate` is not used.
- v0 (amendment 3) - the project is called Netscribe: the working name netdoc is replaced everywhere (module, binary, cookie, variables, texts). Question 1 of section 18 is closed.
- v0 (amendment 2) - section 9 "Security", authentication, roles and multi-user mode, manual device addition and extended discovery are added. Slices 2, 5, 6 and 8 are new, the others moved.
- v0 - a draft for finalization. The contracts are not frozen. Section 18 lists the open questions. After they are answered the version rises to v1 and the contracts are frozen.

---

## 0. How to read this file

This is the source of truth of the project. Read it before every task and obey it to the letter.

- Names of tables, fields, types, functions and routes come from here. Do not invent your own.
- The contract you need is not here → STOP, issue a `CONTRACT GAP` block (section 14). Do not write code with an invented type.
- Only the project owner changes this file. Every change of a contract raises the version at the top of the file.
- Work one slice at a time. Stages and slices are in section 16, go through it from top to bottom.
- While the version is v0, contracts may be edited. From version v1 they are frozen.

---

## 1. Project

A panel for documenting a local network. The service scans the network on a schedule and on a button (ARP, SNMP, LLDP, SSH, Docker), keeps an inventory of devices, IP addresses, links, services and containers, draws the topology and hands out the documentation in Markdown, HTML, PDF and Draw.io. One binary, the web panel is embedded. Devices are found automatically, and what cannot be discovered is added by hand. The panel is multi-user: sign-in by login and password, three roles (`viewer`, `operator`, `admin`), an audit log.

Who it is for: small and medium businesses without network documentation, and students who have to hand it in.

Why: documentation goes stale. The service rebuilds it from the live network and shows what changed since the last scan.

Goal of v1: a working panel with topology, inventory, containers, export and access control that passes the check gate. Not a platform: no multi-tenancy (several organizations in one instance), no alerting, no traffic monitoring and no device management.

Security boundaries (they apply in all slices):

- The service scans only the targets from the config. By default only the private ranges of RFC 1918 are allowed. Public addresses are turned on by the explicit flag `allowPublicTargets`.
- The service only reads. SNMP: GET, GETNEXT, GETBULK, no SET. SSH: a fixed set of read commands. Docker: only list requests and the event stream.
- Access to the panel only after sign-in. Rights are checked on the server for every route. The panel listens on `127.0.0.1` by default. The full list of security parameters is in section 9, and it is mandatory for every slice.
- Secrets (SNMP community, paths to keys) do not get into logs, the API and exports.

---

## 2. Stack

Backend:

- Go (the current stable version, pinned in `go.mod`), in v1 Linux only
- `net/http` + `chi`, logs through `log/slog`
- SQLite through `modernc.org/sqlite` (pure Go, no CGO), `goose` migrations, queries through `sqlc`
- `gosnmp` (SNMP v2c), `golang.org/x/crypto/ssh`, the official Docker Go client, `fsnotify`, `gopkg.in/yaml.v3`
- `golang.org/x/crypto/argon2` (passwords), `crypto/tls` from the standard library
- `chromedp` only for PDF export

Frontend:

- React, TypeScript strict, Vite
- Tailwind CSS, shadcn/ui (components are copied into the repository)
- React Flow (`@xyflow/react`) for the topology, Recharts for charts
- TanStack Query for server state, React Router for routes
- The built frontend is embedded in the binary through `go:embed`

Tests and checks: `go test`, `gofmt`, `go vet`, `golangci-lint` (including `gosec`), `govulncheck`, vitest, eslint (with `jsx-a11y`), prettier, `tsc`, `npm audit`.

Delivery: a native binary (the main way) and a Docker image with `compose.yaml`.

No ORM, no PostgreSQL in v1, no Redux or other state managers, no CSS-in-JS, no GraphQL and gRPC, no message brokers. One process, one binary, one database file. Authentication is our own (users and sessions in SQLite), and there are no external providers in v1.

---

## 3. Folder structure

```
cmd/
  netscribe/
    main.go                   subcommands serve, scan, devices, export, user, setup, doctor
    setup.go                  flags of setup and doctor, the rest is in internal/setup
  seed/
    main.go                   a demo network for development and screenshots, account dev from NETSCRIBE_DEV_PASSWORD
internal/
  config/
    config.go                 config structs, YAML loading, Validate, type Secret
    watch.go                  fsnotify and SIGHUP, atomic swap of the config
  auth/
    password.go               argon2id: hash, check, password rules
    common_passwords.txt      list of common passwords to reject (go:embed)
    session.go                sessions and access tokens: issue, check, revoke
    rbac.go                   roles, permissions, the table "role - permissions"
    ratelimit.go              login attempt limit
  model/
    model.go                  domain types and constants (section 4)
    risk.go                   slice 27: the fixed table of risky ports and the function that rates a service
  notify/
    notify.go                 slice 27: events of a finished scan to messages, one per channel
    webhook.go, telegram.go, email.go   the three channel types
  store/
    store.go                  Open(path), the interface Repo, ErrNotFound
    apply.go                  ApplyResult: merging a scan result into the database, writing changes
    migrations/               goose, files NNNN_<topic>.sql, one migration per slice, numbered in slice order
    queries/                  SQL for sqlc
    db/                       sqlc code, generated, do not edit by hand
  collector/
    collector.go              the interface Collector, Input, Result
    arp.go                    ARP warm-up and reading /proc/net/arp
    snmp.go                   sysName, sysDescr, ifTable
    lldp.go                   neighbors from the LLDP-MIB
    snmparp.go                ARP tables and forwarding tables (FDB) of routers and switches
    probe.go                  ICMP and TCP probing of routable subnets
    classify.go               device kind by rules, the rules are in classify_rules.csv
    oui.go, oui.csv           vendor by MAC (built-in table)
    services.go               TCP connect scan of a list of ports
    httpbanner.go             HTTP(S) headers on open web ports (slice 18)
    mdns.go, ssdp.go          mDNS and SSDP queries in the local segment (slice 18)
    ssh.go                    fixed read commands
    docker.go                 containers, networks, events
    scanner.go                scan orchestration, schedule, writing to store, events
  events/
    hub.go                    event bus for SSE
  setup/
    env.go                    Env: everything the package does to the machine; real and fake
    checks.go                 checks: Diagnose returns []Finding (OK, Info, Warn, Fail)
    setup.go                  the steps of setup and Doctor
    listen.go                 choice of the panel address and its protection (TLS, proxy)
    settings.go, yamledit.go  config editor: groups of settings, get/set/show/edit, YAML with comments
    watch.go                  the watcher: samples, events, screen
    console.go                the console menu
    render.go                 config, unit, drop-in, choosing targets from interfaces
    prompt.go, ui.go          questions and output without external libraries
    netscribe.service         a copy of deploy/netscribe.service
  render/
    layout.go                 layered layout that respects saved coordinates
    svg.go                    SVG diagram
    mermaid.go                Mermaid graph
    markdown.go
    drawio.go
    html.go
    pdf.go
    templates/                html/template
  api/
    router.go                 the route table (method, path, permission, handler), serving the SPA
    middleware.go             security headers, limits, authentication, CSRF, permission check, audit
    auth.go, users.go, tokens.go, audit.go
    devices.go, links.go, scans.go, topology.go, containers.go, services.go, changes.go
    export.go
    sse.go
web/
  embed.go                    go:embed dist
  src/
    main.tsx
    api/
      client.ts               fetch wrapper and response types (a mirror of section 4)
      events.ts               SSE subscription
    components/
      ui/                     shadcn/ui primitives
      DeviceNode.tsx, TopologyCanvas.tsx, DevicePanel.tsx
      ScanBar.tsx, ExportMenu.tsx, StatusBadge.tsx, EmptyState.tsx
      DeviceForm.tsx, RoleBadge.tsx, UserMenu.tsx, RequirePermission.tsx
    pages/
      Login.tsx, Account.tsx, Topology.tsx, Inventory.tsx, Containers.tsx, Services.tsx, Changes.tsx
      Users.tsx, Audit.tsx
    lib/                      pure logic without React (IP sorting, filters, formatting, permissions.ts)
  public/
    theme-init.js             theme choice before the first paint, an external file (there are no inline scripts)
  tests/
deploy/
  Dockerfile
  compose.yaml                the service in production
  compose.lab.yaml            test lab
  lab/                        lab configs
testdata/                     snmpwalk fixtures, /proc/net/arp, golden files
netscribe.example.yaml
Makefile
.air.toml, .golangci.yml, sqlc.yaml
SECURITY.md
```

Placement rules:

- SQL lives only in `internal/store/migrations` and `internal/store/queries`. The code in `internal/store/db` is generated by sqlc.
- The package `collector` does not import `store`. A collector returns a `Result`, and `scanner` writes it through `Repo.ApplyResult`.
- The package `render` does not import `collector` and `api`. It takes `model.Topology` and `[]model.Change`.
- The package `api` contains no SQL and does not call collectors directly. It uses `store.Repo`, `scanner` and `render`.
- The frontend talks to the server only through `web/src/api/`. Components do not call `fetch` themselves.
- Pure logic (parsers, layout, validation, IP sorting) lives in functions without network and database, so that it can be tested without them.
- Values of type `config.Secret` are not logged, not serialized to JSON and do not get into exports.
- Routes are registered only through the table in `internal/api/router.go` (method, path, permission, handler). Direct registration through `mux.Handle` is forbidden. A route without a permission is not registered, and public routes are marked explicitly.
- The package `auth` does not import `api` and `store`: it gets data through the interface `AuthRepo`.
- The package `setup` imports only `config`. Everything it does to the machine (files, processes, network, accounts) goes through `setup.Env`, so tests do not touch `/etc` and do not start processes.
- Only middleware checks permissions. Handlers do not compare roles.
- The frontend hides unavailable actions according to `web/src/lib/permissions.ts`. This is a convenience, and the protection works on the server.

---

## 4. Data contract (draft)

Time is stored in UTC, in SQLite it is TEXT in RFC 3339 format. Column names in the database are `snake_case`, Go fields are `CamelCase`, JSON fields are `camelCase`.

### 4.1 Database schema

The schema is shown in its final form. Each table is created by the migration of the slice that uses it (section 16), and the columns needed later are added by the migrations of the following slices (`ALTER TABLE`). The table `devices` in slice 1 is created without the columns `manual`, `label`, `notes`, `kind_locked`, `version`, `updated_by`.

```sql
CREATE TABLE devices (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	mac           TEXT NOT NULL DEFAULT '',        -- lowercase aa:bb:cc:dd:ee:ff, empty if unknown
	ip            TEXT NOT NULL DEFAULT '',        -- may be empty for a manual device
	hostname      TEXT NOT NULL DEFAULT '',
	vendor        TEXT NOT NULL DEFAULT '',
	kind          TEXT NOT NULL DEFAULT 'unknown', -- router, switch, ap, firewall, server, nas, printer, camera, iot, host, unknown
	description   TEXT NOT NULL DEFAULT '',        -- sysDescr or uname
	source        TEXT NOT NULL,                   -- arp, probe, snmp, ssh, local, manual
	online        INTEGER NOT NULL DEFAULT 1,      -- 0 or 1
	manual        INTEGER NOT NULL DEFAULT 0,      -- 1: created by hand, scans neither delete nor mark it offline
	label         TEXT NOT NULL DEFAULT '',        -- a name from a person, shown instead of hostname
	notes         TEXT NOT NULL DEFAULT '',
	kind_locked   INTEGER NOT NULL DEFAULT 0,      -- 1: the kind was set by a person, scans do not change it
	version       INTEGER NOT NULL DEFAULT 1,      -- grows on every edit by a person, optimistic locking
	updated_by    INTEGER REFERENCES users(id) ON DELETE SET NULL,
	first_seen_at TEXT NOT NULL,
	last_seen_at  TEXT NOT NULL,
	x             REAL,                            -- canvas coordinates, NULL until moved
	y             REAL
);
CREATE UNIQUE INDEX devices_mac ON devices(mac) WHERE mac <> '';
-- slice 27, migration 0011_device_trust.sql:
-- ALTER TABLE devices ADD COLUMN trusted INTEGER NOT NULL DEFAULT 0;   -- 1: a person marked it as known
-- UPDATE devices SET trusted = 1;                                      -- everything that exists at migration time counts as known
CREATE UNIQUE INDEX devices_ip_nomac ON devices(ip) WHERE mac = '' AND ip <> '';

CREATE TABLE interfaces (
	id        INTEGER PRIMARY KEY AUTOINCREMENT,
	device_id INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
	name      TEXT NOT NULL,
	mac       TEXT NOT NULL DEFAULT '',
	ip        TEXT NOT NULL DEFAULT '',
	up        INTEGER NOT NULL DEFAULT 1,
	UNIQUE (device_id, name, ip)
);

CREATE TABLE links (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	a_device_id  INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
	a_port       TEXT NOT NULL DEFAULT '',
	b_device_id  INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
	b_port       TEXT NOT NULL DEFAULT '',
	source       TEXT NOT NULL,                    -- lldp, fdb, manual
	last_seen_at TEXT NOT NULL,
	CHECK (a_device_id < b_device_id),
	UNIQUE (a_device_id, a_port, b_device_id, b_port)
);

CREATE TABLE services (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	device_id     INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
	port          INTEGER NOT NULL,
	proto         TEXT NOT NULL,                   -- tcp, udp
	name          TEXT NOT NULL DEFAULT '',
	first_seen_at TEXT NOT NULL,
	last_seen_at  TEXT NOT NULL,
	UNIQUE (device_id, port, proto)
);

CREATE TABLE containers (
	id              TEXT PRIMARY KEY,              -- full Docker id
	device_id       INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
	name            TEXT NOT NULL,
	image           TEXT NOT NULL,
	state           TEXT NOT NULL,                 -- running, exited, paused, restarting, created, dead
	compose_project TEXT NOT NULL DEFAULT '',
	ports           TEXT NOT NULL DEFAULT '[]',    -- JSON, an array of PortMapping
	networks        TEXT NOT NULL DEFAULT '[]',    -- JSON, an array of ContainerNetwork
	first_seen_at   TEXT NOT NULL,
	last_seen_at    TEXT NOT NULL
);

CREATE TABLE scans (
	id              INTEGER PRIMARY KEY AUTOINCREMENT,
	target          TEXT NOT NULL,                 -- targets separated by commas
	status          TEXT NOT NULL,                 -- running, done, failed
	started_at      TEXT NOT NULL,
	finished_at     TEXT,
	error           TEXT NOT NULL DEFAULT '',
	device_count    INTEGER NOT NULL DEFAULT 0,
	link_count      INTEGER NOT NULL DEFAULT 0,
	container_count INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE changes (
	id        INTEGER PRIMARY KEY AUTOINCREMENT,
	scan_id   INTEGER NOT NULL REFERENCES scans(id) ON DELETE CASCADE,
	kind      TEXT NOT NULL,   -- device_added, device_online, device_offline, device_changed,
	                           -- link_added, link_removed, container_added, container_removed
	entity_id TEXT NOT NULL,
	summary   TEXT NOT NULL,
	at        TEXT NOT NULL
);

CREATE TABLE saved_filters (                  -- slice 30, migration 0014_saved_filters.sql
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	page       TEXT NOT NULL,                      -- inventory, services, containers
	name       TEXT NOT NULL COLLATE NOCASE,       -- 1 to 40 characters, no control characters
	query      TEXT NOT NULL,                      -- a canonical query string, at most 300 characters
	created_at TEXT NOT NULL,
	UNIQUE (user_id, page, name)
);

CREATE TABLE device_groups (                  -- slice 29, migration 0013_groups.sql ("groups" is an SQLite keyword)
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	name        TEXT NOT NULL UNIQUE COLLATE NOCASE,   -- 1 to 40 characters, no control characters
	description TEXT NOT NULL DEFAULT '',              -- up to 200 characters
	vlan        INTEGER,                               -- 1 to 4094, NULL when the group is not a VLAN
	ranges      TEXT NOT NULL DEFAULT '[]',            -- JSON, an array of up to 16 CIDR strings (IPv4)
	version     INTEGER NOT NULL DEFAULT 1,
	created_at  TEXT NOT NULL
);
-- ALTER TABLE devices ADD COLUMN group_id INTEGER REFERENCES device_groups(id) ON DELETE SET NULL;
CREATE INDEX devices_group ON devices(group_id);

CREATE TABLE device_presence (                -- slice 28, migration 0012_device_presence.sql
	scan_id   INTEGER NOT NULL REFERENCES scans(id) ON DELETE CASCADE,
	device_id INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
	online    INTEGER NOT NULL,               -- 1 when this scan saw the device
	ip        TEXT NOT NULL DEFAULT '',       -- the address the device had in this scan
	PRIMARY KEY (scan_id, device_id)
) WITHOUT ROWID;
CREATE INDEX device_presence_device ON device_presence(device_id);

CREATE TABLE users (
	id                   INTEGER PRIMARY KEY AUTOINCREMENT,
	username             TEXT NOT NULL UNIQUE COLLATE NOCASE,
	display_name         TEXT NOT NULL DEFAULT '',
	password_hash        TEXT NOT NULL,            -- argon2id, PHC format
	role                 TEXT NOT NULL,            -- viewer, operator, admin
	disabled             INTEGER NOT NULL DEFAULT 0,
	must_change_password INTEGER NOT NULL DEFAULT 0,
	failed_logins        INTEGER NOT NULL DEFAULT 0,
	locked_until         TEXT,
	created_at           TEXT NOT NULL,
	last_login_at        TEXT
);

CREATE TABLE sessions (
	id_hash      TEXT PRIMARY KEY,                 -- SHA-256 of the cookie value, the identifier itself is not stored
	user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	csrf_token   TEXT NOT NULL,
	created_at   TEXT NOT NULL,
	last_seen_at TEXT NOT NULL,
	expires_at   TEXT NOT NULL,                    -- absolute lifetime
	ip           TEXT NOT NULL DEFAULT '',
	user_agent   TEXT NOT NULL DEFAULT ''
);

CREATE TABLE api_tokens (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	name         TEXT NOT NULL,
	prefix       TEXT NOT NULL,                    -- the first 8 characters, for the list
	token_hash   TEXT NOT NULL UNIQUE,             -- SHA-256 of the token
	scope        TEXT NOT NULL,                    -- read, write; not above the role of the owner
	created_at   TEXT NOT NULL,
	expires_at   TEXT NOT NULL,
	last_used_at TEXT,
	revoked      INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE audit_log (
	id        INTEGER PRIMARY KEY AUTOINCREMENT,
	at        TEXT NOT NULL,
	user_id   INTEGER,                             -- NULL if the user is unknown
	username  TEXT NOT NULL DEFAULT '',
	action    TEXT NOT NULL,                       -- list in section 9.8
	entity    TEXT NOT NULL DEFAULT '',
	entity_id TEXT NOT NULL DEFAULT '',
	result    TEXT NOT NULL,                       -- ok, denied, error
	ip        TEXT NOT NULL DEFAULT '',
	detail    TEXT NOT NULL DEFAULT ''             -- one line, no secrets
);
```

Device identity: by MAC if it is known, otherwise by IP. A device with the same MAC and a new IP updates the row and does not create a new one. A device that is not in a completed scan gets `online = 0` and stays in the database. A discovered device that matches by IP a record without a MAC (including a manual one) completes that record with the MAC and the scan data and does not create a new row. Devices with `manual = 1` and links with `source = 'manual'` are neither deleted nor marked offline by scans. Fields set by a person (`label`, `notes`, and also `kind` when `kind_locked = 1`) are not overwritten by scans.

### 4.2 Go types (`internal/model/model.go`)

```go
type DeviceKind string

const (
	KindRouter   DeviceKind = "router"
	KindSwitch   DeviceKind = "switch"
	KindAP       DeviceKind = "ap"
	KindFirewall DeviceKind = "firewall"
	KindServer   DeviceKind = "server"
	KindNAS      DeviceKind = "nas"
	KindPrinter  DeviceKind = "printer"
	KindCamera   DeviceKind = "camera"
	KindIoT      DeviceKind = "iot"
	KindHost     DeviceKind = "host"
	KindUnknown  DeviceKind = "unknown"
)

type Device struct {
	ID          int64      `json:"id"`
	MAC         string     `json:"mac"`
	IP          string     `json:"ip"`
	Hostname    string     `json:"hostname"`
	Vendor      string     `json:"vendor"`
	Kind        DeviceKind `json:"kind"`
	Description string     `json:"description"`
	Source      string     `json:"source"`
	Online      bool       `json:"online"`
	Manual      bool       `json:"manual"`
	Label       string     `json:"label"`
	Notes       string     `json:"notes"`
	KindLocked  bool       `json:"kindLocked"`
	Version     int64      `json:"version"`
	FirstSeenAt time.Time  `json:"firstSeenAt"`
	LastSeenAt  time.Time  `json:"lastSeenAt"`
	X           *float64   `json:"x"`
	Y           *float64   `json:"y"`
}

type Interface struct {
	ID       int64  `json:"id"`
	DeviceID int64  `json:"deviceId"`
	Name     string `json:"name"`
	MAC      string `json:"mac"`
	IP       string `json:"ip"`
	Up       bool   `json:"up"`
}

type Link struct {
	ID         int64     `json:"id"`
	ADeviceID  int64     `json:"aDeviceId"` // always less than BDeviceID
	APort      string    `json:"aPort"`
	BDeviceID  int64     `json:"bDeviceId"`
	BPort      string    `json:"bPort"`
	Source     string    `json:"source"`
	LastSeenAt time.Time `json:"lastSeenAt"`
}

type Service struct {
	ID          int64     `json:"id"`
	DeviceID    int64     `json:"deviceId"`
	Port        int       `json:"port"`
	Proto       string    `json:"proto"`
	Name        string    `json:"name"`
	FirstSeenAt time.Time `json:"firstSeenAt"`
	LastSeenAt  time.Time `json:"lastSeenAt"`
}

type PortMapping struct {
	HostIP        string `json:"hostIp"`
	HostPort      int    `json:"hostPort"`
	ContainerPort int    `json:"containerPort"`
	Proto         string `json:"proto"`
}

type ContainerNetwork struct {
	Name string `json:"name"`
	IP   string `json:"ip"`
}

type Container struct {
	ID             string             `json:"id"`
	DeviceID       int64              `json:"deviceId"`
	Name           string             `json:"name"`
	Image          string             `json:"image"`
	State          string             `json:"state"`
	ComposeProject string             `json:"composeProject"`
	Ports          []PortMapping      `json:"ports"`
	Networks       []ContainerNetwork `json:"networks"`
	FirstSeenAt    time.Time          `json:"firstSeenAt"`
	LastSeenAt     time.Time          `json:"lastSeenAt"`
}

type Scan struct {
	ID             int64      `json:"id"`
	Target         string     `json:"target"`
	Status         string     `json:"status"` // running, done, failed
	StartedAt      time.Time  `json:"startedAt"`
	FinishedAt     *time.Time `json:"finishedAt"`
	Error          string     `json:"error"`
	DeviceCount    int        `json:"deviceCount"`
	LinkCount      int        `json:"linkCount"`
	ContainerCount int        `json:"containerCount"`
}

type Change struct {
	ID       int64     `json:"id"`
	ScanID   int64     `json:"scanId"`
	Kind     string    `json:"kind"`
	EntityID string    `json:"entityId"`
	Summary  string    `json:"summary"`
	At       time.Time `json:"at"`
}

type Topology struct {
	Devices    []Device    `json:"devices"`
	Links      []Link      `json:"links"`
	Containers []Container `json:"containers"`
}
```

The types of users and access (in the same package). The table "role - permissions" lives in `internal/auth/rbac.go` and repeats section 9.3.

```go
type Role string

const (
	RoleViewer   Role = "viewer"
	RoleOperator Role = "operator"
	RoleAdmin    Role = "admin"
)

type Permission string

const (
	PermTopologyRead Permission = "topology:read"
	PermExportRun    Permission = "export:run"
	PermTokensManage Permission = "tokens:manage"
	PermScansRun     Permission = "scans:run"
	PermDevicesWrite Permission = "devices:write"
	PermAuditRead    Permission = "audit:read"
	PermUsersManage  Permission = "users:manage"
)

type User struct {
	ID                 int64      `json:"id"`
	Username           string     `json:"username"`
	DisplayName        string     `json:"displayName"`
	Role               Role       `json:"role"`
	Disabled           bool       `json:"disabled"`
	MustChangePassword bool       `json:"mustChangePassword"`
	CreatedAt          time.Time  `json:"createdAt"`
	LastLoginAt        *time.Time `json:"lastLoginAt"`
}

// UserRecord lives only inside store and auth and does not go to the API.
type UserRecord struct {
	User
	PasswordHash string     `json:"-"`
	FailedLogins int        `json:"-"`
	LockedUntil  *time.Time `json:"-"`
}

type APIToken struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	Scope      string     `json:"scope"` // read, write
	CreatedAt  time.Time  `json:"createdAt"`
	ExpiresAt  time.Time  `json:"expiresAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
	Revoked    bool       `json:"revoked"`
}

type AuditEntry struct {
	ID       int64     `json:"id"`
	At       time.Time `json:"at"`
	UserID   *int64    `json:"userId"`
	Username string    `json:"username"`
	Action   string    `json:"action"`
	Entity   string    `json:"entity"`
	EntityID string    `json:"entityId"`
	Result   string    `json:"result"` // ok, denied, error
	IP       string    `json:"ip"`
	Detail   string    `json:"detail"`
}
```

Types of manual input:

```go
type ManualDevice struct {
	MAC, IP, Hostname, Label, Notes string
	Kind                            DeviceKind
}

type DeviceEdit struct { // a nil field is not changed
	Label   *string
	Notes   *string
	Kind    *DeviceKind // a non-empty value sets kind_locked = 1
	Version int64       // the version the editor saw, a required field
}

type ManualLink struct {
	ADeviceID, BDeviceID int64
	APort, BPort         string
}
```

Types of collector input (in the same package). `DeviceKey` refers to a device before it has an `id`: MAC takes priority over IP.

```go
type DeviceKey struct {
	MAC string
	IP  string
}

type DeviceInput struct {
	Key         DeviceKey
	Hostname    string
	Vendor      string
	Description string
	Kind        DeviceKind
	Source      string
}

type InterfaceInput struct {
	Device DeviceKey
	Name   string
	MAC    string
	IP     string
	Up     bool
}

type LinkInput struct {
	A, B         DeviceKey
	APort, BPort string
	Source       string
}

type ServiceInput struct {
	Device DeviceKey
	Port   int
	Proto  string
	Name   string
}

type ContainerInput struct {
	Device         DeviceKey
	ID, Name       string
	Image, State   string
	ComposeProject string
	Ports          []PortMapping
	Networks       []ContainerNetwork
}
```

A device has no fields `owner`, `location` and `vlan` in v0. If you need them - `CONTRACT GAP`.

### 4.3 Config (YAML)

The type `config.Secret` replaces the value with `***` when printed through `String()`, `MarshalJSON` and `slog`.

```yaml
listen: 127.0.0.1:8080
database: ./netscribe.db
allowPublicTargets: false

scan:
  targets: [192.168.1.0/24]
  interval: 15m                  # 0 turns the schedule off
  ports: [21, 22, 23, 53, 80, 443, 445, 515, 554, 631, 3389, 5900, 8080, 9100]   # an empty list turns the port scan off
  portTimeout: 500ms             # slice 25: one TCP connection of the port scan, 100ms to 10s
  concurrency: 256               # slice 25: connections held open at once, 1 to 512
  retryAfter: 0                  # slice 25: wait before a failed scheduled scan is retried, 0 = off, else 1m to 24h
  offlineAfter: 3                # slice 46: scans in a row that must miss a device before it goes offline, 1 to 20

snmp:
  communities: [public]          # Secret
  timeout: 2s

ssh:
  knownHosts: ~/.ssh/known_hosts
  hosts:
    - address: 192.168.1.10
      user: audit
      keyFile: ~/.ssh/netscribe_ed25519    # keys only, no passwords

docker:
  enabled: true
  socket: /var/run/docker.sock

history:
  keepScans: 200

audit:
  keepDays: 365

auth:
  sessionIdleTimeout: 8h         # from 15m to 24h
  sessionMaxAge: 168h            # not less than sessionIdleTimeout, not more than 720h
  minPasswordLength: 12          # not less than 12
  maxFailedLogins: 5             # from 3 to 20
  lockoutDuration: 15m
  argon2:
    memoryKiB: 65536             # not less than 19456
    iterations: 3                # not less than 2
    parallelism: 2               # not less than 1

tls:
  certFile: ""                   # certFile and keyFile are set together or not at all
  keyFile: ""

trustedProxies: []               # CIDRs of reverse proxies whose X-Forwarded-* are accepted

discovery:
  routerTables: true             # ARP and FDB over SNMP from known routers and switches
  httpHeaders: true              # slice 18: HTTP(S) headers on open web ports
  mdns: true                     # slice 18: one mDNS query in the local segment
  ssdp: true                     # slice 18: one SSDP M-SEARCH query in the local segment
  nmap: false                    # optional: nmap -O for devices that nothing else identified
  nmapPath: ""                   # empty: look for nmap in PATH, otherwise an absolute path
  probeRoutedTargets: false      # ICMP and TCP probing of subnets behind a router

export:
  chromePath: ""                 # empty: look for chromium and google-chrome in PATH

updates:
  check: true                    # slice 24: ask GitHub whether a newer release exists, applied without a restart

notify:                          # slice 27: applied without a restart
  events: [device_added, scan_failed]   # any of: device_added, device_offline, port_opened, risky_service, scan_failed; slice 46 adds device_online, tls_expiring, address_changed, link_down, device_flapping
  flapCount: 3                   # slice 46: changes within an hour that make a device flap, 2 to 20
  quietHours: ""                 # slice 46: "22:00-07:00", local; messages wait and go out as one summary
  maintenance: []                # slice 46: - {from: 2026-12-01T22:00, to: 2026-12-02T02:00, group: Lab}; no group means every device
  channels:                      # an empty list turns notifications off
    - name: ops                  # 1 to 32 characters, letters, digits, - and _, unique
      type: webhook              # webhook, telegram, email; slice 46 adds ntfy and gotify
      url: https://example.org/hook          # Secret, webhook, ntfy and gotify, http or https
      format: json               # slice 46: webhook only: json, slack, discord, teams
    - name: push                 # slice 46: type ntfy: url, topic (Secret), token (Secret, optional)
      type: ntfy
      url: https://ntfy.sh
      topic: my-lan-alerts
    - name: gotify               # slice 46: type gotify: url, token (Secret)
      type: gotify
      url: https://gotify.example.org
      token: ""
    - name: phone
      type: telegram
      botToken: ""               # Secret
      chatId: ""                 # Secret
    - name: mail
      type: email
      host: smtp.example.org     # STARTTLS is required
      port: 587
      user: ""
      password: ""               # Secret
      from: netscribe@example.org
      to: [admin@example.org]
```

---

## 5. Contracts of data access and of collectors (draft)

### 5.1 `store.Repo`

`internal/store/store.go` exports exactly this:

```go
type Repo interface {
	ListDevices(ctx context.Context, f DeviceFilter) ([]model.Device, error)
	GetDevice(ctx context.Context, id int64) (model.Device, error)            // ErrNotFound
	SetDevicePosition(ctx context.Context, id int64, x, y float64) error      // ErrNotFound
	ListInterfaces(ctx context.Context, deviceID int64) ([]model.Interface, error)
	ListLinks(ctx context.Context) ([]model.Link, error)
	ListServices(ctx context.Context, deviceID int64) ([]model.Service, error) // 0 means all devices
	ListContainers(ctx context.Context) ([]model.Container, error)
	Topology(ctx context.Context) (model.Topology, error)                      // one read transaction

	CreateDevice(ctx context.Context, in model.ManualDevice, userID int64) (model.Device, error)         // ErrConflict
	UpdateDevice(ctx context.Context, id int64, e model.DeviceEdit, userID int64) (model.Device, error)  // ErrNotFound, ErrVersionConflict
	DeleteDevice(ctx context.Context, id int64) error                                                     // ErrNotFound
	CreateLink(ctx context.Context, in model.ManualLink) (model.Link, error)                             // ErrNotFound, ErrConflict
	DeleteLink(ctx context.Context, id int64) error                                                       // ErrNotFound, ErrNotManual

	StartScan(ctx context.Context, target string) (model.Scan, error)
	FinishScan(ctx context.Context, id int64, status, errMsg string) error
	ListScans(ctx context.Context, limit int) ([]model.Scan, error)
	GetScan(ctx context.Context, id int64) (model.Scan, error)                 // ErrNotFound

	ApplyResult(ctx context.Context, scanID int64, r collector.Result) error
	ListChanges(ctx context.Context, limit int) ([]model.Change, error)
	PruneScans(ctx context.Context, keep int) error
}

type DeviceFilter struct {
	Online *bool
	Kind   model.DeviceKind
	Query  string
}
```

`AuthRepo` (the same package) stores users, sessions, tokens and the audit:

```go
type AuthRepo interface {
	CountUsers(ctx context.Context) (int, error)
	CreateUser(ctx context.Context, u model.UserRecord) (model.User, error)         // ErrConflict
	GetUserByName(ctx context.Context, username string) (model.UserRecord, error)   // ErrNotFound
	GetUser(ctx context.Context, id int64) (model.User, error)                      // ErrNotFound
	ListUsers(ctx context.Context) ([]model.User, error)
	UpdateUser(ctx context.Context, id int64, role *model.Role, disabled *bool) (model.User, error) // ErrNotFound, ErrLastAdmin
	SetPassword(ctx context.Context, id int64, hash string, mustChange bool) error  // revokes the sessions of the user
	RecordLogin(ctx context.Context, id int64, ok bool, lockAfter int, lockFor time.Duration) error
	DeleteUser(ctx context.Context, id int64) error                                 // ErrNotFound, ErrLastAdmin

	CreateSession(ctx context.Context, s SessionRecord) error
	GetSession(ctx context.Context, idHash string) (SessionRecord, model.User, error) // ErrNotFound
	TouchSession(ctx context.Context, idHash string, now time.Time) error
	DeleteSession(ctx context.Context, idHash string) error
	DeleteUserSessions(ctx context.Context, userID int64) error
	PruneSessions(ctx context.Context, now time.Time) error

	CreateToken(ctx context.Context, t TokenRecord) (model.APIToken, error)
	GetTokenByHash(ctx context.Context, hash string) (TokenRecord, model.User, error) // ErrNotFound
	ListTokens(ctx context.Context, userID int64) ([]model.APIToken, error)
	RevokeToken(ctx context.Context, id, userID int64) error                         // ErrNotFound
	TouchToken(ctx context.Context, id int64, now time.Time) error

	AddAudit(ctx context.Context, e model.AuditEntry) error
	ListAudit(ctx context.Context, f AuditFilter) ([]model.AuditEntry, error)
	PruneAudit(ctx context.Context, keepDays int) error
}
```

`SessionRecord`, `TokenRecord` and `AuditFilter` are declared in `store` and hold the columns of the matching tables (section 4.1).

Rules:

- The first argument is always `context.Context`. The error "not found" is `store.ErrNotFound`, not `nil` and not a panic. The other errors of the package: `ErrConflict` (a uniqueness violation), `ErrVersionConflict`, `ErrNotManual` (an attempt to delete a link that a scan found), `ErrLastAdmin`.
- `Open(path string)` turns on `journal_mode = WAL`, `foreign_keys = ON`, `busy_timeout = 5000`. For `":memory:"` it sets `SetMaxOpenConns(1)`.
- `ApplyResult` works in one transaction: merging devices by identity, upsert of interfaces, links, services and containers, marking the missing ones (`online = 0`, deleting vanished links, services and containers), writing to `changes`, updating the scan counters.
- `ApplyResult` does not touch devices with `manual = 1` and links with `source = 'manual'` (it neither marks them offline nor deletes them). Vanished links are deleted only with the source `lldp` and `fdb`.
- `ApplyResult` is called only for a scan in which the discovery stage passed. A failed scan changes no state and marks no devices offline.
- `Query` is trimmed at the edges. An empty string after trimming means there is no filter. A match is searched as a substring in `ip`, `mac`, `hostname`, `vendor` without regard to case. The selection is done in Go: `LIKE` in SQLite knows case only for ASCII.
- Sorting by IP is done in Go, by the numeric value of the address.

### 5.2 Collectors

`internal/collector/collector.go`:

```go
type Input struct {
	Targets []netip.Prefix
	Devices []model.Device // live devices after the discovery stage
	Config  config.Config
}

type Result struct {
	Devices    []model.DeviceInput
	Interfaces []model.InterfaceInput
	Links      []model.LinkInput
	Services   []model.ServiceInput
	Containers []model.ContainerInput
}

type Collector interface {
	Name() string
	Collect(ctx context.Context, in Input) (Result, error)
}
```

Rules:

- The order in `scanner`: `arp` (discovery in the L2 segment) → `probe` (routable subnets, if enabled) → `snmparp` (ARP and FDB of routers and switches) → reverse DNS → `snmp` → `lldp` → `services` → `classify` → `ssh` → `docker`. `classify` makes no network requests: it sets `Kind` from the vendor, SNMP data, LLDP capabilities and open ports.
- A collector error after the discovery stage does not fail the scan: the error is written to the log, the other collectors work, and the scan status is `done`. A discovery error gives the status `failed`.
- Merging the results of several collectors by `DeviceKey`: a non-empty value wins over an empty one. On a conflict the source wins by priority `ssh`, `snmp`, `arp`. `Kind = unknown` never overwrites a known kind.
- Each collector gets its dependencies through an interface (`snmpClient`, `dialer`, `sshRunner`, `dockerAPI`), so that tests can substitute fakes.
- Every goroutine ends when `ctx` is cancelled. There are no goroutine leaks.

---

## 6. UI components

They live in `web/src/components/` and are used in all slices. Do not write your own buttons, fields and tables in pages.

The shadcn/ui primitives are added with the CLI command in the slice that uses them: `button`, `card`, `table`, `badge`, `tabs`, `sheet`, `dropdown-menu`, `input`, `skeleton`, `sonner`, `tooltip`, `dialog`, `alert-dialog`, `select`, `textarea`, `label`, `alert`.

Own components:

| component         | props                                                               |
| ----------------- | ------------------------------------------------------------------- |
| `StatusBadge`     | `online: boolean`                                                   |
| `EmptyState`      | `title`, `text`, `action?` (slot)                                   |
| `ScanBar`         | `scan: Scan or null`, `onStart()`, `progress?`                      |
| `DeviceNode`      | a React Flow node, `data: { device, containerCount }`               |
| `TopologyCanvas`  | `topology: Topology`, `onMove(id, x, y)`, `onSelect(id or null)`    |
| `DevicePanel`     | `deviceId: number`, `onClose()`                                     |
| `ExportMenu`      | `formats: ('md', 'html', 'pdf', 'drawio')[]`                        |
| `DeviceForm`      | `device?: Device` (empty: create), `onSubmit(values)`, `onCancel()` |
| `RoleBadge`       | `role: Role`                                                        |
| `UserMenu`        | `user: User`, `onLogout()`                                          |
| `RequirePermission` | `permission: Permission`, `fallback?`, children                   |

There is no separate showcase route. A component that no slice uses is not written.

---

## 7. Routes and API

### 7.1 HTTP API

| method and path                      | what it does                                                      | permission      | response codes         |
| ------------------------------------ | ----------------------------------------------------------------- | --------------- | ---------------------- |
| `GET /healthz`                       | liveness check, no data                                           | public          | 200                    |
| `POST /api/auth/login`               | body `{ "username", "password" }`, sets the session cookie       | public          | 200, 400, 401, 429     |
| `POST /api/auth/logout`              | ends the session                                                  | sign-in only    | 204                    |
| `GET /api/auth/me`                   | the current user, their permissions, the CSRF token               | sign-in only    | 200, 401               |
| `PUT /api/auth/password`             | change your own password (current and new)                        | sign-in only    | 204, 400, 401          |
| `GET /api/topology`                  | devices, links, containers in one answer                          | `topology:read` | 200                    |
| `GET /api/devices?online=&kind=&q=&trusted=&group=` | list of devices, the answer is `{ "devices": [...] }`   | `topology:read` | 200, 400               |
| `POST /api/devices`                  | manual add; 409 if the MAC or IP is taken by another record       | `devices:write` | 201, 400, 409          |
| `GET /api/devices/{id}`              | a device, its interfaces and services                             | `topology:read` | 200, 404               |
| `GET /api/filters?page=`             | the saved filters of the caller for one page, `{ "filters": [...] }`, newest first | `topology:read` | 200, 400               |
| `POST /api/filters`                  | body `{ page, name, query }`, at most 20 per user and page          | `topology:read` | 201, 400, 409          |
| `DELETE /api/filters/{id}`           | only the caller's own; another person's filter is 404               | `topology:read` | 204, 404               |
| `POST /api/devices/bulk`             | body `{ "ids": [1, 2], "trusted": true, "kind": "camera", "groupId": 3 }`, every field but `ids` optional, `groupId` 0 clears; all or none | `devices:write` | 200, 400, 404 |
| `POST /api/devices/import`           | body is CSV (`Content-Type: text/csv`, at most 1 MiB and 1000 rows), creates manual devices, all or none; `?dryRun=true` only checks | `devices:write` | 201, 200 for a dry run, 400, 409, 413 |
| `GET /api/groups`                    | the groups with the number of devices in each, `{ "groups": [...] }` | `topology:read` | 200                    |
| `POST /api/groups`                   | body `{ name, description, vlan, ranges }`                         | `devices:write` | 201, 400, 409          |
| `PATCH /api/groups/{id}`             | same fields, all optional, `version` required                      | `devices:write` | 200, 400, 404, 409     |
| `DELETE /api/groups/{id}`            | the devices of the group lose it, they are not deleted             | `devices:write` | 204, 404               |
| `GET /api/devices/{id}/history`      | uptime, addresses and outages of one device over the stored scans  | `topology:read` | 200, 404               |
| `GET /api/overview`                  | the counts, the last scan and the last changes for the overview page | `topology:read` | 200                  |
| `PATCH /api/devices/{id}`            | edit `label`, `notes`, `kind`, `trusted`, `groupId` (0 clears), the field `version` is required | `devices:write` | 200, 400, 404, 409 |
| `DELETE /api/devices/{id}`           | delete a device                                                   | `devices:write` | 204, 404               |
| `PUT /api/devices/{id}/position`     | body `{ "x": 1, "y": 2 }`, saves the coordinates                  | `devices:write` | 204, 400, 404          |
| `POST /api/links`                    | a manual link between devices                                     | `devices:write` | 201, 400, 404, 409     |
| `DELETE /api/links/{id}`             | delete a manual link                                              | `devices:write` | 204, 404, 409          |
| `GET /api/containers`                | list of containers                                                | `topology:read` | 200                    |
| `GET /api/services?deviceId=&risky=` | list of services, each with a computed `risk`                    | `topology:read` | 200, 400               |
| `GET /api/scans`                     | the latest scans                                                  | `topology:read` | 200                    |
| `POST /api/scans`                    | starts a scan                                                     | `scans:run`     | 202, 409               |
| `GET /api/scans/{id}`                | one scan                                                          | `topology:read` | 200, 404               |
| `GET /api/changes?limit=`            | the change feed, newest on top                                    | `topology:read` | 200, 400               |
| `GET /api/events`                    | the SSE stream                                                    | `topology:read` | 200                    |
| `GET /api/export/{format}`           | `md`, `html`, `pdf`, `drawio`, a file with `Content-Disposition`  | `export:run`    | 200, 404, 503          |
| `GET /api/users`                     | list of users                                                     | `users:manage`  | 200                    |
| `POST /api/users`                    | create a user (name, role, temporary password)                    | `users:manage`  | 201, 400, 409          |
| `PATCH /api/users/{id}`              | change the role, disable                                          | `users:manage`  | 200, 400, 404, 409     |
| `PUT /api/users/{id}/password`       | set a new password, turns on `must_change_password`               | `users:manage`  | 204, 400, 404          |
| `DELETE /api/users/{id}`             | delete a user                                                     | `users:manage`  | 204, 404, 409          |
| `GET /api/tokens`                    | your own access tokens                                            | `tokens:manage` | 200                    |
| `POST /api/tokens`                   | issue a token, the value is returned once                         | `tokens:manage` | 201, 400, 409          |
| `DELETE /api/tokens/{id}`            | revoke a token                                                    | `tokens:manage` | 204, 404               |
| `GET /api/audit?limit=&before=`      | the audit log with filters                                        | `audit:read`    | 200, 400               |
| `GET /api/version`                   | running version, newest release and its notes, state of the helper | session         | 200                    |
| `POST /api/update/check`             | asks GitHub now, at most once in 30 seconds                       | `system:manage` | 200, 409               |
| `POST /api/update`                   | asks the helper to install the newest release                     | `system:manage` | 202, 409, 501          |
| `POST /api/system/restart`           | asks the helper to restart the service                            | `system:manage` | 202, 409, 501          |
| `GET /api/settings`                  | every setting with its value, default and whether it applies at once | `system:manage` | 200                 |
| `GET /api/notifications`             | channels with name, type and the events sent, no secrets          | `system:manage` | 200                    |
| `POST /api/notifications/test`       | body `{ "channel": "ops" }`, sends one test message, at most once in 10 seconds per channel | `system:manage` | 200, 400, 404, 429, 502 |
| `PUT /api/settings`                  | body `{ "changes": { "scan.interval": "30m" } }`, one checked save | `system:manage` | 200, 400               |

SSE events: `scan.started`, `scan.progress` (data `{ scanId, stage, done, total }`), `scan.finished`, `topology.changed`, `config.reloaded`, `config.error`. The `config.*` events go only to users with the permission `users:manage`.

### 7.2 Interface pages

| path            | what it shows                                                   |
| --------------- | --------------------------------------------------------------- |
| `/`             | the topology, the device side panel by `?device=<id>`           |
| `/groups`       | the groups: name, VLAN, ranges, number of devices, create, edit, delete |
| `/overview`     | devices online and offline, what is new, scan health, the last changes |
| `/inventory`    | the table of devices and IPs, search, filters                   |
| `/containers`   | the table of containers                                         |
| `/services`     | the table of services                                           |
| `/changes`      | the change feed and a chart of the number of devices per scan   |
| `/login`        | sign-in                                                         |
| `/account`      | change password, access tokens                                  |
| `/users`        | user management (permission `users:manage`)                     |
| `/audit`        | the audit log (permission `audit:read`)                         |

Rules:

- API responses are JSON, fields in `camelCase`. An error: `{ "error": "text" }` with a fitting code.
- A non-numeric `id` (`/api/devices/abc`) gives 404, not 500 and not 400.
- One scan runs at a time. `POST /api/scans` during a scan answers 409.
- The request body is limited to 1 MiB.
- All paths outside `/api` and `/healthz` serve the embedded `index.html`, and React Router does the routing.
- The `pdf` export without a Chrome found answers 503 with a text on how to get a PDF by printing the HTML.
- Any route except `/healthz` and `POST /api/auth/login` needs a session (cookie) or a token (`Authorization: Bearer`). No authentication - 401, no permission - 403.
- Unsafe methods (`POST`, `PUT`, `PATCH`, `DELETE`) with a session need the header `X-CSRF-Token`, and a token does not need it.
- An access token does not call `/api/users`, `/api/audit` and `/api/auth/*` (except `GET /api/auth/me`).
- The texts of the 401 and 403 answers do not reveal whether a user or a resource exists.
- The "permission" column of table 7.1 is the route table from `internal/api/router.go`. A route without a permission is not registered.

---

## 8. Validation

`config.Validate() error` (returns `errors.Join`) and the checks of API input. Pure functions without network and database.

Config rules:

- Each target in `scan.targets` is a valid CIDR.
- A target is IPv4. IPv6 is not supported in version 1, because discovery goes through ARP.
- The prefix of an IPv4 target is not wider than `/16`.
- A target lies in the ranges of RFC 1918 unless `allowPublicTargets` is on.
- `scan.interval` is `0` or not less than `1m`.
- `snmp.timeout` is from `1s` to `30s`.
- `ssh.hosts[].keyFile` is required for every host.
- `auth.sessionIdleTimeout` is from `15m` to `24h`, `auth.sessionMaxAge` is not less than the idle time and not more than `720h`.
- `auth.minPasswordLength` is not less than 12, `auth.maxFailedLogins` is from 3 to 20.
- The `auth.argon2` parameters are not below `memoryKiB 19456`, `iterations 2`, `parallelism 1`.
- `tls.certFile` and `tls.keyFile` are set together or not at all.
- Each element of `trustedProxies` is a valid CIDR.
- `listen` not on loopback without `tls` and without `trustedProxies` → a warning in the log that the traffic goes unencrypted. The start is not blocked.

API rules:

- The `x` and `y` of a position are finite numbers with an absolute value of at most 100000.
- `limit` is an integer from 1 to 500, 50 by default.
- An unknown export `format` is 404.
- A username matches `^[a-z0-9._-]{3,32}$`, the role is one of `viewer`, `operator`, `admin`.
- A password is from `auth.minPasswordLength` to 128 characters, is not equal to the username and is not in the list of common passwords.
- A manual device: `ip` is empty or a valid address, `mac` is empty or valid (converted to lowercase with colons), at least one of the fields `ip`, `mac`, `label` is not empty, `label` is up to 100 characters, `notes` up to 2000, `hostname` up to 255 characters (optional), `kind` is from the set `DeviceKind`.
- A link: both devices exist and differ, the port is up to 64 characters.
- A token: the name is from 1 to 64 characters, the scope is `read` or `write`, the lifetime is from 1 to 365 days.

Error messages are in English, one line each: `target is not a valid CIDR`, `target is wider than /16`, `target is outside private ranges`, `scan interval is below 1m`, `snmp timeout is out of range`, `ssh host has no key file`, `position is not finite`, `limit is out of range`, `username is invalid`, `password is shorter than the minimum`, `password is longer than 128 characters`, `password equals username`, `password is too common`, `port is longer than 64 characters`, `hostname is longer than 255 characters`, `token name is invalid`, `scope is unknown`, `scope is above your role`, `token lifetime is out of range`, `too many active tokens`, `before is not valid`, `result is unknown`, `from is not a date`, `to is not a date`, `filter is too long`, `version is required`, `role is unknown`, `ip is not valid`, `mac is not valid`, `device has no ip, mac or label`, `label is longer than 100 characters`, `notes are longer than 2000 characters`, `link connects a device to itself`, `session timeout is out of range`, `argon2 parameters are below the minimum`, `tls needs both certFile and keyFile`, `token lifetime is out of range`, `only IPv4 targets are supported`, `min password length is below 12`, `max failed logins is out of range`, `trusted proxy is not a valid CIDR`.

---

## 9. Security (a guide, mandatory for all slices)

The principle: deny by default, minimal rights, the service only reads the network. All parameters below are set in advance. A parameter changes only through `CONTRACT GAP` (section 14). A slice does not weaken a parameter for the convenience of development.

### 9.1 Threat model

What we protect:

- the network map and the inventory (they reveal the topology and the weak points);
- credentials for access to devices (SNMP community, SSH keys);
- accounts, sessions and tokens of the panel;
- the ability to start scans from the host's network;
- access to the Docker socket of the host.

Whom we protect against:

- a network visitor without an account;
- a user with a low role who tries to get higher rights;
- content from the network: hostname, `sysDescr` and container names are controlled by third parties;
- a stolen session or token.

Outside the protection of v1: an attacker with access to the file system of the host (they read the config and the database) and attacks on the network equipment itself.

| threat                    | measure                                                                                                | where it is checked             |
| ------------------------- | ------------------------------------------------------------------------------------------------------ | ------------------------------- |
| password guessing         | argon2id, account lockout, per-IP attempt limit, the same answer to any login error                    | slice 2                         |
| session theft or fixation | a random identifier, a hash in the database, `HttpOnly`, `SameSite=Strict`, a new identifier at sign-in, revoking sessions | slices 2 and 6 |
| CSRF                      | `SameSite=Strict` and the header `X-CSRF-Token` for unsafe methods                                     | slice 2                         |
| XSS through network data  | escaping on output, CSP without inline scripts, a ban on `dangerouslySetInnerHTML`                     | every slice that shows data     |
| privilege escalation      | a route table with a permission, a check on the server, deny by default                                | slices 2, 3, 5, 6               |
| secret leak               | the type `Secret`, a log filter, secrets only in the config                                            | slices 0, 7, 10                 |
| scanner abuse             | targets from the config, RFC 1918 by default, concurrency limits, the permission `scans:run`, audit    | slices 1 and 3                  |
| service overload          | limits on body and headers, timeouts, SSE and PDF limits                                               | slices 3 and 13                 |
| access through the Docker socket | a read-only socket, `docker-socket-proxy` is recommended                                        | slices 11 and 16                |
| vulnerable dependencies   | `govulncheck`, `npm audit`, Dependabot                                                                 | slice 16                        |

### 9.2 Authentication

| parameter                 | value                                                                                                         |
| ------------------------- | ------------------------------------------------------------------------------------------------------------- |
| password hash             | argon2id, memory 64 MiB, 3 passes, parallelism 2, salt 16 bytes, key 32 bytes, PHC format. The lower bound (OWASP): 19 MiB, 2 passes, parallelism 1 |
| rehashing                 | at a successful sign-in, if the parameters in the hash are weaker than the current ones                       |
| password length           | from 12 to 128 characters, any Unicode characters, no composition rules, not equal to the username, not in the list of common passwords (case-insensitive) |
| username                  | `^[a-z0-9._-]{3,32}$`, case is not distinguished                                                              |
| answer to a login error   | always 401 and the text `invalid username or password`: a wrong password, an unknown user, a locked or disabled account |
| timing equalization       | for an unknown user a check against a dummy hash is performed                                                 |
| lockout at sign-in        | 5 failed sign-ins in a row from one IP under one name lock that pair for 15 minutes, a successful sign-in resets the counter of the pair |
| per-IP limit              | 10 failed sign-in attempts per minute from one IP (a right password does not use up the limit), the answer is 429 with the header `Retry-After` |
| session identifier        | 32 random bytes from `crypto/rand`, base64url, only SHA-256 in the database                                   |
| session cookie            | `netscribe_session`, `HttpOnly`, `SameSite=Strict`, `Path=/`, `Secure` over HTTPS                             |
| session lifetime          | 8 hours without activity, 7 days absolute, a new identifier at every sign-in                                  |
| session limit             | 10 per user, the oldest is displaced                                                                          |
| session revocation        | at sign-out, password change, role change, disabling and deleting a user                                      |
| CSRF token                | 32 random bytes per session, returned in `GET /api/auth/me`, sent in `X-CSRF-Token`                           |
| access token              | `ndt_` and 32 random bytes in base64url, SHA-256 and a prefix of 8 characters in the database, the value is shown once |
| token scope               | `read` (viewer rights) or `write` (operator rights), not above the role of the owner, never gives `users:manage` and `audit:read` |
| token lifetime            | 90 days by default, 365 at most, there are no eternal ones, no more than 20 active per user                   |

First start and service rules:

- There is no default password. While the database has no users, all routes except `/healthz` answer 503 with the text `no users: run "netscribe user add"`.
- `netscribe user add <name> --role admin` reads the password from the terminal without echo or from stdin (`--password-stdin`). There is no argument with a password.
- An account with `must_change_password` can only change its password.
- The last administrator cannot be deleted, disabled or demoted.
- Authentication cannot be turned off.

### 9.3 Roles and permissions

| permission      | what it allows                                                                             | viewer | operator | admin |
| --------------- | ------------------------------------------------------------------------------------------ | ------ | -------- | ----- |
| `topology:read` | reading the topology, inventory, services, containers, changes, the event stream           | yes    | yes      | yes   |
| `export:run`    | exporting the documentation                                                                | yes    | yes      | yes   |
| `tokens:manage` | issuing and revoking your own tokens                                                       | yes    | yes      | yes   |
| `scans:run`     | starting a scan                                                                            | no     | yes      | yes   |
| `devices:write` | manual adding, editing and deleting of devices and manual links, node positions on the canvas | no  | yes      | yes   |
| `audit:read`    | reading the audit log                                                                      | no     | no       | yes   |
| `users:manage`  | managing users, the `config.*` events                                                      | no     | no       | yes   |
| `system:manage` | the settings page, the update and the restart of the service (slice 24)                    | no     | no       | yes   |

Rules:

- Only middleware checks permissions, by the route table. Handlers do not compare roles.
- A route without a permission in the table is not registered: registration panics at start. Deny by default.
- The routes `/healthz` and `POST /api/auth/login` are public, the others need a session or a token. The routes `/api/auth/*` except sign-in need only a sign-in, without a permission.
- A user does not change their own role and does not disable themselves.
- The interface hides unavailable actions according to `web/src/lib/permissions.ts`. This is a convenience, and the protection works on the server.
- There are no object permissions: all users see the whole network (section 18).

Multi-user work:

- The topology is shared. Node positions: the last write wins.
- Edits of devices go with optimistic locking by `version`. A mismatch gives 409, and the interface offers to load the current data.
- Every significant action is written to the audit log (9.8).

### 9.4 Transport and headers

- The panel listens on `127.0.0.1:8080` by default. An address beyond loopback without TLS and without a trusted proxy gives a warning in the log and a banner for administrators in the interface.
- TLS: built-in (`tls.certFile`, `tls.keyFile`, TLS 1.2 at minimum) or a reverse proxy. The headers `X-Forwarded-For` and `X-Forwarded-Proto` are accepted only from the addresses in `trustedProxies`, otherwise they are ignored.
- `Strict-Transport-Security: max-age=31536000` is sent only over HTTPS.
- Headers on all responses:
  - `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; style-src-attr 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'`
  - `X-Content-Type-Options: nosniff`
  - `Referrer-Policy: no-referrer`
  - `X-Frame-Options: DENY`
  - `Permissions-Policy: camera=(), microphone=(), geolocation=()`
  - `Cross-Origin-Opener-Policy: same-origin`
  - `Cache-Control: no-store` for all `/api` paths
- There are no inline scripts. Scripts are included only as external files.
- CORS is not enabled: same-origin only.
- The HTML export is served as an attachment (`Content-Disposition: attachment`) with its own `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; img-src data:` and `X-Content-Type-Options: nosniff`.

### 9.5 Input, output and resources

- Data from the network (hostname, `sysName`, `sysDescr`, container names, images) is untrusted. When written to the database it is cut to 255 characters, and control characters are removed. It is shown only through escaping mechanisms: React, `html/template`, an XML encoder. `dangerouslySetInnerHTML` is forbidden by an eslint rule.
- Queries to the database are only parameterized (sqlc). There is no SQL built from strings.
- The request body is at most 1 MiB, the headers at most 16 KiB.
- Server timeouts: `ReadHeaderTimeout` 10 s, `ReadTimeout` 30 s, `WriteTimeout` 60 s, `IdleTimeout` 120 s. SSE and PDF export are excluded from `WriteTimeout`, they have their own deadlines.
- SSE: no more than 5 connections per user. PDF: one render at a time, no longer than 60 seconds.
- File paths from user input are not accepted. The names of exported files are formed by the server.

### 9.6 Scanning

- Targets only from the config. By default only RFC 1918, not wider than `/16`. Public addresses are turned on by the flag `allowPublicTargets`.
- Concurrency limits: 128 ARP warm-up sends, 256 TCP connections per scan, 32 concurrent SNMP requests, 4 SSH hosts. One scan runs at a time.
- Starting a scan needs the permission `scans:run`. The minimum interval of the schedule is 1 minute.
- Adding a device by hand probes nothing.
- Probing routable subnets (`discovery.probeRoutedTargets`) is off by default.
- Slice 18: HTTP reads only the status line and the response headers of `HEAD /`, without a body and without following redirects, with a limit of 8 KiB and 2 seconds per request. Certificate verification is off only for reading headers, and no credentials or cookies are sent. mDNS and SSDP go out only into the local segments of the host, and the address from `LOCATION` in an SSDP answer is never requested. Everything that came over the network is untrusted: it is cut by length and cleaned of control characters.
- SNMP: in v1 only v2c, and the community goes in clear text. The README requires a read-only community and an ACL on the device. The client has no write method, so SNMP SET is impossible.
- SSH: keys only, `known_hosts` is checked strictly, the commands are fixed, a separate account without write rights. The key file permissions are not wider than `0600`, otherwise the host is skipped.
- Docker: the socket is connected read-only. `docker-socket-proxy` allowing only `containers`, `networks`, `events` is recommended. The risk of socket access is described in the README.

- Slice 27: notifications are the only traffic the service starts toward an address that a person typed. The addresses come from the config only, never from the API or the page. A request has a 5 second timeout, follows no redirect, reads at most 4 KiB of the answer and is retried once after 5 seconds. One message per channel per scan, at most 20 lines, the rest as `and N more`. Text that came from the network (host names, banners, container names) is cut by length and cleaned of control characters before it is put into a message; Telegram gets plain text without a parse mode, an e-mail subject has no line breaks. E-mail needs STARTTLS and checks the certificate. A failed delivery is logged without the address or the token and never fails a scan.

### 9.7 Secrets and data on disk

- Secrets (`snmp.communities`, paths to SSH keys, and since slice 27 the webhook URL, the Telegram token and chat id and the SMTP password) live only in the config. The permissions of the config file are not wider than `0600`, otherwise the service refuses to start. The flag `--allow-loose-permissions` allows a start with a warning for environments such as a bind mount in Docker.
- The database file is created with permissions `0600`, the data directory with `0700`. There is no database encryption in v1, and the protection is at the OS level (section 18).
- Hashes of passwords, tokens and sessions are not returned by the API, not logged and do not get into exports.
- Passwords, tokens, cookie values, the `Authorization` header and communities are forbidden in logs (`slog`). The filter is covered by a test.
- The export contains no secrets, credentials or user data.

### 9.8 Audit

These events are written: `login`, `login_failed`, `logout`, `password_change`, `user_create`, `user_update`, `user_delete`, `user_password_reset`, `token_create`, `token_revoke`, `scan_start`, `device_create`, `device_edit`, `device_delete`, `link_create`, `link_delete`, `export`, `config_reload`, `config_reload_failed`, `access_denied`, `notify_test`, and since slice 29 `device_wake`, `group_create`, `group_edit`, `group_delete`, `device_bulk_edit`, `device_import`.

An entry holds the time, the user, the IP, the result (`ok`, `denied`, `error`) and one line of description without secrets. The API cannot change or delete entries: old entries are deleted only by the cleanup by `audit.keepDays` (365 by default). Only the permission `audit:read` reads the log.

### 9.9 Dependencies and delivery

- `govulncheck ./...` and `npm audit --omit=dev --audit-level=high` are run by the command `make audit` in CI. They are not part of the local `make gate`, because they need the network.
- Versions are pinned (`go.sum`, `package-lock.json`). Dependabot watches `go.mod`, npm and the base Docker image.
- Docker image: a minimal final image, `read_only: true`, `cap_drop: [ALL]`, `security_opt: [no-new-privileges:true]`. The process does not run as root where possible (access to the socket is solved through `group_add`).
- Releases are published with a checksum file (`checksums.txt`).
- The repository holds `SECURITY.md` with the procedure for reporting vulnerabilities.

---

## 10. Tests

Tests are derived from the acceptance criteria of a slice, not from ready code. The criteria are written in section 16 before the code is written. A test encodes a criterion and does not repeat the implementation.

A forbidden kind of test: "wrote a device, read it, the values matched". Such a test is green on a broken merge by MAC and on duplicates alike.

At least this for every slice:

- a test for every acceptance criterion that has a checkable condition;
- a test for the error path (a target outside the allowed ranges, an SNMP timeout, a missing Docker socket, a non-existent id);
- tests of pure logic (parsers, layout, validation, IP sorting) without network and without a database.

How to build tests:

- Database: `store.Open(":memory:")`, a new one for every test. Tests do not touch the file `netscribe.db`.
- Network: collectors take interfaces (`snmpClient`, `dialer`, `sshRunner`, `dockerAPI`), and tests substitute fakes. SNMP answers are taken from recorded `snmpwalk` output in `testdata/`.
- HTTP: `httptest` on top of `api.NewRouter` with an in-memory database and a fake scanner.
- Time: packages take `clock func() time.Time`, and tests substitute a fixed one.
- Renderers: golden files in `testdata/*.golden` plus structural checks (the XML parses, the number of `mxCell` cells equals the number of devices, containers and links plus two service ones). Golden files are updated with the flag `-update` and checked by eye in review.
- Permissions: one test walks the whole route table and checks three cases for each route: without sign-in - 401, a role without the permission - 403, a role with the permission - neither 401 nor 403. Registering a route without a permission panics, and this is checked too.
- Security: tests for headers (on `/`, `/api/*`, errors and export), for the attributes of the session cookie, and for passwords, hashes, tokens and communities not getting into logs, API answers and exports.
- Isolation and time: a test does not write to package variables that background goroutines read (a substitutable value is passed as a struct field or an argument). A test does not wait "long enough" with `time.Sleep`: it waits for a signal from a channel or polls with a deadline. A pause is allowed only where the test checks that an event did not happen.
- Integration tests against `deploy/compose.lab.yaml` live under the build tag `lab` and are not part of the gate.
- Frontend: vitest for the pure logic from `web/src/lib/`. Components are checked by hand against the criteria of the slice.

---

## 11. Checks and the gate

`Makefile`:

```
make fmt     # gofmt -w, prettier --write
make lint    # gofmt -l (empty output), go vet, golangci-lint, sqlc diff, eslint, prettier --check
make check   # tsc --noEmit
make test    # go test -race ./..., vitest run
make gate    # lint, check, test
make audit   # govulncheck and npm audit, needs the network, runs in CI, not part of gate
make gen     # sqlc generate
make dev     # air (backend) and vite (frontend) in parallel
make build   # build the frontend, then go build into one binary
```

`make gate` red → the slice is not closed. Fixes for the gate are made in the same pass.

What each command catches:

- gofmt and prettier - formatting differences;
- go vet and golangci-lint (including gosec) - unused code, unhandled errors, suspicious constructs, unsafe calls;
- sqlc diff - the generated code fell behind the SQL;
- eslint - dead imports, React hooks with wrong dependencies, a11y errors, `dangerouslySetInnerHTML`;
- govulncheck and npm audit (in CI, by the command `make audit`) - known vulnerabilities of dependencies;
- tsc - types, including a mismatch with the types of section 4;
- go test -race - acceptance criteria and races;
- vitest - the pure logic of the frontend.

---

## 12. Text convention

Code, comments, commits, logs, interface texts, validation messages and the README are in English. This file was written in Russian during the draft and was translated into English in amendment 33.

Commits, Conventional Commits, a fixed format:

```
type(scope): summary
```

- `type` from the set `feat|fix|test|refactor|chore|docs`;
- `scope` from the set `config|store|collector|render|api|web|deploy`;
- `summary` in the imperative, lowercase at the start, no period, up to 50 characters;
- the body only to explain *why*, not *what*;
- commit along the way in small steps, not with one commit at the end. Each commit passes `make check` where possible.

Examples: `feat(collector): add arp warmup sweep`, `test(store): cover mac identity merge`.

Writing rules for all the prose of the project (commits, comments, README): active voice, specifics instead of general phrases, no introductory turns, no long dash, no intensifying adverbs. A comment explains the reason for a decision and does not retell the neighboring line. Do not leave commented-out code.
Before you write the README look at [https://docs.github.com/en](https://docs.github.com/en), [https://github.com/matiassingers/awesome-readme](https://github.com/matiassingers/awesome-readme), [https://www.makeareadme.com/](https://www.makeareadme.com/)

---

## 13. Definition of Done of one slice

1. The acceptance criteria of the slice from section 16 are met and checked by hand (in a browser for the interface, in a terminal for the CLI).
2. Tests are written from the criteria, and `make gate` is green.
3. There are no new files or abstractions beyond those described in this file.
4. There is no dead code: no unused exports, components, styles or SQL queries.
5. The generated sqlc code is current (`sqlc diff` is empty).
6. Commits follow the convention of section 12.
7. Every new route is declared in the route table with a permission, and the parameters of section 9 that the slice touches are met and checked by tests.
8. `tech.md` is not changed (a change of a contract goes separately, through section 14).

---

## 14. CONTRACT GAP

A field, type, function, route or config option is missing - work stops. Issue the block and wait for an answer:

```
CONTRACT GAP
What is needed: <field/type/function/route>
Why: <which acceptance criterion fails without it>
Proposed form: <the exact signature, a column with its type, or a JSON field>
What I do meanwhile: <a local stub inside my slice / wait>
```

Do not write code with an invented type. Do not extend or weaken on your own the database schema, the `model` types, the interfaces `Repo`, `AuthRepo` and `Collector`, the HTTP contract, the config format, the permission matrix and the parameters of section 9.

---

## 15. Rules of behavior in a session

- Think before code: name the assumptions, ask when something is ambiguous, show options instead of a silent choice.
- Simplicity: no features beyond what was asked, no abstractions for one-off code, no handling of errors that cannot happen.
- Surgical edits: do not improve or refactor neighboring working code. Every changed line follows from the current task.
- One slice at a time. Do not roll out the whole application at once.
- Do not run network code against networks that are not yours. All checks go against the lab (`deploy/compose.lab.yaml`), fixtures, or the network of the project owner.
- Do not weaken the security parameters of section 9 for convenience. For development `cmd/seed --dev-user` creates an account `dev` with the role `admin`, the password is taken from the variable `NETSCRIBE_DEV_PASSWORD`, and there is no default password.
- Review goes in a second pass, after the slice is ready, and not in the same message in which the code is written.
- The "Do not" list forbids items in its own slice, not in the whole project: what a later slice implements is named next to it with a link. An item from the list cannot be done "while at it", even if it looks small.

---

## 16. Stages and slices

Status: slices 0-48 are built, slice 49 is begun (part 1 by amendment 78, part 2 by amendment 79, part 3 by amendment 80, part 4 by amendment 81) (slice 48 by amendment 77, slices 31-43 by amendments 41 to 61, slice 44 by amendment 62, slice 45 by amendment 63, slice 46 by amendment 76 and slice 47 by amendment 75; their text is in those amendments). Slices 49-60 are planned (amendment 74).

The order is strict, from top to bottom. One slice per session pass. A slice is closed when the Definition of Done from section 13 is met.

A slice is vertical: from a table in the database or a collector to a screen or an export file. Half a slice is not closed.

- **Stage 1 - skeleton.** Slice 0. Features do not start until the criteria of the skeleton are all green.
- **Stage 2 - discovery, access and the first panel.** Slices 1-4: ARP discovery and the CLI, authentication and roles, the API with a device table, the topology on a canvas. Authentication goes before the API: no route appears without a permission check.
- **Stage 3 - manual management and users.** Slices 5-6: manual adding and editing of devices, user management, tokens and the audit log.
- **Stage 4 - enrichment.** Slices 7-11: SNMP and LLDP, extended discovery, services, SSH, Docker containers.
- **Stage 5 - documents.** Slices 12-13: Markdown and Draw.io, HTML and PDF.
- **Stage 6 - operation.** Slices 14-15: change history, the schedule and hot reload of the config.
- **Stage 7 - release.** Slices 16-17: packaging and Docker, interface polish.
- **Stage 8 - recognition.** Slice 18: HTTP headers, mDNS and SSDP. It was added after the first version of the plan and is done after slice 17 by the general rule of order.

---

### Slice 0 - skeleton

**What to build:**

- The Go module `netscribe`, a `Makefile` with the targets of section 11, `.air.toml`, `.golangci.yml`, `sqlc.yaml`, `.gitignore` (`netscribe.db*`, `web/dist`, `web/node_modules`, `tmp`).
- `internal/model/model.go` - the types and constants of section 4.2.
- `internal/config` - YAML loading, `Validate` per section 8, the type `Secret`, `netscribe.example.yaml`.
- `internal/store/store.go` - `Open(path)`, `ErrNotFound`, connecting `goose`. There are no table migrations yet.
- `internal/api/router.go` - the route table `route(method, path, permission, handler)`: `GET /healthz` is marked public, and a route without a permission is not registered. Serving the embedded frontend with a fallback to `index.html`.
- `cmd/netscribe/main.go` - the subcommand `serve` with the flag `--config`.
- `web/` - Vite + React + TypeScript strict + Tailwind + shadcn/ui (initialization), React Router, `web/embed.go`.
- The interface skeleton: a side panel with the name and links to the existing pages, the page `/` with an `EmptyState` "No scans yet".
- A Vite proxy of `/api` and `/healthz` to the backend for development.

**Acceptance criteria:**

1. `make gate` is green on an empty project.
2. `make dev`: editing a `.go` file restarts the server (air), editing a `.tsx` file updates the page without a reload (HMR). Checked by hand.
3. `make build` gives one binary. `./netscribe serve` opens `/` without errors in the console, and `GET /healthz` answers 200.
4. `store.Open(":memory:")` gives a working database without a file on disk.
5. `netscribe.example.yaml` passes `Validate`.

**Tests:** `internal/config/config_test.go` - a valid config, a target that is not a CIDR, a target wider than `/16`, a public target without the flag, a public target with the flag, an interval below `1m`, an interval `0`, an SNMP timeout out of range, an SSH host without a key, `Secret` hides the value in `String()`, JSON and `slog`. `internal/store/store_test.go` - `Open(":memory:")` works. `internal/api/router_test.go` - registering a route without a permission panics, `/healthz` answers 200 without sign-in.

**Do not:** collectors, feature pages, authentication, a Dockerfile, a visual theme.

---

### Slice 1 - ARP discovery and the CLI

**Files:** `internal/store/migrations/0001_devices_scans.sql` (the tables `devices` and `scans`, `devices` without the manual-input columns, section 4.1), `internal/store/queries/*.sql`, `internal/store/apply.go`, `internal/collector/collector.go`, `arp.go`, `scanner.go`, `cmd/netscribe/main.go` (the subcommands `scan`, `devices`).

**What it does:** `netscribe scan` takes the targets from the config, sends a UDP packet to port 9 of every address of the target with a limit of 128 concurrent sends (the kernel performs the ARP request before sending, root rights are not needed), waits 2 seconds and reads `/proc/net/arp`. Entries with the flag `0x2` count as live. For every live address a reverse DNS lookup is done with a timeout of 1 second. `netscribe devices` prints a table: IP, MAC, hostname, online. Discovery works for addresses of the same L2 segment as the netscribe host.

**Acceptance criteria:**

1. `netscribe scan` on a /24 network saves the devices found, and `netscribe devices` shows them.
2. A repeated scan creates no duplicates. A device with the same MAC and a new IP updates the row.
3. A device that is not in the next completed scan gets `online = false` and stays in the database.
4. `netscribe scan 8.8.8.8/32` without `allowPublicTargets` ends with the error `target is outside private ranges`.
5. Ctrl+C stops a scan within 2 seconds, the scan status is `failed`, the error is `canceled`, and the state of the devices did not change.
6. A hostname from reverse DNS gets into the table, and an unavailable DNS does not slow a scan down for longer than the timeout.

**Tests:** a parser of `/proc/net/arp` on a fixture (complete and incomplete entries), `ApplyResult` on an in-memory database (merge by MAC, a change of IP, marking offline, a cancel does not change the state), `scanner` with a fake collector (cancel by `ctx`, a discovery error gives `failed`), a check of a target from an argument.

**Do not:** ICMP (slice 8), SNMP (slice 7), a port scan (slice 9), the HTTP API (slice 3), determining the device kind (slice 8), addresses outside the L2 segment.

---

### Slice 2 - authentication, roles and sessions

**Files:** `internal/store/migrations/NNNN_auth.sql` (the tables `users`, `sessions`, `audit_log`), `internal/auth/` (`password.go`, `session.go`, `rbac.go`, `ratelimit.go`), the implementation of `AuthRepo` in `internal/store/`, `internal/api/router.go` (the permission check), `middleware.go`, `auth.go`, `cmd/netscribe/main.go` (the subcommand `user`), `web/src/pages/Login.tsx`, `Account.tsx`, `web/src/components/UserMenu.tsx`, `RequirePermission.tsx`, `web/src/lib/permissions.ts`, `web/src/api/client.ts` (the CSRF header, handling 401).

**What it does:**

- The subcommands `netscribe user add <name> --role <role>`, `user list`, `user disable <name>`, `user passwd <name>`. The password is read from the terminal without echo or from stdin.
- API `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/auth/me`, `PUT /api/auth/password`.
- The middleware chain in this order: security headers, body limits and timeouts, authentication (a session, access tokens are added by slice 6), CSRF, the permission check, the handler, audit.
- The permission check by the route table from slice 0 is switched on in middleware: a route with a permission without sign-in gives 401, and with insufficient rights 403.
- Interface: the page `/login`, a redirect to `/login` on a 401 answer, `UserMenu` with sign-out, `/account` with a password change, `RequirePermission`.
- All parameters are taken from section 9.

**Acceptance criteria:**

1. While there are no users, all routes except `/healthz` answer 503 with the text `no users: run "netscribe user add"`.
2. `netscribe user add` creates a user. The password is not accepted as a command-line argument. The database holds an argon2id hash in PHC format.
3. A sign-in with right data answers 200 and sets the cookie `netscribe_session` with `HttpOnly` and `SameSite=Strict`. A wrong password, an unknown user and a locked account give the same 401 answer `invalid username or password`.
4. The fifth failed attempt in a row from one IP under one name locks that pair for 15 minutes (a sign-in with the right password during that time also gives 401), and a successful sign-in resets the counter of the pair. The same user from another IP signs in freely. More than 10 failed attempts per minute from one IP give 429 with `Retry-After`, even if the next password is right. Successful sign-ins do not use up the limit: any number of successful sign-ins in a row from one address gives no 429 and does not reset the failure counter.
5. A request without a session to a protected route gives 401, and so does one with a wrong or expired identifier.
6. An unsafe method with a session and without the right `X-CSRF-Token` gives 403.
7. A session expires after 8 hours without activity and after 7 days absolute. Sign-out and a password change revoke the sessions of the user.
8. All responses (pages, `/api`, errors) carry the headers of section 9.4.
9. A user with `must_change_password` can only change the password.
10. The last administrator cannot be disabled, including by a CLI command.
11. Sign-in, a failed sign-in, sign-out and an access denial (403) are written to `audit_log`.
12. The values of passwords and hashes do not get into logs and answers.

**Tests:** `password` (hash and check, parameters, rehashing), the lifecycle of a session with a substituted clock (idle, absolute lifetime, a new identifier at sign-in), `ratelimit`, the middleware chain through `httptest`, completeness of the route table (see section 10), security headers, CSRF, writing to the audit, no secrets in logs.

**Do not:** OIDC and LDAP, two-factor authentication, self-registration, password recovery by mail, "remember me", roles beyond the three.

---

### Slice 3 - API, SSE and the device table

**Files:** `internal/api/router.go`, `devices.go`, `scans.go`, `sse.go`, `internal/events/hub.go`, `cmd/netscribe/main.go` (`serve` starts the scanner), `web/src/api/client.ts` (extended), `events.ts`, `web/src/pages/Inventory.tsx`, `web/src/lib/` (IP sorting), the components `ScanBar`, `StatusBadge`, `EmptyState`, the primitives `table`, `badge`, `button`, `input`, `skeleton`.

**What it does:** the routes `GET /api/devices`, `GET /api/devices/{id}`, `GET /api/scans`, `POST /api/scans`, `GET /api/scans/{id}`, `GET /api/events`. All routes are declared in the table with the permissions `topology:read` (reading and events) and `scans:run` (`POST /api/scans`). The button that starts a scan is visible only with the permission `scans:run`. The page `/inventory` shows a table of devices with search and an online filter. `ScanBar` starts a scan and shows the progress from SSE. The table refreshes on the event `topology.changed`.

**Acceptance criteria:**

1. `POST /api/scans` answers 202 and starts a scan. A second `POST` during a scan answers 409.
2. `/inventory` shows the devices from the database. After a scan ends the table refreshes without a page reload.
3. Search finds a device by IP, MAC and hostname without regard to case, including Cyrillic names.
4. Sorting by IP is numeric: `192.168.1.9` goes above `192.168.1.10`.
5. `/api/devices/abc` and `/api/devices/999` answer 404.
6. An empty database shows `EmptyState`, and for a role with the permission `scans:run` with a button to start the first scan.
7. A request without sign-in to any route of this slice gives 401. The role `viewer` gets the data (200), but gets 403 on `POST /api/scans` and does not see the start button. The roles `operator` and `admin` start a scan.
8. The stream `GET /api/events` without sign-in gives 401. Scan events reach only signed-in users.

**Tests:** handlers through `httptest` on an in-memory database (criteria 1, 3, 5, 7, 8), `hub` (subscribe, publish, unsubscribe without a goroutine leak), `sortByIp` in vitest (criterion 4).

**Do not:** pagination of the device list (the audit log of slice 6 is paginated), WebSocket, export (slices 12-13), a chart (the chart of the number of devices is in slice 14).

---

### Slice 4 - topology on a canvas

**Files:** `internal/render/layout.go`, `internal/api/topology.go`, `cmd/seed/main.go`, `web/src/pages/Topology.tsx`, the components `TopologyCanvas`, `DeviceNode`, `DevicePanel`, the primitives `sheet`, `tooltip`.

**What it does:** `GET /api/topology` returns devices, links and containers (links and containers are empty for now). The coordinates in the answer are always filled: the saved `x`, `y` stay as they are, and `render.Layout` computes them for the other devices. A layered layout: rows by kind (router, firewall, switch, ap, server, nas, printer, camera, iot, host, unknown), inside a row the order is by IP, the step is 220 by 140, and a row wraps after 8 nodes. The layout is deterministic. The page `/` draws the nodes on React Flow with zoom, pan and a minimap. Dragging saves the position through `PUT /api/devices/{id}/position` (permission `devices:write`). For a role without this permission the nodes cannot be dragged. A click on a node opens `DevicePanel`. `cmd/seed` creates a demo network (a router, 2 switches, 20 hosts, 4 servers) and is extended in slices 7 and 11. The flag `--dev-user` creates an account `dev` with the role `admin` and the password from `NETSCRIBE_DEV_PASSWORD`.

**Acceptance criteria:**

1. `/` draws all devices as nodes with a name, an IP, a kind icon and the state online or offline.
2. A dragged node stays in place after the page reloads.
3. A new device after a scan appears on the canvas. Nodes with saved coordinates do not move. The position of nodes without saved coordinates is computed at every read and may shift: after dragging a node is fixed.
4. A click on a node opens a panel with the device data, and closing and `Esc` hide it. `/?device=<id>` opens the panel on load.
5. On a database of 200 demo devices the canvas stays responsive during pan and drag (a manual check).
6. `PUT` with non-numeric or infinite coordinates answers 400, with a non-existent id it answers 404. The role `viewer` gets 403, and the nodes cannot be dragged for it.

**Tests:** `layout_test.go` (determinism, no coinciding positions, saved coordinates do not change), the `PUT` handler (criterion 6).

**Do not:** an auto-layout button, grouping of nodes, edge routing, manual creation of links (slice 5).

---

### Slice 5 - manual adding and editing of devices and links

**Files:** `internal/store/migrations/NNNN_device_edits.sql` (the columns `manual`, `label`, `notes`, `kind_locked`, `version`, `updated_by`), the `Repo` methods (`CreateDevice`, `UpdateDevice`, `DeleteDevice`, `CreateLink`, `DeleteLink`), `internal/store/apply.go` (the merge rules), `internal/api/devices.go` (`POST`, `PATCH`, `DELETE`), `internal/api/links.go`, `web/src/components/DeviceForm.tsx`, the edit mode in `DevicePanel`, an add dialog on `/inventory` and on the canvas, the primitives `dialog`, `select`, `textarea`, `alert-dialog`.

**What it does:** an operator adds devices that the network does not show (an unmanaged switch, a patch panel, a device on another site), edits `label`, `notes` and the kind (the kind is fixed by the flag `kind_locked`), deletes devices and manual links, and connects nodes on the canvas by dragging with the entry of port names. A manual device without an IP and without a MAC is allowed. Manual data survives scans. A manual device that matches a discovered one by MAC or IP is merged with it into one record (the identity rule of section 4.1).

**Acceptance criteria:**

1. An operator creates a device with a `label` and a kind without an IP and a MAC. It appears in the list and on the canvas and is marked as manual.
2. A scan neither marks a manual device offline nor deletes it.
3. A device created by hand with an IP and a device discovered by a scan with the same IP are merged into one row: the manual fields stay, and the MAC and the scan data are added.
4. An edit of `label`, `notes` and the kind survives a repeated scan. A kind with `kind_locked` is not changed by a scan.
5. A `PATCH` with a stale `version` answers 409 and does not overwrite someone else's edit. The interface offers to load the current data.
6. A manual link is created by dragging between nodes, a scan does not delete it, and an operator deletes it by hand. Deleting a link found by a scan answers 409.
7. The role `viewer` sees no edit buttons, and direct `POST`, `PATCH`, `DELETE` requests from it answer 403.
8. Creating, editing and deleting are written to the audit.
9. Invalid values (incorrect IP and MAC, fields that are too long) are rejected with 400 and the messages of section 8.

**Tests:** merging a manual and a discovered device (3), manual devices do not go offline (2), `kind_locked` (4), a version conflict (5), permissions by role (7), validation (9), audit entries (8).

**Do not:** CSV import, groups and tags, custom fields, an edit history.

---

### Slice 6 - users, access tokens, the audit log

**Files:** `internal/store/migrations/NNNN_api_tokens.sql`, the `AuthRepo` methods for administering users, tokens and audit, `internal/auth/session.go` (tokens), `internal/api/users.go`, `tokens.go`, `audit.go`, `web/src/pages/Users.tsx`, `Audit.tsx`, `Account.tsx` (the tokens section), `web/src/components/RoleBadge.tsx`.

**What it does:** an administrator creates, disables and deletes users, changes roles and sets a temporary password (`must_change_password`). Every user issues and revokes their own access tokens for scripts (`Authorization: Bearer`). An administrator reads the audit log with filters by user, action, result and period. `PruneAudit` is called at start and once a day.

**Acceptance criteria:**

1. An administrator creates a user with a role, the user signs in and sees exactly what their role allows (viewer, operator, admin).
2. A role change, disabling, deleting and a password reset revoke the active sessions of the user.
3. The last administrator cannot be deleted, disabled or demoted (409), including by themselves.
4. An operator and a viewer do not open `/users` and `/audit` and get 403 on the matching routes.
5. A token is shown once at creation, only the prefix is visible in the list, and only the hash is in the database. A token with the scope `read` gets 403 on unsafe methods. A token never opens `users:manage`, `audit:read` and `tokens:manage`, and of `/api/auth/*` only `GET /api/auth/me` is open to it. The rights of a token are the intersection of its scope and the current role of its owner.
6. A revoked and an expired token give 401. The default lifetime is 90 days, the maximum is 365, and an eternal token is not issued.
7. The log shows the events of section 9.8 with filters and pagination through `before`. Entries cannot be changed or deleted through the API.
8. No more than 20 active tokens and 10 sessions per user.
9. Entries older than `audit.keepDays` are deleted.

**Tests:** a role matrix on test data, revoking sessions, the last administrator, tokens (hash, scope, lifetime, revoke), audit filters and pagination, `PruneAudit`.

**Do not:** user groups, custom roles, device-level permissions, a password reset by mail, single sign-on (SSO).

---

### Slice 7 - SNMP, interfaces and LLDP links

**Files:** `internal/store/migrations/0005_interfaces.sql`, `internal/collector/snmp.go`, `lldp.go`, `oui.go`, `oui.csv`, the update of `scanner.go`, `cmd/seed`, `web/src/components/DeviceNode.tsx`, `TopologyCanvas.tsx`, `DevicePanel.tsx`.

**What it does:** for every live device the collector tries SNMP v2c with the community from the config and reads `sysName`, `sysDescr`, `sysServices`, and the tables of interfaces and addresses. The LLDP collector reads `lldpLocPortTable` and `lldpRemTable` and builds links between known devices: the remote node is matched by the MAC from the chassis id or by the management address. An unknown neighbor creates a device with the source `snmp`. The device kind is determined by the LLDP capabilities (bridge → switch, router → router, WLAN access point → ap), otherwise it stays as it was. The vendor is taken from the built-in OUI table by MAC. Links are drawn as edges with port labels.

**Acceptance criteria:**

1. A device that answered over SNMP gets `hostname = sysName`, `description = sysDescr`, the source `snmp`. One that did not answer stays as it is, and the scan does not fail.
2. Interfaces are saved per device, and a repeated scan creates no duplicates.
3. An LLDP neighbor of switch A that is switch B gives one link A.port - B.port, one row and not two.
4. A link with an unknown neighbor creates the neighbor device.
5. A link that vanished from the LLDP table is deleted after the next completed scan.
6. Edges are drawn on the canvas with port labels, and the interfaces tab in `DevicePanel` shows the name, MAC, IP and state.
7. The vendor by OUI is visible in the device panel.
8. The values of communities do not appear in logs, API answers and CLI output.

**Tests:** `snmpClient` with a fake on `snmpwalk` fixtures (criteria 1, 2), normalization and deduplication of a link (`a_device_id < b_device_id`, criterion 3), creating a neighbor (4), deleting a vanished link (5), determining the kind from LLDP capabilities, `Secret` in logs (8).

**Do not:** SNMP v3, SNMP SET, traffic counters, receiving traps, loading MIB files (OIDs are given as numbers).

---

### Slice 8 - extended discovery and classification

**Files:** `internal/collector/snmparp.go`, `probe.go`, `classify.go`, `classify_rules.csv`, the update of `scanner.go`, the config section `discovery`, `cmd/seed`.

**Limits of discovery.** No scanner finds every device. A device that is silent and sends no traffic is visible only as a record added by hand (slice 5).

**What it does:**

- `snmparp`: from known routers and switches that answered over SNMP it reads the ARP table (`ipNetToMediaTable`) and the forwarding table (`dot1dTpFdbTable`, `dot1qTpFdbTable`). This finds devices of other segments and devices that do not answer the ARP warm-up but sent traffic recently. For a host from the FDB a link to the switch port is created (source `fdb`). Ports that have an LLDP neighbor (trunk ports) create no `fdb` links.
- `probe` (only with `discovery.probeRoutedTargets: true`): for targets outside the L2 segment it sends an ICMP echo through an unprivileged ICMP socket (`net.ipv4.ping_group_range` is needed) and does a TCP connect to ports 22, 80, 443. An address that answered any probe, including an RST, counts as live. No more than 128 concurrent probes.
- `classify`: sets the device kind by rules in priority order: LLDP capabilities, SNMP (`sysServices`, keywords of `sysDescr`), open ports (9100, 515, 631 give `printer`, 554 gives `camera`), the vendor by OUI. The rules live in data (`classify_rules.csv`), not in code. With no match it stays `unknown`. A kind with `kind_locked` does not change.

**Acceptance criteria:**

1. A device of another segment that the ARP table of a router knows appears in the inventory with the source `snmp`.
2. A device that did not answer the ARP warm-up but is present in the FDB of a switch appears in the inventory.
3. A host from the FDB gets a link to the switch port. Trunk ports create no links.
4. With `probeRoutedTargets: false` targets outside the segment are not probed, and the reason is written to the log. With `true` live addresses are found by an ICMP or TCP probe.
5. A device with an open port 9100 gets the kind `printer`, with port 554 the kind `camera`. A kind with `kind_locked` does not change.
6. The rules are read from `classify_rules.csv`. A device with no match stays `unknown`.

**Tests:** SNMP fixtures for ARP and FDB (criteria 1-3), excluding trunk ports, `probe` with a fake ICMP and `dialer`, a table of `classify` rules on a test CSV, `kind_locked`.

**Do not:** DHCP leases, mDNS, SSDP and NetBIOS (section 18), scanning behind NAT, a SYN scan on raw sockets, OS detection by stack fingerprint.

---

### Slice 9 - services

**Files:** `internal/store/migrations/0006_services.sql`, `internal/collector/services.go`, `web/src/pages/Services.tsx`, the services tab in `DevicePanel`.

**What it does:** for every live device the collector does a TCP connect scan of the ports from `scan.ports`: a timeout of 500 ms per port, no more than 256 concurrent connections per scan. The service name comes from a built-in table of known ports (IANA). The page `/services` shows the services of all devices with a filter by service name.

**Acceptance criteria:**

1. An open port is saved as a service with a name, and a port that closed is deleted after the next completed scan.
2. A scan takes the ports from `scan.ports`. An empty list turns the stage off.
3. No more than 256 concurrent connections per scan.
4. `/services` shows the name, port, protocol and device. The filter by name works.
5. The services tab in `DevicePanel` shows the services of the selected device.

**Tests:** a fake `dialer` (criteria 1-3, a counter of concurrent connections), the table of port names, the filter on the frontend (vitest).

**Do not:** reading banners and detecting versions (that is slice 18), a UDP scan, vulnerability checks, nmap integration.

---

### Slice 10 - SSH collector

**Files:** `internal/collector/ssh.go`, the update of `scanner.go`, the config section `ssh`.

**What it does:** for the hosts from `ssh.hosts` the collector connects by key and runs a fixed set of read commands: `hostname`, `uname -sr`, `ip -o addr`, `ss -H -tln`. The output fills `hostname`, `description`, interfaces with IPs and listening services. The host key is checked against the file `ssh.knownHosts`. Each command runs with a timeout of 10 seconds, the output is limited to 1 MiB, and the connection has a timeout of 5 seconds.

**Acceptance criteria:**

1. A host from the config is completed: hostname, description (`uname`), interfaces with IPs, listening services. The source is `ssh`.
2. An unknown or changed host key: the host is skipped, the scan continues, and a warning goes to the log.
3. An unreachable host is skipped after the timeout, and the scan does not fail.
4. The collector runs only commands from a constant list. There are no commands from the config or from user input.
5. Key paths and key contents do not get into logs, the API and exports.
6. A key file with permissions wider than `0600` is rejected: the host is skipped with a warning.

**Tests:** a fake `sshRunner` on fixtures (criteria 1, 3), parsers of `ip -o addr` and `ss -H -tln`, the host key policy on an in-memory `known_hosts` (criterion 2), a test that only commands from the list are run (criterion 4).

**Do not:** `sudo` and commands as root, interactive sessions, password sign-in, Windows hosts, parsing the CLI of network equipment, config backup.

---

### Slice 11 - Docker containers

**Files:** `internal/store/migrations/NNNN_containers.sql`, `internal/collector/docker.go`, `internal/api/containers.go`, `web/src/pages/Containers.tsx`, the update of `TopologyCanvas`, `DeviceNode`, `layout.go`, `cmd/seed`.

**What it does:** the collector connects to the socket from `docker.socket`, reads all containers (any state), their ports, networks and the label `com.docker.compose.project`. The container host is the device whose IP equals the local address of netscribe. If it is not in the table, the collector creates it with the source `local`. A subscription to Docker events (`create`, `start`, `stop`, `die`, `destroy`) updates the database between scans and publishes `topology.changed`. On the canvas containers stand under the host node (6 per row), an edge goes from the host to the container, and the color depends on the state. Read-only mode: starting, stopping and logs are not implemented. Container data is served under the permission `topology:read`.

**Acceptance criteria:**

1. With an available socket `/containers` shows the name, image, state, ports, networks and compose project of every container.
2. Starting or stopping a container updates the page within 2 seconds without a scan.
3. The socket is unavailable (no file or no permissions): the service works, the page shows an `EmptyState` with the reason, and the error is written to the log once.
4. Containers on the canvas stand under the host node, and a click opens the container panel.
5. A deleted container disappears from the list and from the canvas.
6. `docker.enabled: false` turns the collector off completely.

**Tests:** a fake `dockerAPI` on fixtures (criteria 1, 5), the event handler (2), a missing socket (3), the mapping of ports and networks to JSON, the layout of containers under a host.

**Do not:** Podman and LXD, remote Docker hosts over TCP, `exec`, logs, container management.

---

### Slice 12 - Markdown and Draw.io export

**Files:** `internal/render/mermaid.go`, `markdown.go`, `drawio.go`, `internal/api/export.go`, `cmd/netscribe/main.go` (the subcommand `export`), `web/src/components/ExportMenu.tsx`, the primitive `dropdown-menu`.

**What it does:** the Markdown holds a title, the generation date, a summary of the counts, the topology in a Mermaid block (`graph LR`), and tables of devices (name, IP, MAC, kind, vendor, state), IPs by interface, services and containers. Draw.io is an uncompressed mxGraph XML: a vertex per device and container with coordinates from `render.Layout`, an edge per link with port labels, and a color by kind. `netscribe export --format md|drawio --out <file>` and `GET /api/export/{format}` give the same result. The CLI reads the local database directly, and the OS checks the rights (access to the database file).

**Acceptance criteria:**

1. `GET /api/export/md` returns Markdown with a `Content-Disposition` of the form `netscribe-<date>.md`. The Mermaid block renders on GitHub (a manual check).
2. `GET /api/export/drawio` returns XML that opens in diagrams.net without errors, and the positions match the panel.
3. The same database state gives the same bytes, except for the line with the generation date (it comes from a substituted clock).
4. An empty database gives a document with the note "no devices", not an error.
5. The characters `<`, `&`, `"`, `|` in a hostname are escaped in XML, in Markdown tables and in Mermaid labels.
6. `netscribe export` and the API give the same result.
7. `GET /api/export/{format}` without the permission `export:run` answers 403, and a successful export is written to the audit. The file is served with `Content-Disposition: attachment`.

**Tests:** golden files on a small fixture, XML parsing and cell counting, escaping tests (criterion 5), determinism (3), an empty database (4).

**Do not:** HTML and PDF (slice 13), custom templates, libraries of equipment icons, Draw.io layers.

---

### Slice 13 - HTML and PDF export

**Files:** `internal/render/svg.go`, `html.go`, `pdf.go`, `templates/report.html.tmpl`, the update of `export.go`, `ExportMenu.tsx`.

**What it does:** the HTML is one self-contained file: built-in styles, a built-in SVG diagram (the same coordinates as in the panel), tables of devices, services, containers and changes, and print styles (`@media print`, page breaks). There are no scripts and no external requests. The PDF is created through `chromedp`, which prints the same HTML. Chrome or Chromium is looked up by `export.chromePath` or in `PATH`.

**Acceptance criteria:**

1. The HTML opens offline, makes no network requests and contains no `<script>`.
2. The SVG shows the same node positions as the panel, and offline devices are dimmed.
3. In the print preview the diagram fits the width and table rows do not break across pages (a manual check).
4. `GET /api/export/pdf` returns a valid PDF (the header `%PDF`) when Chrome is present. Without Chrome it answers 503 with a clear text.
5. A hostname of the form `<script>` is shown as text.
6. The SVG `viewBox` is computed from the bounds of the nodes.
7. The HTML is served as an attachment with the headers of section 9.4 (including its own `Content-Security-Policy`). A PDF render runs at most one at a time and no longer than 60 seconds.

**Tests:** HTML without `<script` (1), escaping (5), the `viewBox` bounds (6), the headers and the limit of PDF rendering (7), the PDF with a skip through `t.Skip` without Chrome and the 503 branch with a fake browser lookup (4).

**Do not:** report themes, a logo and branding, charts in the report, PDF encryption.

---

### Slice 14 - scan history and changes

**Files:** `internal/store/migrations/NNNN_changes.sql`, `internal/store/apply.go` (writing `changes`, `PruneScans`), `internal/api/changes.go`, `web/src/pages/Changes.tsx`, the section "Changes" in the exports.

**What it does:** `ApplyResult` compares a scan result with the previous state and writes the kinds of changes from section 4.1. The first completed scan writes no changes. The page `/changes` shows the feed (newest on top) and a line chart of the number of devices per completed scan (Recharts). `history.keepScans` limits the number of stored scans, and old ones are deleted together with their changes. The exports get a section "Changes" for the last scan.

**Acceptance criteria:**

1. A scan that added, returned, lost or changed a device, a link or a container writes changes with the kinds from the contract. A scan without differences writes nothing.
2. The first completed scan writes no changes.
3. A failed scan writes no changes, marks no devices offline and does not get onto the chart.
4. `/changes` shows the feed and the chart. An empty feed shows an `EmptyState`.
5. Extra scans beyond `history.keepScans` are deleted together with their changes.
6. The Markdown and HTML exports hold a section "Changes" with the changes of the last scan.

**Tests:** one test per kind of change on an in-memory database, the first scan without changes, a failed scan, `PruneScans`.

**Do not:** notifications (email, webhook), comparing arbitrary scans, rolling the state back.

---

### Slice 15 - schedule and hot reload of the config

**Files:** `internal/config/watch.go`, `internal/collector/scanner.go` (the scheduler), `internal/events/hub.go` (the `config.*` events), a toast in `web/src/main.tsx`.

**What it does:** the scheduler starts a scan every `scan.interval`. The config file is watched through `fsnotify` (watching the directory, to catch an atomic replacement of the file by an editor, with a delay of 200 ms) and by `SIGHUP`. A correct config is swapped atomically, and `config.reloaded` is published. An incorrect config is dropped, the old one keeps working, and `config.error` is published with the text of the error. These apply on the fly: `scan.*`, `snmp.*`, `ssh.*`, `docker.*`, `history.*`, `export.*`. The fields `listen` and `database` need a restart, and a warning is written to the log.

**Acceptance criteria:**

1. A change of `scan.interval` in the file applies from the next tick without a restart.
2. A change of targets applies to the next scan, and a running scan finishes with the old settings.
3. Broken YAML or a validation error leaves the old config, the interface shows a toast with the text of the error, and the service keeps working.
4. Saving the file through a replacement (vim, `mv`) is picked up.
5. `SIGHUP` triggers a reload.
6. The scheduler does not start a second scan while one is running, and the tick is skipped with a log entry.
7. A change of `docker.socket` or `docker.enabled` reconnects the Docker collector.
8. The events `config.reloaded` and `config.error` are received only by users with the permission `users:manage`, and the others do not see them. The text of the error contains no secret values. A reload and a failed reload are written to the audit.

**Tests:** the scheduler with a substituted clock (1, 6), a reload of a correct and an incorrect config (2, 3), a file replacement in a temporary directory (4), reconnecting the Docker collector with a fake (7), event delivery by role (8).

**Do not:** a web editor of the config, a per-device schedule, cron expressions, reloading `listen` on the fly.

---

### Slice 16 - packaging and Docker

**Files:** `deploy/Dockerfile`, `deploy/compose.yaml`, `deploy/compose.lab.yaml`, `deploy/lab/`, `.goreleaser.yaml`, `.github/workflows/ci.yml`, `.github/workflows/release.yml`, `README.md`, `LICENSE`, `SECURITY.md`, `.github/dependabot.yml`, an integration test under the build tag `lab`.

**What it does:**

- `Dockerfile`: a multi-stage build (the frontend, a static Go binary), a minimal final image.
- `compose.yaml`: one service `netscribe`, `network_mode: host`, `cap_drop: [ALL]`, `security_opt: [no-new-privileges:true]`, `read_only: true`, a volume for the database, the config read-only, the Docker socket read-only (the README describes the risk of socket access and a variant with `docker-socket-proxy`).
- `compose.lab.yaml`: a bridge network with fixed addresses and the containers `snmpd`, `sshd` and `nginx` for checking ARP, SNMP, SSH and services.
- `goreleaser`: static linux/amd64 and linux/arm64 binaries.
- CI: `make gate` and `make audit` on every pull request, a release by tag.
- `SECURITY.md` with the procedure for reporting vulnerabilities and `.github/dependabot.yml` for go, npm and docker.
- The README by the rules of section 12: a description, a screenshot, installation (binary and Docker), creating the first user (`docker compose exec netscribe netscribe user add`), the config, TLS and a reverse proxy, security (the Docker socket risk, SNMP v2c in clear text), export examples.

**Acceptance criteria:**

1. `docker compose -f deploy/compose.yaml up --build` from a clean clone brings the service up, and `GET /healthz` answers 200. The other routes answer 503 until `docker compose exec netscribe netscribe user add` creates the first user.
2. `compose.lab.yaml` brings the lab up, and a scan finds its containers, the SNMP data from `snmpd`, and the services from `nginx` and `sshd`.
3. `goreleaser build --snapshot --clean` gives linux/amd64 and linux/arm64 binaries, and `ldd` reports that the file is not dynamic.
4. CI runs `make gate` and `make audit` on a pull request.
5. The README has the sections: what it is, installation, the first user, configuration, security, export. The repository has `SECURITY.md` and `.github/dependabot.yml`.

**Tests:** an integration test under the tag `lab` runs a scan against the lab and checks the number of devices and services found. It is not part of the gate.

**Do not:** Helm and Kubernetes, builds for Windows and macOS, auto-update, telemetry.

---

### Slice 17 - interface polish

**Files:** `web/src/` (the theme, loading and error states), `index.html`, `web/public/theme-init.js`, `web/src/lib/theme.ts`, the eslint config (`jsx-a11y`).

**What it does:** a light, a dark and a system theme: a class on `<html>` and a value in `localStorage`, and an external synchronous script `web/public/theme-init.js` in `<head>` sets the class before the first paint (inline scripts are forbidden by the CSP of section 9.4). Loading states (`skeleton`), error states (an error boundary with a retry button) and empty states exist on every page. The key `/` focuses the search on the inventory page. Focus rings, `aria` labels on nodes and buttons. The side panel collapses on a narrow screen.

**Acceptance criteria:**

1. The chosen theme applies without a flash when the page reloads.
2. The "system" mode follows the OS setting and reacts to its change.
3. Every page has loading, empty and error states.
4. The key `/` on `/inventory` focuses the search field.
5. `eslint-plugin-jsx-a11y` passes without errors.
6. The interface is usable at a width of 1280 and 390 pixels (a manual check).
7. There are no inline scripts in `index.html` and in the built pages, and the browser console shows no CSP violations.

**Tests:** the theme detection function (`theme.ts`) in vitest.

**Do not:** i18n, branding, animations beyond simple transitions.

---

### Slice 18 - recognition by HTTP, mDNS and SSDP

**Files:** `internal/store/migrations/NNNN_service_banner.sql` (the column `services.banner`), `internal/collector/httpbanner.go`, `mdns.go`, `ssdp.go`, the update of `classify.go`, `classify_rules.csv`, `scanner.go`, `web/src/components/ServicesTable.tsx`, `web/src/pages/Services.tsx`.

**What it does:** three sources of information about what kind of device it is, for devices that are silent over SNMP and LLDP.

- **HTTP.** For every device with an open port 80, 443 or 8080 from the result of slice 9, one `HEAD /` request. From the answer it takes `Server`, `X-Powered-By` and the `realm` from `WWW-Authenticate`. The line is saved in `services.banner` (up to 200 characters). For HTTPS it reads the same, plus the CN of the certificate.
- **mDNS.** One PTR query for `_services._dns-sd._udp.local` to `224.0.0.251:5353` from every local interface, with an answer window of 3 seconds. From the answers it takes the host name (`.local`) and the service types (`_ipp._tcp`, `_airplay._tcp` and others). The host name fills `hostname` only if it is empty.
- **SSDP.** One `M-SEARCH` with `ST: ssdp:all` to `239.255.255.250:1900`, a window of 3 seconds. From the answers it takes `SERVER` and `ST`. The address from `LOCATION` is not requested.
- **Classification.** The fields `http` (a substring of the banner), `mdns` (a service type) and `ssdp` (a substring of `SERVER` or `ST`) appear in `classify_rules.csv`. The field order is `descr`, `http`, `mdns`, `ssdp`, `services`, `port`, `vendor`. The rules are in data, not in code.

**Acceptance criteria:**

1. A device with a web port gets the value of `Server` in `services.banner`, not longer than 200 characters, without control characters.
2. The HTTP collector reads only headers: the response body is not read, redirects are not followed, and a request takes no more than 2 seconds and 8 KiB.
3. A device that is silent over SNMP but announces the service `_ipp._tcp` in mDNS gets the kind `printer`. A kind from LLDP and `kind_locked` do not change.
4. A `.local` name from mDNS fills an empty `hostname` and does not replace one already known.
5. The address from `LOCATION` in an SSDP answer is not requested anywhere.
6. `discovery.httpHeaders`, `discovery.mdns` and `discovery.ssdp` are switched on separately, and a source that is off sends no packet.
7. An answer longer than the limit, a broken packet and an answer with garbage instead of UTF-8 are skipped without the scan failing.
8. The page `/services` and the services tab show the banner.

**Tests:** `httptest` for HTTP and HTTPS (criteria 1, 2), parsing mDNS packets and SSDP answers on bytes assembled in the test (criteria 3-5, 7), a fake multicast transport (criterion 6), classification rules on a test CSV, the banner filter on the frontend (vitest).

**Do not:** requests with credentials, a `GET` with a body, following redirects, loading `LOCATION` and UPnP device descriptions, passive listening, NetBIOS, version detection by fingerprints, vulnerability checks.

---

### Slice 19 - Nmap: OS detection and control from the panel

A refinement of the optional Nmap source (amendment 20). The source is still off by default and runs only for devices that the other sources did not identify.

Files: `internal/collector/nmap.go`, `internal/store/migrations/0010_device_os_guess.sql`, `internal/api/scans.go`, `internal/api/router.go`, `web/src/components/ScanBar.tsx`, `web/src/pages/Inventory.tsx`, `web/src/components/DevicePanel.tsx`, `deploy/Dockerfile` (the target `nmap`), `deploy/compose.nmap.yaml`.

- The OS name from the best Nmap guess (accuracy of at least 85 percent) is saved in `devices.os_guess` (up to 100 characters) and shown in the device panel as "System (Nmap)". A scan without Nmap or without a guess does not erase the old value. The source `nmap` does not change the source, the name or the description of a device.
- `POST /api/scans` accepts an optional body `{"nmap": true}`: this scan runs with Nmap whatever `discovery.nmap` says. The answer is 400 if Nmap is not found or the scanner does not support it. In the audit the entry `scan_start` gets the mark `with nmap`.
- `GET /api/nmap` (permission `scans:run`) returns `{available, enabled, reason}`. The panel shows the checkbox "Identify unknown devices with Nmap" next to "Run scan" only if Nmap is found; with `discovery.nmap: true` the checkbox is on and locked.
- A Docker image with Nmap: the target `nmap` in `deploy/Dockerfile` (Alpine, `setcap` on `nmap`), and the file `deploy/compose.nmap.yaml` gives the container `NET_RAW`, `NET_ADMIN`, `NET_BIND_SERVICE` back and does not set `no-new-privileges`, because the kernel does not apply file capabilities with that option. The default image stays distroless without Nmap.

Acceptance criteria.
1. A scan with `--nmap` or with the checkbox saves the OS guess for a device without a kind, and the panel shows it.
2. Without Nmap or without rights the scan finishes, the log has one warning, and the checkbox is hidden.
3. A real Nmap is checked in CI on the lab (`NETSCRIBE_LAB_NMAP=1 go test -tags lab`) and in the `nmap` image under the user `nonroot`.

### Slice 20 - Nmap and the discovery logic

Brings Nmap and discovery to a working state after slice 19 was checked against a real Nmap. The source is still off by default.

Files: `internal/collector/nmap.go`, `internal/collector/classify.go`, `internal/collector/classify_rules.csv`, `internal/collector/scanner.go`, `internal/config/config.go`, `internal/store/manual.go`, `internal/api/devices.go`, `internal/api/router.go`, `cmd/netscribe/main.go`, `web/src/components/DevicePanel.tsx`, `web/src/api/client.ts`.

- **Only devices with an open port.** OS detection needs one open and one closed TCP port. Nmap runs only for devices for which the port scanner or the probe found at least one open TCP port. It does not run for the others, so as not to wait for the device timeout (up to 90 seconds).
- **The OS family as a fact.** From `osclass` the `osfamily` is taken and a fact `family=<family in lowercase>` is added. In `classify_rules.csv` the rules `nmap,family=windows,host`, `family=mac os x` (the name Nmap gives macOS) and `family=android` give the kind `host`. Nmap uses one name, `iOS`, for both Apple iOS and Cisco IOS, so the Apple family is told apart by the vendor of the class and written as `family=apple ios` (the rule gives `host`), while Cisco stays `family=ios` without a rule. The Linux family sets no kind. The `type=` rules stand earlier in the file than the `family=` rules and win.
- **Scope.** The key `discovery.nmapScope`: `untyped` (the default) asks only about devices without a kind, `all` asks about all devices with an open port, to fill the OS line for typed ones too. Another value fails config validation.
- **One device from the panel.** `POST /api/devices/{id}/identify` (permission `scans:run`) runs Nmap for one device in the background and answers 202. The answer is 404 if there is no such device, 409 if a scan or another identification is running, 400 if Nmap is unavailable or the device has no IP. The result: the OS line is written to `devices.os_guess`, and the kind changes only if it is `unknown` and not locked by hand (`kind_locked`). Audit `device_identify`, and when it finishes the event `topology.changed`. In the device panel the button "Identify with Nmap" is visible when Nmap is found and the user has the permission `scans:run`.

Acceptance criteria.
1. A device without open ports in a scan with Nmap does not cause Nmap to run.
2. A device with a guess of the Windows family gets the kind `host`, and one with the type `router` gets `router`, even if the family is named too.
3. `nmapScope: all` fills the OS line of a device whose kind is already known, and `untyped` does not.
4. The button in the panel identifies the OS of one device, does not touch a kind locked by hand and writes an audit entry.

### Slice 21 - code review, port and installation

Fixes the findings of the review and brings startup and delivery to a state in which Netscribe installs on any Linux distribution.

Files: `cmd/netscribe/main.go`, `cmd/netscribe/listen.go`, `internal/config/config.go`, `internal/store/queries/scans.sql`, `internal/store/devices.go`, `internal/auth/session.go`, `internal/api/sse.go`, `internal/api/middleware.go`, `scripts/`, `deploy/netscribe.service`, `AGENTS.md`, `CONTRIBUTING.md`, `docs/`, `README.md`, `.goreleaser.yaml`.

- **Port.** `serve` takes the port before starting any workers. If the port is busy, the server warns and on a terminal asks for another port (`auto` takes the next free one), with the flag `--auto-port` it takes the next free one without asking, and without a terminal it exits with a clear error. The flag `--listen` replaces `listen` from the config. The chosen port is not written to the config.
- **`listen` in `Validate`.** `host:port` is required, with a port from 1 to 65535.
- **Unfinished scans.** At start `serve` closes scans in the state `running` as `failed`: such a scan remains only after the process was stopped.
- **Event stream.** Every 25 seconds the stream checks the credentials again (`Service.Recheck` does not renew the idle timer). A sign-out, a disabled account, a password change and a revoked token end the stream.
- **Installation.** `scripts/install.sh` installs the release, the user `netscribe`, the config and the systemd unit, and when needed Nmap and Chromium through the package manager (apt, dnf, yum, zypper, pacman, apk, xbps). `scripts/install-build-deps.sh` installs git, make, Go and Node.js for building from source. The unit is part of the release archive.

Acceptance criteria.
1. A busy port without a terminal and without `--auto-port` ends `serve` with an error, the database is not open and no workers are started.
2. With `--auto-port` the server listens on the next free port, on a terminal the entered port or `auto` gives a working listener, and an empty answer ends the command.
3. `listen: 8080` and port 0 or 65536 are rejected when the config loads.
4. A scan left in `running` has the status `failed` after `serve` starts, and completed scans do not change.
5. The event stream closes within one interval after an account is disabled and stays open while it is enabled.
6. The installer rejects an archive with a wrong sum, does not overwrite an existing config and installs the config with permissions 0600.

### Slice 22 - the installer with a setup wizard

A second installer next to the classic `install.sh`: the `netscribe` command, in which installation, configuration, recommendations and checks go item by item.

Files: `scripts/get.sh`, `scripts/install.sh`, `cmd/netscribe/setup.go`, `cmd/netscribe/main.go`, `internal/setup/`, `docs/installation.md`, `README.md`, `AGENTS.md`.

- **`scripts/get.sh`.** Installs the release through `install.sh --no-service` (the checksum is checked there), then does `exec netscribe setup`. The options `--version`, `--prefix` and `--base-url` go to `install.sh`, the others to `setup`. Run through `curl | sh`, it reads the answers from `/dev/tty` unless `--yes` or `--password-stdin` is given.
- **`netscribe setup`.** Nine steps: the system, the `netscribe` command, the service account, features (Nmap, Chromium, Docker), the config, ICMP, the first administrator, the service, the result. Each step prints its findings with a level and a fix. Flags: `--config`, `--yes`, `--dry-run`, `--no-service`, `--admin`, `--password-stdin`, `--targets`, `--listen`.
- **Config.** An existing config is not overwritten. An invalid one stops the installation. A new one holds only `listen`, `database`, `scan.targets`, `scan.interval`, `docker`, `discovery.nmap`, the rest is default, mode 0600, the owner is the service account, and the write is atomic. Targets are taken from the interfaces: only private IPv4, a network wider than /24 is narrowed to the /24 of the address, and interfaces of containers and virtual machines are skipped.
- **Service rights.** The group of the Docker socket and the Nmap rights (`CAP_NET_RAW`, `CAP_NET_ADMIN`) go into the drop-in `netscribe.service.d/10-setup.conf`, and the main unit is not edited. `net.ipv4.ping_group_range` is changed only when ICMP is off for all groups (`1 0`): the wizard does not replace someone else's non-empty range.
- **First administrator.** The wizard runs `netscribe user add` as the service account, otherwise the database would belong to root. The password is typed into the command itself, and the wizard never sees it. On a weak password it asks whether to try again.
- **Address choice.** `127.0.0.1:port` (recommended), an interface address, `0.0.0.0:port`, your own address. Beyond loopback the protection is asked: a proxy (`trustedProxies`, in CIDR form: a bare address gets `/32`), TLS (the certificate and key are checked to be a pair and written to `tls`), or plain HTTP after an explicit "yes". In flag mode the same is set by `--tls-cert/--tls-key`, `--trusted-proxy` and `--plain-http`; without them an address beyond loopback is rejected.
- **Console.** `netscribe` without arguments in a terminal, and `netscribe console`: Watch, Check, Scan (the networks of the config, with Nmap, or networks you name), Devices, Export (Markdown, HTML, PDF, Draw.io into a file that belongs to the person behind sudo), Settings, Accounts (the `user` commands as the service account), Service (status, start, stop, restart, reload by SIGHUP, start at boot, log), Setup again, and Commands (the list of commands). Without a terminal the bare command prints the usage and exits with 2, as before. **A way out and a yes.** `q`, `quit`, `exit` or the end of input leave the program from any question of the console, the wizard and the settings, and `b` goes back from any submenu that has a Back item. Every action that changes something asks first and names what it will do: each change of the wizard (the account, the directories, the config, each unit file), starting a scan, writing an export (and replacing an existing file), start, stop, restart and reload of the service, start at boot, adding, resetting and disabling an account, saving a setting (with the old and the new value), the SSH hosts, restoring the config and running the setup again. A no changes nothing; in the wizard it stops the run before that change, with the step named and the words that what was done stays done. Reading asks nothing. `--yes` and `--dry-run` do not ask, as before.
- **`netscribe watch`.** Once per `--interval` (2 s, not less than 200 ms) it takes the state: `systemctl show`, `/proc/PID` (memory, threads, files, CPU from the difference of ticks), `/healthz` with the latency and a chart, the size of the database and of the WAL journal, free space, the load and memory of the host, the validity and time of the config, the last lines of the journal. It shows the events between samples (the service fell or restarted, the panel stopped answering, the config does not load, low space, memory growth) and rings the terminal bell on a bad event. `--once` prints one sample and exits with 1 if the service is not running.
- **`netscribe config`.** Groups: panel access, scanning, discovery, Docker, SNMP, history and audit, sign-in policy, export, SSH. Every setting has a value, an explanation, a default value (checked by a test against `internal/config`) and a mark of whether it applies without a restart (like `mergeHot`). SSH hosts are added and removed in their own submenu. A write: an edit of the YAML tree that keeps the comments, a check of the whole config by `config.Load` on a temporary file, a copy `.bak` (0600), and an atomic replacement with the previous owner. "Restore the previous config" swaps the file and its `.bak` through the same check. SNMP communities are typed without echo and are not printed; they cannot be set through command-line arguments. Subcommands: `show` (secrets hidden), `get`, `set`, `edit` (the editor from `$VISUAL`/`$EDITOR`, the result is checked before saving).
- **`netscribe doctor`.** The same checks, changes nothing, exit code 1 on `Fail`.
- **Checks.** The platform, root, systemd, disk space, the `netscribe` command, the account, the state directory, the validity of the config and the owner of the file, a listen address without TLS, a busy port, targets outside the host's networks, ICMP, Nmap and its rights, a browser for PDF, the Docker socket and group, the SNMP community `public`, the unit, the state of the service, the answer of `/healthz`, the presence of accounts.

Do not: edit the main unit and someone else's config, change `ping_group_range` when other groups use it, put a password into process arguments, TLS certificates (issuing them stays with the owner).

Acceptance criteria.
1. `setup --dry-run` changes nothing: no files, no accounts, no services.
2. `setup --yes --admin alice --password-stdin` on a clean machine gives a working panel, a config 0600 owned by the service account, a unit with the paths of this installation and the administrator alice.
3. A repeated run changes nothing: the config, the unit and the account stay, and the administrator is not created a second time.
4. An existing config is not overwritten, and an invalid one stops the installation with a message.
5. Without root and without a terminal (and without `--yes`) `setup` ends with a clear error.
6. The container network does not get into the proposed targets, and a network wider than /24 is narrowed to /24.
7. `doctor` on a broken installation shows a fix for every finding of level `Warn` and `Fail` and exits with code 1 on `Fail`.
8. The copy of the unit in `internal/setup` equals `deploy/netscribe.service`.
9. Address choice: loopback by default, interfaces without container bridges, and for an address beyond loopback without TLS and a proxy in flag mode the installation refuses; a proxy is written as a CIDR.
10. `config set` with an invalid value changes nothing and leaves no `.bak`; a successful edit keeps the comments and the mode 0600 and makes a copy.
11. `watch --once` exits with 1 when the service is not running or the panel does not answer; the events list the fall, the restart, the loss of the answer and the corruption of the config.
12. Secrets (SNMP communities) get into neither the output of `config show/get`, nor process arguments, nor the log.
13. `q`, `quit` and `exit` stop the wizard at any question with the step named, and nothing after that step is done. A no to the confirmation of an account, a directory, the config or a unit file stops the wizard before that change.
14. In the console every submenu with a Back item leaves on `b` without running anything, and `q` leaves the whole console from inside a submenu.
15. Scan, export, service start/stop/restart/reload/boot, account add/reset/disable, saving a setting, SSH host add/remove, restoring the config and running the setup again do nothing after a no, and ask before they do anything after a yes. An existing export file is replaced only after a separate yes.
16. Restoring the previous config puts the replaced config in `.bak`, and without a `.bak` it reports that there is no previous config.

### Slice 23 - interface design

The goal: the interface looks like an expensive control console, not like a set of components from a library. The reference was set by the owner: dark minimalism, thin borders, depth, a dosed blue accent, an atmospheric network of dots in the background.

Files: `web/src/index.css`, `web/src/lib/particles.ts`, `web/src/components/AmbientBackground.tsx`, `web/src/components/Brand.tsx`, `web/src/App.tsx`, `web/src/pages/Login.tsx`, the primitives in `web/src/components/ui/`, `web/public/theme-init.js`, `web/src/lib/theme.ts`.

- **Tokens.** A role, not a color: `background`, `card`, `popover`, `muted`, `accent`, `primary`, `brand`, `border`, `input`, `ring`, `sidebar`, `glow`. A component names a role (`bg-card`, `text-muted-foreground`), and no color is written in components. Dark theme: the background `#060607`, cards `#111113`, lines in white at 8 percent, the main text `#f4f4f5`, the second text `#8d9098` (contrast on a card at least 5.9). The accent `#4059f5` for buttons (white text, contrast 5.3) and `#8095ff` for icons and text on dark (contrast 6.7). The light theme has the same structure.
- **Surface.** The class `.surface`: a flat card with a border all round, a soft shadow and the radius 2xl (slice 26 removed the gradient and the cursor spot). `.surface-lift` raises a card by 2 pixels. Cards, tables, the scan and link bars, the topology nodes and the topology canvas are made with it. Menus, dialogs, tooltips and sheets use `popover`.
- **Frame.** A permanent sidebar with the brand, the groups "Workspace" and "Administration", an item with an indicator and a glow, and a user card with an avatar at the bottom. The top bar: on a narrow screen a round menu button and the brand, on a wide one a capsule with the page title, and on the right a round theme button. The sign-in page: the brand and a card in the center.
- **Background.** `AmbientBackground`: a canvas over the whole window, up to 110 dots (the number depends on the area), about half are born in groups that drift together, thin lines between close dots, twinkling, three light pulses along the lines, a reaction to the cursor (a glow and lines to the nearest dots, a shift by depth). The brightness is low, it is drawn behind the content, with `aria-hidden` and `pointer-events: none`, it stops in a hidden tab, and under `prefers-reduced-motion` it draws one frame. The dot computation is moved into `particles.ts` and checked by tests without a canvas. (Slice 26 removed the two soft spots of light.)
- **Motion.** Page appearance: the page fades in and its sections rise one after another (a delay of 70 ms per section, 700 ms for the rise, a quint curve). Micro-interactions of 150-300 ms: buttons, menu items, icons, table rows, menus and tooltips (a short appearance). `transform` and `opacity` are animated, and there is no layout recalculation.
- **The default theme is dark** (see amendment 32).

Do not: WebGL and three.js (canvas 2D is enough, and the dependency and the risk for weak devices are unneeded), loud neon, fully glass surfaces, emoji instead of icons, an animation that gives no feedback.

Acceptance criteria.
1. No component writes a color: colors only through tokens, both themes are readable, and the contrast of the main and the second text is at least 4.5.
2. There are no external requests: fonts and scripts come from the same origin, the CSP did not change, and the browser console has no errors on all pages.
3. Under `prefers-reduced-motion: reduce` there is neither dot drift nor section appearance.
4. At 1440, 1024 and 390 pixels there is no horizontal page scroll, text is not cut off and elements do not overlap (tables scroll inside their own card).
5. The background does not interfere with reading: the brightness of dots and lines is low, and the content is always on top.
6. All existing page tests pass without changing their expectations, except for the themes (`dark` by default).

---

### Slice 24 - updates and settings in the panel

The goal: the owner sees which version runs, learns that a newer one exists, and can update and change every setting without a terminal.

Files: `internal/update/`, `internal/setup/panel.go`, `internal/setup/helper.go`, `internal/setup/update.go`, `internal/api/system.go`, `cmd/netscribe/system.go`, `deploy/netscribe-helper.service`, `deploy/netscribe-helper.path`, `web/src/components/VersionBadge.tsx`, `web/src/components/UpdateDialog.tsx`, `web/src/pages/Settings.tsx`.

- **Check.** `update.Checker` asks the fixed address, keeps the last good answer, refuses a draft, a pre-release, a tag that is not a version and a link outside the repository.
- **Install.** `update.Installer` downloads `netscribe_<version>_linux_<arch>.tar.gz` and `checksums.txt` of the same tag, compares the SHA-256 sum, extracts the program and replaces the old one with a rename. A wrong sum changes nothing.
- **Helper.** See amendment 34. Two words only. It never takes a version, a path or a command from the request.
- **Console.** `Update` shows the installed and the newest version, the first lines of the release notes and the release link, asks, installs, writes the units, restarts and waits for the panel.
- **Panel.** The badge, the dialog (Update now / Not now, release and changelog links, progress and a reload at the end), the settings page with the same groups as the console.

Acceptance criteria.
1. A build marked `dev` is never shown as outdated, and a failed check keeps the last answer and shows no error to a viewer.
2. A wrong checksum, an archive without the program and a bad tag leave the installed program untouched.
3. A request file that is a link, is larger than 64 bytes or holds any other word runs nothing and is removed.
4. A change that the config would refuse saves nothing and keeps the file as it was; comments of the file stay.
5. No secret is sent to the page or written to the audit log.
6. No role below administrator reaches the update, restart or settings routes, and no token does.

### Slice 27 - trusted devices, notifications and risky services

The goal: the owner learns about a new or vanished device and about a dangerous open port without opening the panel, and can tell known devices from unknown ones.

Files: `internal/store/migrations/0011_device_trust.sql`, `internal/store/queries/devices.sql`, `internal/model/model.go` (`Device.Trusted`), `internal/model/risk.go`, `internal/notify/` (package, imports only `config` and `model`), `internal/config/` (the `notify` block and its checks), `cmd/netscribe/notify.go` (hands every `scan.finished` event of the hub to the notifier; the scanner does not change), `internal/api/notifications.go`, `internal/api/devices.go`, `internal/api/services.go`, `internal/api/router.go`, `web/src/pages/Inventory.tsx`, `web/src/components/DevicePanel.tsx`, `web/src/pages/Services.tsx`, `web/src/pages/Settings.tsx`.

- **Trust.** `trusted` is set through `PATCH /api/devices/{id}` with the usual `version`. A device found by a scan starts untrusted. A manual device is created trusted. The inventory shows a badge for untrusted devices and filters by it.
- **Risk rules.** A fixed table in `internal/model/risk.go`, no config. `high`: 23/tcp Telnet, 69/udp TFTP, 5900/tcp VNC. `medium`: 21/tcp FTP, 445/tcp SMB (the version is not known, so the text says to check it), 3389/tcp RDP, 161/udp SNMP. The function takes a port and a protocol and returns a severity and one line, nothing else.
- **Events.** `device_added`: a device that a scan created and that is untrusted. `device_offline`: the change feed entry of the scan, for trusted and untrusted devices alike. `port_opened`: a service created on a device that already existed. `risky_service`: a new service with a risk. `scan_failed`: a scan that ended with an error. The notifier reads them from the scan that just finished, so a repeated scan sends nothing twice.
- **Delivery.** See section 9.6. A channel that fails does not stop the others.
- **Panel.** The trust toggle in the device panel, the badge and the filter in the inventory, a risk badge in the services table, the channel list and a "Send test" button on the settings page. The panel does not edit channels: they hold secrets and live in the config and in the console.

Acceptance criteria.
1. A device that existed before the migration is trusted, a device found afterwards is not, and a manual device is trusted.
2. `PATCH` with a stale `version` gives 409 and leaves `trusted` as it was; a viewer gets 403 and no token without `devices:write` can change it.
3. A scan that finds one new device sends exactly one message per channel, and the same scan data run again sends none.
4. A message never holds a control character from the network, never exceeds 20 lines and never holds a secret.
5. A webhook that answers with a redirect, times out or answers 500 is retried once, logged without its address and does not fail or delay the scan beyond the timeouts.
6. An e-mail channel without STARTTLS or with a certificate that does not verify sends nothing.
7. `GET /api/notifications` and the page never contain a URL, a token, a chat id or a password; a viewer and an operator get 403 and a token gets 403.
8. `POST /api/notifications/test` for an unknown channel answers 404, a second call within 10 seconds answers 429, and a delivery error answers 502 with no secret in the text.
9. A config with a duplicate channel name, an unknown type, an unknown event or a missing required field is rejected as a whole and keeps the old config running.
10. Every risk rule has a test for its port and protocol, and 23/udp is not risky.

### Slice 28 - overview and device history

The goal: one page that says how the network is doing, and for each device the answer to "how often is it there, and has it moved".

Files: `internal/store/migrations/0012_device_presence.sql`, `internal/store/queries/presence.sql`, `internal/store/apply.go` (writing the presence rows), `internal/store/history.go`, `internal/store/overview.go`, `internal/model/model.go` (`DeviceHistory`, `Overview`), `internal/api/overview.go`, `internal/api/devices.go`, `internal/api/router.go`, `web/src/pages/Overview.tsx`, `web/src/components/HistoryTab.tsx`, `web/src/components/DevicePanel.tsx`, `web/src/App.tsx`, `web/src/components/` (the navigation).

- **Presence.** `ApplyResult` writes one `device_presence` row for each device that is not manual and that this scan saw or that lies in its targets, after the scan was merged and before the changes are written, with `online` as the device has it after the merge and the `ip` it has then. A failed scan writes none. Rows go with their scan and with their device.
- **`GET /api/devices/{id}/history`** answers `{ "history": { "scans": 120, "online": 118, "uptime": 98.3, "ips": [ { "ip": "192.168.1.9", "from": "...", "to": "..." } ], "outages": [ { "from": "...", "to": null } ], "points": [ { "scanId": 7, "at": "...", "online": true, "ip": "192.168.1.9" } ] } }`. `uptime` is the percent of the stored scans that saw the device, with one decimal, and `null` when there are no rows. `ips` lists the addresses the device had, newest first: `from` is the time of the first scan with that address, `to` the time of the last. `outages` lists runs of scans that did not see the device, newest first, at most 20, `to` is the time of the first scan that saw it again and `null` while the device is still away. `points` are the last 100 rows, oldest first. A device that does not exist gives 404; a manual device gives 200 with `scans: 0`.
- **`GET /api/overview`** answers `{ "overview": { "devices": { "total": 12, "online": 9, "offline": 3, "unknown": 2, "newThisWeek": 1 }, "risky": 2, "lastScan": null, "recentScans": { "total": 10, "failed": 1 }, "changes": [] } }`. `unknown` counts untrusted devices, `newThisWeek` the devices that a scan first saw in the last 7 days, `risky` the services with a risk, `lastScan` the newest scan of any status or `null`, `recentScans` the last 10 scans, `changes` the 10 newest changes in the form of `GET /api/changes`.
- **Web.** The page `/overview` shows the counts as tiles, the last scan (as the scan bar of the inventory does), the scan health ("1 of the last 10 scans failed") and the last changes; the tiles for online, offline and unknown devices link to the inventory with the matching filter (`?status=online|offline`, `?trust=unknown`, which the inventory reads on load), the others to the page that has the details. The tab "History" of the device panel shows the uptime with the number of scans it rests on, the addresses and the outages in words and times. The text says that the history starts when slice 28 was installed.

Acceptance criteria.
1. A completed scan writes one row per scanned non-manual device and none for manual devices; a failed scan writes none; `PruneScans` removes the rows of the scans it deletes.
2. `uptime` is the share of the stored scans that saw the device, and a device that was added in the 3rd of 4 scans has `scans: 2`.
3. A change of address shows as two entries in `ips`; an address that came back shows as a third.
4. A run of missed scans is one outage, an outage that is still going on has `to: null`, and a device that is back has a closed one.
5. A device that does not exist gives 404, a non-numeric id gives 404, a viewer may read both routes, a request without a session gets 401.
6. `GET /api/overview` on an empty database answers zeros, `lastScan: null` and `changes: []`, never `null` lists.
7. `newThisWeek` counts a device first seen 6 days ago and not one first seen 8 days ago; manual devices are not counted.
8. The overview page shows an `EmptyState` before the first scan, and a tile never shows a number it was not given.

### Slice 29 - groups, bulk edit and CSV import

The goal: one install documents several networks, and a person can sort and change many devices at once instead of one by one.

Files: `internal/store/migrations/0013_groups.sql`, `internal/store/queries/groups.sql`, `internal/store/groups.go`, `internal/store/bulk.go`, `internal/store/manual.go`, `internal/model/model.go` (`Group`, `GroupRef`, `Device.Group`), `internal/model/csv.go` (the CSV parser, pure), `internal/api/groups.go`, `internal/api/bulk.go`, `internal/api/devices.go`, `internal/api/router.go`, `web/src/pages/Groups.tsx`, `web/src/pages/Inventory.tsx`, `web/src/components/DevicePanel.tsx`, `web/src/components/ImportDialog.tsx`, `web/src/components/BulkBar.tsx`, `web/src/App.tsx`.

- **Group.** `{ id, name, description, vlan, ranges, deviceCount, version }`. The name is 1 to 40 characters without control characters and unique without regard to case; `vlan` is 1 to 4094 or `null`; `ranges` holds at most 16 IPv4 CIDRs, each written as its network address (`192.168.1.0/24`, not `192.168.1.5/24`). A bad value gives 400 with the text of the first problem, a taken name gives 409, a stale `version` gives 409.
- **Effective group.** `Device.group` is `{ id, name, vlan }` or `null`. If `groupId` is set the device has that group. Otherwise it has the group with the lowest id whose ranges contain the device's address, and `groupAuto` is `true`. A device without an address and without `groupId` has none. Deleting a group sets `group_id` to `NULL` and the ranges stop applying, so its devices fall back to the next matching group or to none.
- **Filter.** `GET /api/devices?group=<id>` keeps the devices whose effective group is that one; `group=none` keeps those without one. Any other value gives 400.
- **Bulk edit.** `POST /api/devices/bulk` changes the given fields on every listed device in one transaction. `ids` has 1 to 200 distinct positive numbers. A device that does not exist gives 404 and nothing is changed. A body with no field to change gives 400. A change of `kind` locks the kind as a single edit does, each device's `version` rises by one, and the audit log gets one `device_bulk_edit` entry with the number of devices and the field names, never a list of ids longer than 20.
- **CSV import.** The first line names the columns, in any order, from `label`, `ip`, `mac`, `hostname`, `kind`, `group`, `notes`; A row follows the identity rule of `POST /api/devices`: it needs a `label`, an `ip` or a `mac`, and a row of blank cells is refused. `group` is a group name that must exist. Values follow the rules of `POST /api/devices`. A cell is text: nothing is evaluated, and a cell that starts with `=`, `+`, `-` or `@` is stored as typed. The answer of a good file is `{ "created": 12 }` with 201, and of a dry run `{ "wouldCreate": 12 }` with 200. A bad file creates nothing and answers 400 with `{ "error": "3 rows have problems", "rows": [ { "line": 4, "error": "ip is not an address" } ] }`, at most 50 rows listed. A MAC or address that another record has gives 409 for the whole file with the line. More than 1000 rows or 1 MiB gives 413.
- **Web.** The page `/groups` lists, creates, edits and deletes groups (editing needs `devices:write`). The inventory gets a group column, a group filter, row checkboxes and a bar for the selected rows (trust, kind, group), and an "Import CSV" button that checks the file first and shows the problem lines. The device panel shows the group and lets an editor change it, saying when the group comes from the ranges.

Acceptance criteria.
1. A device in `192.168.1.0/24` shows the group that lists that range, and `groupAuto` is `true`; setting `groupId` wins over the range; clearing it returns to the range.
2. With two groups whose ranges overlap, the lower id wins; deleting it hands the device to the other one.
3. Deleting a group deletes no device; a viewer gets 403 on every write route and 200 on the reads; no session gets 401.
4. Group name, VLAN, range and count rules each have a test with a bad value, and an overlong `ranges` list or a range with host bits set gives 400.
5. Bulk edit with one missing id changes nothing and gives 404; with 201 ids gives 400; it raises the version of every device it changed and writes one audit entry.
6. An import with one bad row creates nothing and lists that row; a good file creates every row as a trusted manual device; a dry run creates nothing.
7. An import with a row whose `=cmd()` cell is stored as that text, an unknown `group` is a row problem, and a duplicate MAC inside the file is a row problem.
8. The parser handles quoted cells with commas, quotes and line breaks, a byte order mark, and CRLF line endings, and refuses a file without a header.
9. The inventory filter by group sends `group=` and the selection bar changes only the selected rows.

### Slice 30 - saved filters

The goal: the view a person uses every day, "unknown devices of the office VLAN", is one click away instead of four.

Files: `internal/store/migrations/0014_saved_filters.sql`, `internal/store/queries/filters.sql`, `internal/store/filters.go`, `internal/model/filter.go` (the rules, pure), `internal/api/filters.go`, `internal/api/router.go`, `web/src/components/SavedFilters.tsx`, `web/src/pages/Inventory.tsx`, `web/src/pages/Services.tsx`, `web/src/pages/Containers.tsx`.

- **Rules.** `page` is `inventory`, `services` or `containers`. `name` is trimmed, 1 to 40 characters, without control characters, unique per user and page without regard to case. `query` is a query string of at most 300 characters. The keys allowed are `q` (all pages, at most 100 characters), and for the inventory also `status` (`online` or `offline`), `trust` (`unknown` or `trusted`) and `group` (`none` or a positive whole number). A key may appear once, an unknown key is refused, an empty value is dropped. The server stores the canonical form (keys in alphabetical order, encoded by `url.Values.Encode`) and returns it, so the same filter saved twice looks the same. A query with nothing left in it is refused: a filter must filter something. A person has at most 20 filters per page.
- **Ownership.** Every route works on the filters of the session or token that asks. Another person's id is 404, never 403, so ids do not leak. Deleting a user deletes his filters.
- **Web.** The control sits next to the search field: a menu of the saved filters (choosing one applies it to the page), a "Save current filter" action that asks for a name, and a delete button for each saved filter. A filter that names a group that no longer exists still applies and shows no devices; the page says nothing special about it.

Acceptance criteria.
1. A filter is saved in canonical form, listed newest first, and listed only for the person who saved it.
2. A second person gets 404 on the first person's filter id and does not see it in the list; deleting it leaves it in place.
3. The same name in other capitals on the same page gives 409; the same name on another page or for another person is fine.
4. Each rule of the list above has a test with a bad value: unknown page, empty and overlong name, control characters, unknown key, repeated key, bad `status`, `trust` or `group`, a query of 301 characters, a query with only empty values, and the 21st filter.
5. A viewer may save and delete his own filters; no session gets 401; a token with the read scope cannot save (it is a write).
6. The control applies a saved filter to all the fields of the page it belongs to and clears the fields it does not name.

### Slice 31 - backup and restore in the panel

The goal: an administrator saves the whole install to one file and brings it back, from the panel or from a terminal, without knowing where the files live.

Files: `internal/backup/` (new package, imports only `config`), `internal/store/backup.go` (a consistent copy of the database and the check of a copy), `internal/api/backup.go`, `internal/api/router.go`, `internal/setup/helper.go` (the word `restore`), `cmd/netscribe/backup.go` (`netscribe backup` and `netscribe restore`), `web/src/pages/Settings.tsx`, `web/src/components/BackupCard.tsx`.

- **File.** A `.tar.gz` named `netscribe-<date>.tar.gz` with exactly three kinds of entry: `netscribe.db` (a copy made with `VACUUM INTO`, so a scan that runs meanwhile cannot tear it), `netscribe.yaml` (the config as it is, secrets included) and `manifest.json` (`{ "version", "schema", "createdAt" }`; `schema` is the number of the last applied migration). With slice 35 the entry `totp.key` joins them. Nothing else is read from an archive and nothing else is ever written to it.
- **Secrets.** A backup holds the config with its secrets, so it is as sensitive as the config. The download answers `Cache-Control: no-store` and the page says so. The archive is not encrypted in this slice: the person keeps it as he keeps `netscribe.yaml`.
- **`GET /api/backup`** (`system:manage`, never in a token) streams the archive and writes `backup_create` to the audit log. It needs the password of the person in the header `X-Confirm-Password` (UTF-8 bytes, base64 encoded, because a header holds no characters beyond Latin-1), because a stolen session must not be enough to take every secret. The archive is made in a temporary file first, so a failure answers 500 before any byte is sent, and the transfer gets its own longer deadline.
- **`POST /api/backup/restore`** (`system:manage`, never in a token) takes the archive as the request body (limit 1 GiB) and the password in `X-Confirm-Password`. It only checks and stages: it reads the archive without extracting paths (names are matched against the fixed list, a link, a directory, an absolute path or `..` is refused), checks `manifest.schema` against the newest migration of this binary (a newer schema is refused: the program cannot read it), runs `PRAGMA integrity_check` and `PRAGMA foreign_key_check` on a temporary copy, runs `config.Validate` on the config, empties the table `sessions` of the staged copy (everybody signs in again), refuses a config whose `database` path differs from this install's (the unit may write only its own state directory), and then leaves the checked files in `<state dir>/restore/` and the request word `restore` for the helper of slice 24. The helper takes the stage over with `chown -R -h root:root`, checks that the files are regular and that the config loads, stops the service, keeps the current database and config as `*.before-restore`, copies the staged files over them (an existing file keeps its owner and mode), starts the service and waits for the panel to answer. If it does not answer, the helper puts the old files back and starts the service on them; either way the result is in `status.json`. The helper unit may now also write the config directory. The answer is 202. Without the helper the answer is 501 and the page shows `sudo netscribe restore <file>`.
- **CLI.** `netscribe backup --out FILE` (mode `0600`, refuses to overwrite) and `netscribe restore FILE` (root, stops the unit, the same checks, asks first, `--yes` for scripts). The console gets both.
- **Web.** A card on the Settings page: a button to download (asks for the password), a file picker to restore with the result of the checks (schema, date, number of devices) and a second confirmation that says the current data will be replaced.

Acceptance criteria.
1. A backup of a database with a running scan opens as a valid database with the rows of one moment, and the archive holds only the listed names.
2. Download and restore need `system:manage` and the right password: a viewer, an operator and a token get 403, no session gets 401, a wrong password gets 403 and writes `access_denied`.
3. An archive with `../x`, an absolute path, a symlink, an entry that is too large, a duplicated entry, a missing database or a bad gzip is refused and nothing is staged.
4. A database with a newer schema, a failed `integrity_check` or a config that does not pass `Validate` is refused with the text of the first problem and nothing is staged.
5. A restore replaces the data, keeps the old files as `*.before-restore`, clears the sessions, and a failed start puts the old files back and says so in `status.json`.
6. The restore request file holds one word, the helper uses nothing else from it, and the staged directory is not readable by other users.
7. A secret never appears in a log line, in an audit entry or in the answer of the check.
8. Backup then restore on a fresh install gives the same devices, groups, users and settings.

### Slice 32 - Prometheus metrics

The goal: the owner watches Netscribe in the tool he already has.

Files: `internal/metrics/` (new package, imports only `model`; the text format is written by hand, there is no dependency), `internal/store/metrics.go`, `internal/api/metrics.go`, `internal/api/router.go`, `internal/config/` (the `metrics` block), `cmd/netscribe/`, `web/src/pages/Settings.tsx`.

- **Route.** `GET /metrics` needs `topology:read`, so a Prometheus job uses a read token (`authorization: { credentials: ndt_... }`). It answers `text/plain; version=0.0.4`. It is registered only when `metrics.enabled` is true (default `false`, applied without a restart).
- **Series.** `netscribe_build_info{version}`, `netscribe_devices{status="online|offline"}`, `netscribe_devices_untrusted`, `netscribe_devices_new_this_week`, `netscribe_risky_services`, `netscribe_recent_scans{status="done|failed"}` (the latest finished scans the overview looks at), `netscribe_last_scan_timestamp_seconds`, `netscribe_last_scan_duration_seconds` and `netscribe_last_scan_ok` (1 or 0). They are all taken from the same numbers as `GET /api/overview`, so the two cannot disagree. Every series is a gauge. Series for containers and for the size of the database can follow when somebody needs them.
- **Labels.** Only the fixed words above. Nothing from the network (a host name, a banner, a container name) is ever a label or a value, so cardinality is bounded and the output cannot be injected.
- **Cost.** One read transaction, a few `COUNT` queries, no scan of a large table in a loop. The answer is cached for 5 seconds.
- **Web.** The switch is a setting of the Settings page and `netscribe config`, with the line `prometheus.yml` the person pastes.

Acceptance criteria.
1. With `metrics.enabled: false` the route answers 404 for everyone.
2. No session gets 401, a read token gets 200, and every line of the output is a HELP line, a TYPE line or a sample line of the text format (checked with a line pattern in the test, because the Prometheus parser would be a new dependency).
3. A database with a device named `a"b\n# HELP x` produces an output that is still valid and does not contain that name.
4. The counts equal the counts of `GET /api/overview` for the same data.
5. Two requests within 5 seconds read the database once.
6. An empty database answers zeros, never a missing series.

### Slice 33 - health page

The goal: what `netscribe doctor` says in a terminal, an administrator reads in the panel.

Files: `internal/setup/doctor.go` (the checks become data: `Check{ID, Status, Title, Detail, Fix}`), `internal/api/health.go`, `internal/api/router.go`, `cmd/netscribe/health.go` (the adapter), `web/src/pages/Health.tsx`, `web/src/App.tsx`.

- **Route.** `GET /api/health` (`system:manage`) runs the checks that need no root and answers `{ "checks": [ { "id", "status": "ok|warn|fail", "title", "detail", "fix" } ], "ranAt" }`. The same list is what `netscribe doctor` prints, from the same code. `POST /api/health/run` does a fresh run, at most one per 10 seconds (429 after that); `GET` returns the last result.
- **Checks.** Not the whole of `doctor`: the install checks of `doctor` (root, the service account, the unit) make no sense for a service that runs without root, so the panel has its own package `internal/health` with the checks that the running service can make about itself: config file permissions, free disk space where the database lives, scan targets set, time since the last scan against `scan.interval` (and a failed last scan), nmap found when switched on, a browser for PDF export, the Docker socket when switched on, TLS certificate expiry (warn under 14 days, fail when expired) and whether the update helper is installed. Notification channels and the ICMP and raw socket rights can follow. Every check reads through a `Probe` of injected functions, so tests answer for the machine.
- **Read only.** A check changes nothing and sends nothing outside the machine, except the address check of an update (already allowed by slice 24). `fix` is a sentence or a command to copy, never run by the panel.
- **Web.** The page `/health` groups failures first, shows the time of the run, a "Run again" button and the fix next to each problem. The navigation item shows a dot when a check fails.

Acceptance criteria.
1. The checks list is fixed and each check has a stable id, a title, a status and, for a problem, a detail and a fix; a healthy install shows no warning.
2. Viewer, operator and token get 403, no session 401.
3. A failing check shows `fail` with a `fix`; a stale last scan (older than three intervals) shows `warn`.
4. `POST /api/health/run` twice within 10 seconds answers 429 the second time.
5. No answer, log line or `detail` holds a secret or the content of the config.
6. A check that panics or hangs ends with `fail` after 5 seconds and does not stop the others.
7. The navigation dot for a failing check is not built yet; the page sorts problems first.

### Slice 34 - API reference page

The goal: tokens exist, so the API has a reference that is always true.

Files: `internal/api/openapi.go`, `internal/api/routedocs.go` (one entry per route: summary, parameters, body, answers), `internal/api/router.go`, `web/src/pages/ApiDocs.tsx`, `web/src/App.tsx`.

- **Source of truth.** The route table. A route without an entry in `routeDocs` fails a test, and an entry without a route fails it too, so the reference cannot drift. The OpenAPI 3.1 document is built at request time from the table (method, path, permission) and the entries.
- **Routes.** `GET /api/openapi.json` (any session or token, no extra permission) lists only the routes the caller may use. The page `/reference` (not `/api`, which the server owns) renders it in the panel with plain components: the permission of each route, whether a token may call it, the query parameters and a sentence on the body and the answer, an example `curl` with a placeholder token, and a "how to get a token" paragraph.
- **No external tools.** No Swagger UI or CDN: the CSP of section 9.4 stays as it is.
- **Not documented.** The routes that only a session may use (`/api/auth/*` except `me`) are listed as "session only".

Acceptance criteria.
1. Every route of the table has one entry and every entry has a route (test over the table).
2. The document validates as OpenAPI 3.1 in the test, and a viewer's copy lacks the `system:manage` routes.
3. A token that cannot use a route sees it marked "not available to tokens".
4. The page works without a network request to another origin.
5. The `curl` examples never contain a real token.

### Slice 35 - second factor and the list of sessions

The goal: a stolen password is not enough, and a person can see and end the sessions of his account.

Files: `internal/auth/totp.go` (RFC 6238, pure), `internal/auth/mfa.go`, `internal/auth/seal.go` (AES-256-GCM with the key file), `internal/store/migrations/0015_mfa.sql`, `internal/store/queries/mfa.sql`, `internal/api/mfa.go`, `internal/api/sessions.go`, `internal/api/auth.go`, `internal/api/router.go`, `web/src/pages/Account.tsx`, `web/src/pages/Login.tsx`, `web/src/components/TotpSetup.tsx`.

- **TOTP.** SHA-1, 6 digits, 30 second step, one step of drift either way, as authenticator apps expect. The secret is 20 random bytes. A code is accepted once: the last used step is stored, and the same or an earlier step is refused.
- **Storage.** `user_totp(user_id, secret_sealed, confirmed_at, last_step)` and `recovery_codes(user_id, hash, used_at)`. The secret is sealed with AES-256-GCM under a key in `<state dir>/totp.key` (mode `0600`, created on first use, 32 random bytes), so a copy of the database alone does not hold the secrets. Ten recovery codes are shown once, each 10 characters from a 32 letter alphabet, and stored as argon2id hashes. The backup of slice 31 includes the key file.
- **Setup.** `POST /api/auth/totp/setup` (session, password in the body) returns the secret and the `otpauth://` URI, nothing is active yet. `POST /api/auth/totp/enable` takes a code, activates and returns the recovery codes. `DELETE /api/auth/totp` takes the password and a code (or a recovery code). `POST /api/users/{id}/totp/reset` (`users:manage`) removes a user's second factor and revokes his sessions.
- **Sign-in.** With TOTP on, `POST /api/auth/login` checks the password and answers 200 `{ "mfa": true, "challenge": "<opaque>" }` with no cookie. `POST /api/auth/login/totp` takes the challenge and a code or a recovery code and then sets the session. A challenge lives 5 minutes, works once, allows 5 tries, and is kept in memory (a restart asks for the password again). Failed codes count into the lockout of section 9.2 for the pair (IP, username). The answer for a wrong password does not change: it is the same 401, and the second step is never reached without the password.
- **Setup page.** It shows the key to type and the `otpauth` address as a link; a QR code needs a drawing library or a hand written encoder and can follow. The key file is created at start next to the database, and a key that cannot be read stops the start, so a broken key never lets accounts in without their code. The backup and the restore carry the key file.
- **Policy.** `auth.requireTotp` (default `false`): when true, an account without a second factor may only open the account page and set it up, the way `must_change_password` works.
- **Sessions.** The session list is built first, apart from the second factor. The table already holds `ip`, `user_agent` and `last_seen_at`; the public id of a session is the first 20 characters of its stored hash, which names it in a request and cannot be turned into the cookie, so no migration is needed. The user agent is cut to its first 120 printable characters. `GET /api/auth/sessions` lists the sessions of the caller with `current`; `DELETE /api/auth/sessions/{id}` ends one of them (404 for another person's id); `DELETE /api/auth/sessions` ends all but the current one. Tokens may use none of these routes.
- **Audit.** `totp_enable`, `totp_disable`, `totp_reset`, `totp_failed`, `session_revoke`.

Acceptance criteria.
1. The TOTP code matches the vectors of RFC 6238 (the SHA-1 table, six digit tails) and a code is refused the second time within its step.
2. A password without the second step never produces a session cookie, and a challenge fails after 5 tries, after 5 minutes and after use.
3. A recovery code works once and then fails; ten are made and none is stored in clear text.
4. A database copy without `totp.key` does not yield a secret; a wrong or missing key refuses to start the second factor and says why.
5. A user cannot see or end another person's session (404), `DELETE /api/auth/sessions` keeps the current one, and ending a session makes its cookie fail at once.
6. Failed codes lock the pair (IP, username) like failed passwords.
7. Resetting a user's second factor needs `users:manage`, ends his sessions and is audited; a token cannot call any new route.
8. With `auth.requireTotp: true` a user without TOTP can reach only the account page and the setup routes.

### Slice 36 - single sign-on with OIDC

The goal: a team signs in with the identity provider it already has, and the provider's own second factor applies.

Files: `internal/auth/oidc.go`, `internal/config/` (`auth.oidc`), `internal/store/migrations/0016_identities.sql`, `internal/store/queries/identities.sql`, `internal/api/oidc.go`, `internal/api/router.go`, `web/src/pages/Login.tsx`, `web/src/pages/OidcDone.tsx`, `go.mod` (the libraries `github.com/coreos/go-oidc/v3` and `golang.org/x/oauth2`).

- **Why a library.** Verifying a signed token is the one thing not written by hand: the two libraries do discovery, key rotation and signature checks. This is the only new dependency of the plan, and `go mod verify` and `govulncheck` apply to it.
- **Config.** `auth.oidc: { issuer, clientId, clientSecret (Secret), redirectUrl, scopes: [openid, profile, email], allowedEmailDomains: [], autoCreate: false, defaultRole: viewer, roleClaim: "", roleMap: {} }`. `issuer` and `redirectUrl` must be `https` (`http` only for a loopback address). A block with a missing or bad field rejects the whole config. `defaultRole` is never `admin`; a role from `roleMap` may be.
- **Flow.** Authorization code with PKCE (S256), `state` and `nonce`. `GET /api/auth/oidc/login` (public) sets the cookie `netscribe_oidc` (`HttpOnly`, `SameSite=Lax`, `Secure` over HTTPS, 10 minutes, holds the state, nonce and verifier) and redirects to the provider. `GET /api/auth/oidc/callback` (public) checks the state against the cookie, exchanges the code, verifies the ID token (signature, `iss`, `aud`, `exp`, `nonce`) and `email_verified`, finds or creates the user, creates a session, and redirects to `/oidc/done`, a static page that goes to `/` with a script from the same origin, because a `SameSite=Strict` session cookie is not sent on the navigation that follows a cross-site redirect. `GET /api/auth/providers` (public) answers `{ "oidc": { "name": "..." } }` or `{}`.
- **Users.** `user_identities(issuer, subject, user_id)`; the key is the issuer and the subject, never the e-mail. A first sign-in creates a user only when `autoCreate` is true and the e-mail domain is in `allowedEmailDomains`; otherwise it ends with the same page as any refusal. A user created this way has no password and cannot sign in locally. The role is read at every sign-in, so a change at the provider applies at once; a role removed at the provider is not kept. The last local administrator rule of section 9.2 holds.
- **Local sign-in stays.** There is no switch that turns the password form off, so a broken provider cannot lock the owner out.
- **Network.** The server asks only the issuer and the addresses its metadata names (the token and key endpoints), with a 10 second timeout, a 1 MiB limit and no redirects to another host. This is the second address the program asks after the update check (section 9.6).
- **Audit.** `oidc_login`, `oidc_login_failed`, `oidc_user_create`.

Acceptance criteria.
1. A test provider (in process) completes the flow, and the user gets a session with the mapped role.
2. A wrong state, a replayed code, a wrong nonce, a wrong audience or issuer, an expired token, a token signed with another key, an unverified e-mail and a missing cookie are each refused with the same generic page.
3. `redirectUrl` cannot be changed by a request; the callback accepts no `next` or `redirect` parameter.
4. A user is found by issuer and subject: the same e-mail with another subject is a different user, and an existing local user is never taken over by an e-mail match.
5. `autoCreate: false` or a domain outside the list creates nothing; `defaultRole: admin` is rejected by `Validate`.
6. The client secret appears in no log line, audit entry, API answer or export, and the settings page shows only that it is set.
7. A role change at the provider applies at the next sign-in, and a user whose role mapping disappears falls to `defaultRole`.
8. With OIDC on, `POST /api/auth/login` still works for local users.

### Slice 37 - Russian interface

The goal: the panel speaks Russian to the people who want it, and English stays the default of the code.

Files: `web/src/i18n/index.ts`, `web/src/i18n/en.ts`, `web/src/i18n/ru.ts`, `web/src/components/`, `web/src/pages/`, `web/src/lib/format.ts`, `web/src/design-rules.test.ts`, `docs/` (a paragraph).

- **Mechanism.** A small own module, no library: `t("key", { n })`, a typed key list taken from `en.ts`, plural forms through `Intl.PluralRules`, dates and numbers through `Intl`. The language is `localStorage` `netscribe.lang` (`en`, `ru`, anything else means the browser language, then `en`), switched in the user menu, and `<html lang>` follows it.
- **What is translated.** Every string of the panel. What is not: API error texts (the server answers in English; the panel shows a Russian text for the known ones, and the English text for the rest), notification messages, exports, the CLI and the audit log, which stay English so that logs read the same everywhere.
- **Rules.** A key exists in both files with the same placeholders. A missing Russian key falls back to English in production and fails the test. The rules of slice 26 about hyphens and sentence case are checked on the English file; the Russian file follows Russian typography (a long dash is allowed there).
- **Layout.** Russian strings are longer: the pages are checked at 1280 and 390 pixels.

Acceptance criteria.
1. `en.ts` and `ru.ts` have the same keys and the same placeholders (test).
2. No component holds a literal user visible string outside the dictionaries (a lint rule or a test over the source).
3. Plural forms are right for 1, 2, 5, 11, 21 and 22 devices in Russian.
4. The language survives a reload, follows `navigator.language` when unset, and sets `<html lang>`.
5. A known API error shows in Russian and an unknown one shows its English text.
6. At 390 pixels no button or heading overflows in Russian (checked in the e2e run of slice 42).
7. The sentences the server writes in English and the panel shows (the notes of the risk rules, the health checks, the settings catalog, the change feed, the reasons of the classifier, the messages about a file of devices and the API reference) have a Russian text in `web/src/i18n/server.ru.ts` or a pattern in `web/src/i18n/server.ts`, and `server.test.ts` reads the Go sources and fails when a fixed sentence of them has no Russian text (amendment 74). The audit actions and results show in words, and the code stays in the tooltip.

### Slice 38 - device actions

The goal: from a device row a person wakes a machine and opens its web page or SSH session.

Files: `internal/collector/wol.go` (network code, sends only), `internal/api/wake.go`, `internal/api/router.go`, `web/src/lib/links.ts`, `web/src/components/DevicePanel.tsx`, `web/src/pages/Services.tsx`, `web/src/components/ServiceLink.tsx`.

- **Wake on LAN.** `POST /api/devices/{id}/wake` (`scans:run`, so operator and administrator) sends one magic packet (6 bytes `FF`, then the stored MAC 16 times) as a UDP broadcast to port 9 on the broadcast address of the local interface whose subnet holds the device's address. The MAC comes only from the stored device. A device without a MAC, or whose address is in no local subnet, answers 422 with the reason. At most one packet per device per 10 seconds (429 after that) and the packet is sent 3 times 100 ms apart. The answer is 202 and says nothing about whether the machine woke. A broadcast address outside the private ranges is refused (section 9.6). The audit log gets `device_wake`.
- **Service links.** Built in the panel only, from the stored address and port, never from a host name or banner: `http`/`https` for web services (80, 443, 8000 to 8099, 8443, 9000 and services named `http`, `https`), as `<a href target="_blank" rel="noopener noreferrer">`. An IPv6 address is written in brackets. SSH shows a "Copy ssh command" button (`ssh <address>`; a different port adds `-p`), because the browser cannot open `ssh://` safely everywhere. Only these schemes are produced, and the link is built by one function that is tested.
- **No new scanning.** Neither action probes the device.

Acceptance criteria.
1. The packet bytes are exactly 6 times `FF` plus 16 copies of the MAC (test with a fake sender and a loopback UDP listener).
2. A viewer gets 403, no session 401, a token with the read scope 403 and a token with the write scope 202.
3. A device without a MAC, an unknown device, an address in no local subnet, and a public broadcast address are refused with a clear 4xx and no packet.
4. A second request within 10 seconds answers 429 and sends nothing.
5. A service whose banner or host name holds `javascript:` or a quote never changes the produced link, and the link function accepts only a valid IP and a port from 1 to 65535.
6. Every external link has `rel="noopener noreferrer"`.

### Slice 39 - IPv6

The goal: a device that lives on IPv6 is found, shown and documented next to its IPv4 address.

Files: `internal/store/migrations/0017_ipv6.sql`, `internal/collector/ndp.go` (neighbour table over netlink with the standard `syscall` package, a multicast echo to `ff02::1`), `internal/collector/targets.go`, `internal/config/` (targets, `discovery.ipv6`), `internal/model/model.go` (`Device.IP6`), `internal/store/`, `internal/render/`, `internal/api/validate.go`, `web/src/pages/Inventory.tsx`, `web/src/components/DevicePanel.tsx`.

- **Model.** `devices.ip6` (nullable text, one address per device). The MAC stays the identity, so an NDP entry attaches to the device with that MAC and never creates a second one. The address chosen is a global or unique local address that is not temporary and not deprecated, then the link local one. `manual` devices may carry an `ip6`; a value must parse as IPv6, is stored in the canonical form and is unique among devices (409 otherwise).
- **Discovery.** A passive and light method, because a `/64` cannot be swept: one ICMPv6 echo to `ff02::1` on each interface that has a scan target, then a read of the neighbour table, then the usual probes (ICMPv6 echo, the port scan, SNMP, HTTP) against each address found. Switched by `discovery.ipv6` (default `true`; an interface without IPv6 is skipped without an error).
- **Targets.** `scan.targets` may hold an IPv6 prefix. Private means unique local `fc00::/7` and link local `fe80::/10`; a global prefix needs `allowPublicTargets` like a public IPv4 range. A prefix larger than `/112` is refused as a sweep target and the check says to use discovery instead. Section 9.6 gets the same rules in words.
- **Output.** The inventory shows the second address and searches it, the device panel lists it, the exports (Markdown, Draw.io, HTML, PDF), the change feed (`ip6` changes) and the CSV import (a column `ip6`) carry it, and notifications use whichever address the device has.
- **Services.** A service is attached to the address it was found on; the table `services` gets `ip` so that the same port on IPv4 and IPv6 is two rows only when the answers differ.

Acceptance criteria.
1. A neighbour entry parsed from a fixture of the netlink answer attaches to the device with that MAC, and a MAC the store has never seen creates a device with `ip6` and no `ip`.
2. Temporary and deprecated addresses lose to a stable global one, and a link local address is used only when nothing else exists.
3. `fe80::/10` and `fc00::/7` targets are accepted, a global prefix without `allowPublicTargets` is refused, a prefix wider than `/112` is refused, and each has a test.
4. A manual device with a bad or duplicate `ip6` is refused (400, 409), and the canonical form is stored.
5. A scan with `discovery.ipv6: false` does not open the socket, and a machine without IPv6 passes the gate.
6. The exports and the CSV round trip an `ip6` unchanged.
7. Existing IPv4 behavior does not change: the whole earlier suite stays green without edits.

### Slice 40 - better device detection

The goal: the guess about what a device is becomes a scored answer with reasons, and three more signals feed it.

Files: `internal/store/migrations/0018_detection.sql`, `internal/collector/classify.go` (scoring), `internal/collector/tlscert.go`, `internal/collector/dhcp.go`, `internal/model/model.go` (`Device.KindScore`, `Device.KindReasons`, `Service.TLS`), `internal/config/` (`discovery.dhcpListen`, `discovery.tlsCerts`), `internal/api/`, `web/src/components/DevicePanel.tsx`, `deploy/netscribe.service`.

- **Scoring.** Every rule of `classify_rules.csv` gets a weight (new column `weight`, 1 to 100, default 50) and every signal that matches adds its weight to its kind. The kind with the highest total wins when the total reaches 40 and the gap to the next kind is at least 10; otherwise the kind stays `unknown` and the reasons list the candidates. The result is stored as `kind_score` (0 to 100, the winner's total capped) and `kind_reasons` (at most 5 short phrases such as `HTTP banner: nginx`, `port 9100`, `TLS subject: printer`). A kind a person set (`kind_locked`) never changes. Old files without the weight column keep working.
- **TLS certificates.** For open TLS ports (443, 465, 636, 993, 995, 8443 and a service named `https`) the collector reads the peer certificate during a handshake, then closes. It stores the subject common name, the first 5 alternative names, the issuer common name, the validity dates and the SHA-256 fingerprint, all normalized and capped. It sends no application data and does not trust or validate the certificate (the point is to read it), which is marked in the code with the reason. A changed fingerprint on a service makes a change entry `tls_changed`, an expiry in less than 14 days a `tls_expiring` entry.
- **Passive DHCP.** `discovery.dhcpListen` (default `false`) listens for DHCP requests that other machines broadcast, on the interfaces of the scan targets, through a packet socket. It reads and never answers: option 12 (host name), 60 (vendor class) and 55 (the parameter request list, kept as a fingerprint string), and the client MAC. It needs `CAP_NET_RAW`, which the unit grants only when the switch is on (the drop-in written by `netscribe config`), and it is unavailable in the Docker image. At most 50 packets per second are read and a record never fills more than 255 characters. A host name seen only here fills an empty `hostname`, source `dhcp`.
- **Panel.** The device panel shows the score and the reasons and lets a person fix the kind (which locks it, as before). The services tab shows the certificate.

Acceptance criteria.
1. A table of fixtures says which kind wins, and each case lists the reasons (printer by port 9100 plus banner, router by SNMP plus LLDP, camera by port 554 plus vendor).
2. Two kinds within 10 points, or a winner below 40, give `unknown` with the candidates in the reasons.
3. A locked kind survives every scan, and an old rules file without weights still loads.
4. A certificate with a control character, a 10 KB name or a hundred alternative names is stored normalized and capped.
5. The handshake reads and closes: a test server sees no application data, and an expired or self signed certificate is still read.
6. A DHCP packet fixture gives the host name, vendor class and fingerprint; a truncated, oversized or option overflowing packet gives nothing and no panic; the listener never writes to the socket.
7. With `discovery.dhcpListen: false` no socket is opened and the unit has no extra capability.
8. A changed fingerprint writes exactly one `tls_changed` entry and the same scan data again writes none.

### Slice 41 - optional automatic updates

The goal: an owner who wants it gets the newest release without clicking, and a bad release rolls back by itself.

Files: `internal/update/auto.go`, `internal/setup/helper.go` (rollback), `internal/config/` (`updates.auto`, `updates.window`), `cmd/netscribe/`, `web/src/pages/Settings.tsx`, `deploy/netscribe-helper.service`.

- **Config.** `updates.auto` (`off`, `patch`, `minor`; default `off`) and `updates.window` (a local time range such as `03:00-05:00`, default `03:00-05:00`). `patch` allows a newer version with the same major and minor number, `minor` the same major number. A new major version is never installed by itself: the panel shows it as before.
- **How.** The service decides and the helper acts, as in slice 24. Inside the window, with no scan running and no update tried in the last 24 hours, the service writes the request `update` when the check names an allowed version. The helper does what it always does: only the newest release of this repository, the SHA-256 sum checked against `checksums.txt` of the same release.
- **Rollback.** Before replacing the program the helper keeps the old binary as `netscribe.previous`. After the restart it waits up to 60 seconds for `/healthz` to answer with the new version; if that fails it puts the old binary back, restarts, writes `rolled back` to `status.json`, and the service sets `updates.auto` to `off` in the state file `auto-paused` (the config is not rewritten) until a person turns it on again. The panel shows the pause and its reason.
- **Panel.** The Settings page edits both keys and shows the last automatic update and its result. A manual update works as before and ignores the window.
- **Audit.** `auto_update_request`, `auto_update_rollback`.

Acceptance criteria.
1. With `off` nothing is ever requested, and with `patch` a minor bump and a major bump are refused (a table test over version pairs).
2. Outside the window, during a scan, or within 24 hours of the last try, nothing is requested.
3. A release whose checksum does not match is not installed, and nothing is replaced.
4. A new binary that does not answer `/healthz` is replaced by the previous one, the status says `rolled back`, and automatic updates stay paused until a person acts.
5. The request file holds one word and the helper uses nothing else from it.
6. A development build never updates itself.
7. A pre-release or draft is never offered.

### Slice 42 - end to end tests with Playwright

The goal: the three paths a person walks first (sign in, scan, change a setting) are tested in a real browser on every pull request.

Files: `web/e2e/` (tests and a small fixture helper), `web/playwright.config.ts`, `web/package.json` (the dev dependency `@playwright/test`), `cmd/seed/` (a way to start with a known database), `.github/workflows/ci.yml` (a job `e2e`), `Makefile` (`make e2e`).

- **Not in the gate.** A browser is heavy, so `make gate` stays as it is. The CI job `e2e` runs on every pull request, builds the binary, starts it with a temporary config and the `dev` account of `cmd/seed`, installs Chromium with `npx playwright install --with-deps chromium` and runs the tests. The job is a required check once it is stable.
- **Tests.** Sign in with a right and a wrong password, sign out; a scan against the lab network (`deploy/compose.lab.yaml`) that ends with devices in the inventory and a change in the feed; the Settings page (change `scan.interval`, see it apply, reject an invalid value); the unknown devices filter of the overview; the language switch (slice 37) and the width of 390 pixels; the second factor setup once slice 35 is merged.
- **Rules.** No `waitForTimeout`: tests wait on a locator or a response (the same rule as section 10). Each test makes its own data and cleans it. A failure uploads the trace and the screenshots as an artifact.
- **Flaky tests.** A test that fails once and passes on retry is a bug to fix, not to retry: the job runs with `retries: 0`.

Acceptance criteria.
1. `make e2e` passes on a clean checkout with Docker available, and the CI job passes on the pull request.
2. A broken sign in page (the form without a submit button) makes the job fail.
3. No test uses a fixed sleep (a lint rule over `web/e2e`).
4. The artifact holds a trace for a failed test.
5. The job does not need a secret and does not touch a network that is not the lab.

### Slice 43 - large network check

The goal: a network of several hundred devices stays fast, and a limit that does not hold is found now and not by a user.

Files: `cmd/seed/` (`--devices N --links M`), `internal/render/large_test.go`, `internal/store/large_test.go`, `internal/api/large_test.go`, `web/e2e/large.spec.ts`, `web/src/components/TopologyCanvas.tsx`, `web/src/pages/Inventory.tsx`.

- **Data.** The seed makes 500 devices, 800 links, 3000 services and 50 scans of history with a fixed random seed, so the numbers repeat. A second run makes 2000 devices to find the point where it stops being comfortable.
- **Budgets** (measured, then written here; a test fails when a budget is exceeded by a wide margin, not on noise): the topology layout of 500 devices in Go, `GET /api/devices`, `GET /api/topology`, `GET /api/overview`, a scan apply of 500 results, and the four exports. Budgets are generous multiples of the measured values so a slow runner does not fail them, and the tests use a size check (rows, bytes, queries) more than a stopwatch.
- **Queries.** The number of database queries per request does not grow with the number of devices (the rule 4 of section 17, now checked by a counting wrapper).
- **Web.** The inventory pages or virtualizes rows beyond 200, the topology canvas draws only what is in view and keeps pan and zoom responsive at 500 nodes (the e2e test checks that the canvas answers a drag and that the page has no long task over 500 ms), and the bulk bar keeps its 200 device limit with a clear message.
- **Findings.** What the check finds is fixed in this slice when it is small, or written as a numbered open question when it is not.

Acceptance criteria.
1. The seed produces the same database twice for the same arguments.
2. The query count of the list, topology and overview routes is the same at 50 and at 500 devices.
3. The layout, the exports and the scan apply finish inside their budgets at 500 devices, and the response sizes stay under the limits of section 9.5.
4. The inventory with 2000 devices renders its first rows without drawing 2000 rows.
5. The topology of 500 nodes answers a drag in the e2e run and shows no long task over 500 ms.
6. A bulk edit of 201 devices still answers 400 with the existing text.

### Slice 46 - steadier alerts

The goal: one lost packet does not page anybody, and a message says what a person needs to act on.

Files: `internal/store/migrations/0019_missed_scans.sql`, `internal/store/apply.go`, `internal/store/queries/`, `internal/notify/` (`quiet.go`, `flap.go`, `ntfy.go`, `gotify.go`, `format.go`), `internal/config/` (`scan.offlineAfter`, `notify.quietHours`, `notify.maintenance`, `notify.flapCount`), `internal/model/` (event names), `web/src/pages/Settings.tsx`, `web/src/components/NotificationsCard.tsx`, `docs/`.

- **Offline grace.** `scan.offlineAfter` (a number of scans, 1 to 20, default 3). A new column `devices.missed_scans INTEGER NOT NULL DEFAULT 0`: a scan that sees the device sets it to 0, a scan that does not see it adds 1, and the device turns offline (and `device_offline` is written to the change feed and to the notification summary) only when the column reaches `scan.offlineAfter`. A device added by hand never turns offline by itself. A failed scan counts for nobody: when a scan ends in `failed` or `cancelled` no `missed_scans` changes. The migration changes no data. Setting the key to 1 restores the old behaviour.
- **More events.** `notify.events` accepts, besides the existing ones, `device_online`, `tls_expiring` (the change kind that already exists), `address_changed` (a known device whose `ip`, `ip6` or MAC changed, built from the `device_changed` change), `link_down` (the `link_removed` change) and `device_flapping`. An unknown name is refused by the config check.
- **Flapping.** A device that goes offline and online `notify.flapCount` times (default 3, 2 to 20) within one hour sends one message `device_flapping` and then no `device_offline` or `device_online` message until it has been steady for one hour. The change feed still records every change.
- **Quiet hours.** `notify.quietHours` is a local time range `HH:MM-HH:MM` that may cross midnight (empty by default, which means always on). Messages made inside it are kept in memory and sent as one summary of at most 200 lines when the range ends; a restart inside the range drops them, and the change feed still holds them. The summary says how many lines were cut when there are more than 200.
- **Maintenance.** `notify.maintenance` is a list of `{from, to, group}` where `from` and `to` are local dates and times (`2026-12-01T22:00`), and `group` is a group name or empty for the whole network. Changes of the devices of that group inside the window are written to the feed as always but make no message. A window that has ended is ignored, and a config with a window of more than 31 days or with `to` before `from` is refused.
- **Channels.** New types `ntfy` (`url`, `topic`, optional `token`, a secret) and `gotify` (`url`, `token`, a secret). The `webhook` type gets `format`: `json` (the present body, default), `slack`, `discord` or `teams`, each sending one text field in the shape that service expects. All of them go through the same URL checks, timeouts and size limits as the existing webhook (section 9) and the same secret handling.
- **Panel.** The notifications card lists the new events, the Settings page edits `scan.offlineAfter` and `notify.flapCount` (applied at once) and shows quiet hours and maintenance read only with the text "edit these in the config file".

Acceptance criteria.
1. A device missed by one scan stays online and sends nothing; missed by `scan.offlineAfter` scans in a row it turns offline once, and a failed scan between them changes no counter.
2. With `scan.offlineAfter: 1` the behaviour of the earlier releases returns (test over the old cases).
3. Three offline and online changes in an hour give one `device_flapping` message and then silence until an hour of steadiness.
4. Messages made inside quiet hours arrive as one summary after it; a summary of 300 changes has 200 lines and says 100 were cut.
5. A change of a device in a group under maintenance makes no message and still appears in the feed.
6. `ntfy`, `gotify` and the three webhook formats send the documented body (test against an in-process server), and a URL outside the allowed schemes is refused.
7. No secret of a channel appears in a log, an API answer or an error text.

### Slice 47 - self-signed certificate

The goal: an owner who wants https without a reverse proxy gets a working certificate in one step, from the command line, from the setup wizard or from the panel.

Files: `internal/certgen/` (`certgen.go`, `certgen_test.go`), `cmd/netscribe/cert.go` (the command `netscribe cert`), `internal/setup/` (a wizard question, a settings entry), `internal/api/tls.go`, `internal/api/router.go`, `internal/api/routedocs.go`, `cmd/netscribe/main.go` (certificate reload), `internal/health/health.go`, `web/src/components/TlsCard.tsx`, `web/src/pages/Settings.tsx`, `web/src/i18n/`, `docs/installation.md`, `docs/installation.ru.md`.

- **Package `certgen`.** `Generate(Options) (certPEM, keyPEM []byte, err error)` with `Options{Names []string, Days int, Now time.Time}`. The key is ECDSA P-256 from `crypto/rand`; the serial is 128 random bits; `NotBefore` is five minutes before `Now`; `NotAfter` is `Now` plus `Days` (default 365, at most 825, more is refused); the signature is SHA-256. The certificate is a leaf, `BasicConstraints` `CA:false`, key usage `DigitalSignature`, extended key usage `ServerAuth`. It is signed by its own key: no certificate authority is made and no root is installed anywhere.
- **Names.** At most 20 names. A name is a DNS name (letters, digits, hyphens, dots, at most 253 characters, an optional leading `*.`) or an IP address. The first name is the subject common name. With no names given the defaults are the host name, `localhost`, `127.0.0.1`, `::1` and the addresses of the interfaces the panel listens on (all of them when it listens on `0.0.0.0`). Duplicates are removed, and a name that is neither a DNS name nor an IP is refused with `name is not a host name or an address`.
- **Command.** `netscribe cert generate [--name NAME]... [--days N] [--dir DIR] [--force] [--set]` writes `tls.crt` (0644) and `tls.key` (0600) into `DIR` (default `/etc/netscribe/tls`, created with 0750). It refuses to overwrite either file without `--force` and, with `--force`, first renames the old files to `tls.crt.previous` and `tls.key.previous`. It writes through a temporary file and a rename, checks the modes after writing and refuses a directory that other users can write to. It prints the names, the dates, the SHA-256 fingerprint and the two config lines; with `--set` it also writes `tls.certFile` and `tls.keyFile` into the config by the same writer as `netscribe config set`. `netscribe cert show` prints the subject, the names, the dates and the fingerprint of the configured certificate, and says whether it is self-signed. `netscribe cert renew` makes a new one for the same names and the same number of days, and a running service picks it up without a restart.
- **Reload.** The server gives `tls.Config.GetCertificate` a function that reads the two files again when their modification time changes (at most one check per 30 seconds, and a failed read keeps the certificate in use). Turning https on for the first time still needs a restart, because the listener changes from http to https; a renewal does not.
- **Wizard.** The setup wizard of slice 22 asks "Serve https with a self-signed certificate?" when no reverse proxy is chosen (default no). The answer runs the same code as the command and writes the config.
- **Routes.** `GET /api/tls` (`system:manage`, also for tokens that may read) returns `{enabled, selfSigned, subject, names, notBefore, notAfter, fingerprint}` and never a key or a path. `POST /api/tls/self-signed` (`system:manage`, not for tokens) takes `{names, days, replace}` and the password of the caller in `X-Confirm-Password` as the backup route does; it makes the files as above in the `tls` directory next to the config, sets the two config keys, and answers `{subject, names, notAfter, fingerprint, needRestart}`. When a certificate is configured already it answers 409 unless `replace` is true. The private key never leaves the host: no route returns it, and it is not part of an export, a log or an audit detail. Audit: `tls_generate`, with the names and the fingerprint.
- **Panel.** The Settings page gets a TLS card: the state (off, or the subject, names, dates and fingerprint and the words "self-signed" or "from a file"), the field for names (filled with the host name and the address the page was opened on) and for days, a Generate button that asks for the password, and, when the answer says `needRestart`, a Restart now button that uses the helper of slice 24 (without a helper, the card shows `sudo systemctl restart netscribe`). The card also tells that a browser will warn about a self-signed certificate until the person trusts it, and shows the fingerprint to compare.
- **Health.** The existing check `tls.cert` stays; its OK text adds "self-signed" when the certificate is.
- **Security.** Nothing of section 9 is weakened: the cookies get the `Secure` flag and the headers (HSTS among them) follow the same rule as for any configured certificate, TLS 1.2 is still the minimum, and the key file is never written with a mode wider than 0600.

Acceptance criteria.
1. `Generate` makes a certificate that `crypto/x509` verifies against itself for each given name and each IP, with the right dates, `CA:false` and `ServerAuth` (table test), and refuses 826 days, 21 names and `bad_name!`.
2. `netscribe cert generate` writes the files with the modes 0644 and 0600, refuses to overwrite them without `--force`, keeps `.previous` copies with it, and refuses a world-writable directory.
3. A running service serves the new certificate after `netscribe cert renew` with no restart (test with a listener and two handshakes).
4. `POST /api/tls/self-signed` needs `system:manage` and a session, answers 403 to a token, 400 to a wrong password, 409 when a certificate is set and `replace` is false, and writes the config keys on success; the answer holds no key material (test over the whole body).
5. The private key does not appear in the audit log, the logs or any API answer (a test greps them for the PEM header).
6. The TLS card shows the fingerprint, asks for the password, and shows Restart now only when `needRestart` is true.
7. The wizard question writes working files and config, and a test never touches `/etc`.

### Slice 48 - a wider table of risky services

The goal: the list of risky services covers what a small network really runs, and each note says why it matters.

Files: `internal/model/risk.go`, `internal/model/risk_test.go`, `internal/api/` (the `risk` field), `internal/notify/`, `web/src/components/RiskBadge.tsx`, `web/src/components/DevicePanel.tsx`, `web/src/i18n/`, `docs/`.

- **Rule.** `Risk` gains `code` (a stable lower case id such as `telnet`) and `why` (one sentence, at most 120 characters, saying what an attacker gains). The table stays fixed in code on purpose (the reason in the comment of `risk.go` stays). `RateService` takes the service row and returns the most severe matching risk, at most one per service.
- **New port rules.** High: Docker API without TLS (tcp 2375), Redis (tcp 6379), MongoDB (tcp 27017), Elasticsearch (tcp 9200), Memcached (tcp and udp 11211). Medium: MySQL (3306), PostgreSQL (5432), Microsoft SQL Server (1433), CouchDB (5984), NFS (2049), rpcbind (111), rsync (873), MQTT without TLS (1883), and the Windows RPC endpoint mapper (135). The seven rules of before keep their ports, severities and `message` text.
- **Rules from what the scan already read.** Medium: the certificate of a TLS service is expired (`tls_not_after` is in the past); the SSH banner starts with `SSH-1.` (protocol 1). No new data is collected for these.
- **No guessing of credentials.** Netscribe never tries a user name or a password on a device, in this slice or any other (section 1 stays: read only). A check of default credentials is therefore out of scope, and the docs say so.
- **API.** `risk` is `{severity, message, code, why}`. The panel shows the Russian text from the dictionary under the key `risk.<code>` and `riskWhy.<code>`, so the server sentence is only the fallback.
- **Metrics and notices.** The names of the Prometheus metrics do not change; the count `risky_services` counts the new rules too. A `risky_service` message names the code.

Acceptance criteria.
1. A table test over every rule: the code is unique, the severity is `high` or `medium`, the message and the why are at most 120 characters, and both dictionaries have `risk.<code>` and `riskWhy.<code>`.
2. Each new rule has a test that hits and one that misses (the wrong protocol, the wrong port, a certificate that is still valid).
3. The seven old rules answer exactly as before.
4. A service with two matching rules shows the more severe one only.
5. No code path writes to a device to rate it.

### Slice 49 - device details and merging

The goal: the inventory holds who owns a device and where it is, and two records of one machine can become one.

Files: `internal/store/migrations/0020_device_details.sql`, `internal/store/queries/`, `internal/store/devices.go`, `internal/store/merge.go`, `internal/model/`, `internal/api/devices.go`, `internal/api/merge.go`, `internal/render/` (the fields in the Markdown, HTML and draw.io exports), `web/src/components/DeviceForm.tsx`, `web/src/components/DevicePanel.tsx`, `web/src/pages/Inventory.tsx`, `web/src/components/MergeDialog.tsx`.

- **Columns.** `devices.owner` (at most 100 characters), `devices.location` (at most 100), `devices.serial` (at most 64) and `devices.warranty_until` (a date `YYYY-MM-DD` or empty), all `TEXT NOT NULL DEFAULT ''`, cleaned like the other text a person types (control characters removed, trimmed). A scan never writes them.
- **Tags.** A table `device_tags(device_id, tag, PRIMARY KEY (device_id, tag))`, at most 12 tags per device, a tag is 1 to 30 characters of `a-z`, `0-9`, space, `_` and `-`, saved in lower case. The inventory filters by tag (`tag=` in the query string, saved filters of slice 30 keep it) and the bulk edit of slice 29 gets `addTags` and `removeTags`.
- **Fields of your own.** A table `device_fields(device_id, name, value, PRIMARY KEY (device_id, name))`, at most 10 per device, a name of at most 30 characters and a value of at most 200. They are shown in the panel in the order they were made.
- **Search and import.** `q` also looks in owner, location, serial, tags and the values of the fields. The CSV import accepts the columns `owner`, `location`, `serial`, `warranty` and `tags` (separated by `;`); the check of the import (slice 29) judges them like the form does. The exports print them.
- **Merge.** `POST /api/devices/{id}/merge` with `{intoId}` (`devices:write`; the device `id` is the one that disappears). In one transaction: the services, interfaces, links, containers, history, tags and fields move to the target (a duplicate of a service on the same port keeps the target's row), empty fields of the target are filled from the source, the group is taken only when the target has none, `first_seen` becomes the older of the two, and every MAC and address of the source is written to a new table `device_aliases(value, device_id)`. From then on the lookup of `ApplyResult` that finds a device by MAC or address also consults `device_aliases`, so the next scan updates the target and does not create the source again. Merging a device into itself, into a missing device or into a container host row is refused. There is no undo; the dialog lists what moves before the person confirms. Audit: `device_merge` with both ids. The `updated_at` version check of slice 5 applies to both devices.

Acceptance criteria.
1. The new fields are saved, shown, searched, exported and imported, and a value over its limit is refused with the existing error style.
2. A scan never changes owner, location, serial, warranty, tags or fields.
3. After a merge the source row is gone, its services and links belong to the target, and a scan that sees the source's MAC updates the target (test over `ApplyResult` twice).
4. A merge that fails half way leaves both devices as they were.
5. Merging a device into itself answers 400, into a missing one 404, with a stale version 409.
6. Tags and fields do not change the count of database queries per request with the number of devices (the rule of slice 43).

### Slice 50 - scan control and schedules

The goal: a person can stop a scan, run a light check often and a heavy one at night, and fix a link without drawing it again.

Files: `internal/scanner/`, `internal/api/scans.go`, `internal/api/links.go`, `internal/config/` (`scan.quickInterval`, `scan.schedules`), `internal/store/migrations/0021_scan_mode.sql`, `internal/model/`, `web/src/pages/Overview.tsx`, `web/src/components/LinkBar.tsx`, `web/src/pages/Settings.tsx`.

- **Cancel.** `POST /api/scans/{id}/cancel` (`scans:run`): ends the running scan through its context. The scan row gets the status `cancelled`, nothing it found is applied, and no `missed_scans` of slice 46 changes. A scan that is not running answers 409. Audit: `scan_cancel`. The Overview page shows a Cancel button while a scan runs.
- **Quick scans.** `POST /api/scans` takes `{mode}`, `full` (default) or `quick`. A quick scan does only the discovery that finds who is present (ARP and the neighbour table, and the ICMP probe of routed targets): no port scan, no SNMP, no SSH, no Nmap, no HTTP, mDNS, SSDP or TLS reading. It updates presence and `last_seen` and writes `device_added`, `device_online` and `device_offline` changes, and counts for `scan.offlineAfter`. The column `scans.mode TEXT NOT NULL DEFAULT 'full'` (migration 0021) records it. `scan.quickInterval` (a duration, default 0 which means off, at least 1m) schedules quick scans between full ones; a quick scan never starts while another scan runs.
- **Schedules.** `scan.schedules` is a list of `{name, targets, interval, when}`: `targets` is a subset of `scan.targets` (the config check says `schedule target is not a scan target`), `interval` is a duration of at least 1m, `when` is an optional local range `HH:MM-HH:MM` inside which a scan of that schedule may start. Every schedule runs its own full scan over its own targets; with no schedules the single global interval works as before. Only one scan runs at a time, a due schedule waits for the running one. The panel shows the schedules read only.
- **Links.** `PATCH /api/links/{id}` (`devices:write`) changes `aPort`, `bPort` and the label of a link drawn by hand; the two devices cannot change. A link found by a scan answers 409 with the existing text `the link was found by a scan, not drawn by hand`.

Acceptance criteria.
1. Cancelling a running scan ends it within five seconds with the status `cancelled`, applies nothing and leaves every presence counter as it was; cancelling a finished scan answers 409.
2. A quick scan on the lab network makes no connection to a TCP port (test with a counting dialer) and still marks presence.
3. A schedule whose target is not in `scan.targets` fails the config check; two schedules never run at the same time.
4. `when` keeps a heavy scan out of the day (test with a fake clock).
5. A link found by a scan cannot be edited, a link drawn by hand can, and the devices of it cannot be changed.

### Slice 51 - inventory export and comparing scans

The goal: the inventory can leave Netscribe as data, and a person can ask what changed between two scans.

Files: `internal/render/csv.go`, `internal/render/json.go`, `internal/api/export.go`, `internal/api/diff.go`, `internal/store/changes.go`, `internal/store/queries/`, `internal/render/diff.go`, `web/src/pages/Changes.tsx`, `web/src/components/ExportMenu.tsx`.

- **Formats.** `GET /api/export/{format}` accepts `csv` and `json` besides the four it has. CSV: one row per device, with the columns `id, label, ip, ip6, mac, hostname, kind, group, trusted, online, firstSeen, lastSeen, owner, location, serial, warrantyUntil, tags, notes, ports`; `ports` is a list such as `22/tcp;80/tcp`. With `?columns=import` it writes only the columns the import of slice 29 accepts, so the file can be imported again. JSON: `{generatedAt, devices, links, services, containers}` with the same fields as the API. The same limits of section 9.5 as for the other exports hold.
- **Spreadsheet safety.** A CSV cell that starts with `=`, `+`, `-`, `@`, a tab or a carriage return gets a leading apostrophe, because the hostname and the notes can come from the network.
- **Secrets.** No export holds a secret, a token, a hash or a config value.
- **Comparing.** `GET /api/scans/{from}/diff/{to}` (`topology:read`, `from` older than `to`) returns the changes of the scans after `from` up to and including `to`, in order, with the counts per kind, at most 1000 changes (`truncated: true` beyond that). `GET /api/export/diff?from=&to=&format=md` returns the same as a Markdown document (only `md` is allowed for the diff). The Changes page gets a "Compare scans" area with two selects.

Acceptance criteria.
1. The CSV of a seeded network opens in the import check of slice 29 with `?columns=import` and gives back the same devices.
2. A hostname `=cmd|' /C calc'!A0` is exported with a leading apostrophe (test).
3. The JSON export holds no field that the API hides, and the four old formats are unchanged.
4. A diff of scans 3 and 7 lists exactly the changes recorded by scans 4 to 7; `from` equal to or after `to` answers 400; a missing scan 404.
5. The 500 device export of the budget of slice 43 passes for CSV and JSON.

### Slice 52 - uptime and trends

The goal: the panel shows how steady a device and the whole network are over time, not only now.

Files: `internal/store/migrations/0022_trends.sql`, `internal/store/uptime.go`, `internal/store/queries/`, `internal/api/trends.go`, `internal/config/` (`history.keepTrendDays`), `internal/collector/` (interface counters), `web/src/components/UptimeStrip.tsx`, `web/src/components/TrendChart.tsx`, `web/src/pages/Overview.tsx`, `web/src/components/HistoryTab.tsx`, `web/src/components/InterfacesTable.tsx`.

- **Uptime.** A table `device_uptime(device_id, day, seen, scans, PRIMARY KEY (device_id, day))`, one row per device and local day. Every applied scan (full or quick) adds 1 to `scans` for each device that is not added by hand, and 1 to `seen` for each that the scan saw; a failed or cancelled scan adds nothing. The percentage over 7, 30 or 90 days is the sum of `seen` over the sum of `scans`. Rows older than `history.keepTrendDays` (default 400, 30 to 3650) are pruned with the audit log.
- **The network over time.** A table `network_daily(day PRIMARY KEY, devices, online, services, risky)` holds the numbers of the last applied scan of the day.
- **Routes.** `GET /api/devices/{id}/uptime?days=30` (`topology:read`) returns `{percent, days: [{day, seen, scans}]}`; `GET /api/trends?days=90` returns the rows of `network_daily`. `days` is 1 to 400.
- **Panel.** The History tab of a device shows a strip of one cell per day coloured by the share seen, with the percentage; the Overview page shows a chart of devices, online and risky services per day, drawn as inline SVG with the chart components of the panel, no new library.
- **Interface rates.** For a device read over SNMP the interface rows keep the last two samples of `ifHCInOctets` and `ifHCOutOctets` (`in_octets`, `out_octets`, `sampled_at` and the same with `prev_`); the panel shows the rate between them in bits per second. A counter that went backwards (a reset, or a 32-bit wrap when only 32-bit counters exist) shows no rate for that scan. No history of rates is kept and no metric is added.

Acceptance criteria.
1. A device seen in 3 of 4 scans of a day has 75 percent for that day; a failed scan changes nothing; a device added by hand has no row.
2. Rows older than `history.keepTrendDays` are pruned and newer ones are not.
3. The two routes answer 400 for `days` outside 1 to 400 and are limited to what the caller may read.
4. The query count of both routes is the same at 50 and at 500 devices.
5. The rate of an interface is right for a counter that wrapped once and absent for one that was reset.
6. The charts work at 390 pixels and have text alternatives.

### Slice 53 - SNMP version 3

The goal: a network that cannot send a community in clear text can still be read.

Files: `internal/config/snmp.go`, `internal/collector/snmp.go`, `internal/collector/snmp_v3.go`, `internal/store/migrations/0023_snmp_cred.sql`, `internal/health/health.go`, `internal/setup/` (the console and the settings), `netscribe.example.yaml`, `docs/`.

- **Config.** `snmp.v3` is a list of `{name, user, level, authProto, authPass, privProto, privPass, context}`. `level` is `authNoPriv` or `authPriv`; `noAuthNoPriv` is refused by the config check (`snmp v3 needs authentication`). `authProto` is `SHA`, `SHA256`, `SHA384` or `SHA512`; MD5 is refused. `privProto` is `AES`, `AES192` or `AES256`; DES is refused. Passphrases are secrets (`config.Secret`), at least 8 characters, never logged, never in an API answer or an export, and they are written to the file with mode 0600 as all secrets are. `name` is unique and is what the rest of the program shows.
- **Order.** For a device the collector tries, in order, the credential that worked last time, the v3 users, then the v2c communities. The name of the credential that worked is kept in `devices.snmp_cred` (a name only, never a secret); a device that stops answering to it is tried from the start next scan.
- **Collectors.** Every SNMP collector of slices 7 and 18 runs over v3 unchanged: same OIDs, same limits, same sanitising, same read only rule (only GET and GETNEXT or GETBULK). The engine id is discovered by the library.
- **Health.** A new check `snmp.version` warns when communities are set and no v3 user is, with the text `SNMP v2c sends the community in clear text` and the fix `Add a user under snmp.v3.`; it is OK when v3 users exist, and says nothing when SNMP is not configured.
- **Panel and console.** The Settings page lists the v3 users by name and level, read only; the console (`netscribe config`) asks for the fields and never prints a passphrase.

Acceptance criteria.
1. The config check refuses `noAuthNoPriv`, MD5, DES, a passphrase of 7 characters and a duplicate name, each with its own text.
2. No passphrase appears in a log, an API answer, an export, a backup listing or an error (test over the log and the answers).
3. Against the lab agent (tag `lab`, a net-snmp with a v3 user) the device is read over v3 and `devices.snmp_cred` holds the name.
4. A device that answers neither v3 nor v2c ends as before (no SNMP data, no failure of the scan).
5. The credential order is tested with a fake querier: last good, then v3, then v2c.
6. The `snmp.version` check follows the three cases above.

### Slice 54 - CDP neighbours

The goal: Cisco networks that speak CDP and not LLDP get their links too.

Files: `internal/collector/cdp.go`, `internal/collector/cdp_test.go`, `internal/collector/snmp.go`, `internal/store/apply.go`, `internal/model/`.

- **Source.** The collector reads `cdpCacheTable` (`1.3.6.1.4.1.9.9.23.1.2.1.1`) of a device that has an SNMP session: the neighbour device id (column 6), the neighbour port (column 7), the address (column 4), the platform (column 8) and the local interface index. Only read requests are sent, as for LLDP.
- **Limits and cleaning.** At most 500 neighbours per device, every string at most 255 characters, control characters removed, an address that is not an IP ignored. The data is untrusted and goes through the same normalising as LLDP (section 9.6).
- **Links.** A CDP neighbour becomes a link the same way an LLDP neighbour does. When both protocols see the same pair of devices and ports it is one link whose `source` says both (`lldp,cdp`); the link keys and the change feed do not duplicate it.
- **Unknown neighbours.** A neighbour with an address that is in a scan target becomes a device and a link, as for LLDP; one that is not stays a link note only, never a new device outside the targets.

Acceptance criteria.
1. A recorded `cdpCacheTable` walk gives the expected neighbours and links (test with a canned walk).
2. A device that answers both LLDP and CDP gives one link, with both sources.
3. A walk of 600 rows keeps 500; a 400 character name is cut at 255.
4. A neighbour outside the scan targets creates no device.
5. A device with no CDP answer changes nothing and is not an error.

### Slice 55 - forgetting old devices

The goal: a network that changes does not fill the inventory with machines that are long gone.

Files: `internal/config/` (`history.forgetAfterDays`), `internal/store/prune.go`, `internal/store/queries/`, `internal/model/` (the change kind `device_forgotten`), `cmd/netscribe/devices.go`, `internal/api/devices.go` (`stale`), `web/src/pages/Inventory.tsx`, `web/src/pages/Settings.tsx`.

- **Setting.** `history.forgetAfterDays` (a number, 0 turns it off, otherwise 7 to 3650, default 0). It applies to a running service.
- **Rule.** In the daily prune a device is deleted when it is offline, its `last_seen` is older than the number of days, it was not added by hand, it is not trusted, and it is not the end of a link drawn by hand. Its services, interfaces, tags, fields, history and links go with it (the foreign keys already cascade).
- **Record.** Each forgotten device writes the change `device_forgotten` (summary `Device NAME was forgotten after N days offline`), and the prune writes one audit entry `devices_forget` with the count. The notification event list does not get it.
- **Look before.** `GET /api/devices?stale=30` lists devices offline for more than 30 days, and the Inventory page has a filter "Not seen for" with 7, 30, 90 and 365 days. `netscribe devices forget --days N --dry-run` prints what would go; without `--dry-run` it deletes after a yes/no question.

Acceptance criteria.
1. With the key at 0 nothing is deleted whatever the age.
2. A device offline for N+1 days is forgotten; at N days, a trusted one, a manual one and one that is the end of a manual link are not.
3. The change `device_forgotten` and the audit entry are written once per device and once per prune.
4. `--dry-run` deletes nothing and prints the same list the deleting run would delete.
5. The prune stays one transaction per batch of 200 and the query count does not grow with the devices.

### Slice 56 - encrypted secrets and backups

The goal: a stolen config file or backup does not hand over the passwords and tokens in it.

Files: `internal/config/secret.go`, `internal/config/crypt.go`, `internal/setup/`, `cmd/netscribe/config.go`, `internal/store/backup.go`, `internal/api/backup.go`, `internal/backupcrypt/` (`stream.go`), `web/src/components/BackupCard.tsx`, `docs/`.

- **Master key.** A file `master.key` (32 random bytes from `crypto/rand`, mode 0600, owned by the service user) next to the config, made by the setup or by `netscribe config encrypt`. It is never part of a backup, a log, an API answer or an export.
- **Secrets in the config.** A secret value may be `enc:v1:` followed by base64 of a 24 byte nonce and the XChaCha20-Poly1305 sealed value (`golang.org/x/crypto/chacha20poly1305`, already a dependency of the module). `config.Secret` decrypts at load; a plaintext secret still loads, as before. `netscribe config encrypt` rewrites every plaintext secret as `enc:v1:` (after making `master.key` if there is none) and keeps a `.bak` of the old file with mode 0600; `netscribe config set` of a secret writes the encrypted form when a key exists. A value that cannot be decrypted fails the config check with `a secret cannot be decrypted: check master.key` and never starts the service with an empty secret.
- **Database.** The SQLite file is not encrypted (no SQLCipher, because the build has no cgo); the docs say so and name disk encryption as the answer for the whole file.
- **Encrypted backups.** `GET /api/backup?encrypt=1` with the passphrase in the header `X-Backup-Passphrase` (UTF-8, base64) makes a file with the magic `NSBK1`, a 16 byte salt, the Argon2id parameters, and the archive sealed as a stream of 64 KiB frames of XChaCha20-Poly1305 with a counter in each nonce, so a cut or reordered file fails. Passphrase of at least 12 characters. `POST /api/backup/restore` recognises the magic, asks for the same header and restores; a wrong passphrase or a damaged file answers 400 `the backup cannot be opened` with no more detail. A backup made without `encrypt` still works, and the card says it holds secrets in clear when the config holds any. The helper that restores (slice 31) receives the decrypted archive from the service through the same file it uses now, never the passphrase.
- **Restore on another host.** A backup made while secrets are encrypted holds them encrypted and does not hold `master.key`; restoring it on another host needs the key file copied by the owner, and the restore says so when a secret cannot be decrypted.

Acceptance criteria.
1. `config encrypt` makes no plaintext secret remain in the file, keeps a `.bak` with mode 0600 and the service still starts and reads the same values.
2. A wrong or missing `master.key` stops the config check; nothing is ever started with an empty secret.
3. An encrypted backup restores with the right passphrase and refuses a wrong one, a truncated file, a file with two frames swapped and a file with one flipped byte.
4. A passphrase of 11 characters is refused; the passphrase and the master key appear in no log or answer.
5. A backup of an install with encrypted secrets holds no `master.key`.
6. The unencrypted backup keeps working as in slice 31.

### Slice 57 - release: image, SBOM and signatures

The goal: a person can check where a download came from and what is in it, and the Docker image looks after itself.

Files: `.goreleaser.yaml`, `.github/workflows/release.yml`, `deploy/Dockerfile`, `deploy/Dockerfile.pdf`, `deploy/compose.yaml`, `cmd/netscribe/healthcheck.go`, `docs/installation.md`, `docs/installation.ru.md`, `SECURITY.md`.

- **SBOM.** The release makes a CycloneDX JSON SBOM for every archive and for the image, with a tool pinned by the SHA of its action, and attaches them to the release.
- **Signatures.** `checksums.txt` and the image are signed with cosign keyless (the OIDC identity of the release workflow), the signature and the certificate bundle are attached next to the file. `docs/installation.md` shows `cosign verify-blob` and `cosign verify` with the exact identity and issuer to expect. The updater of the program keeps checking the SHA-256 from `checksums.txt` as before; checking the cosign signature inside the program is not part of this slice and is written as an open question.
- **Image.** The release pushes a multi-arch image (`linux/amd64`, `linux/arm64`) to `ghcr.io/flexebat/netscribe` with the tags `X.Y.Z`, `X.Y` and `latest` (never `latest` for a pre-release), with build provenance. `deploy/compose.yaml` uses it by default and keeps the build as an option.
- **Health check.** A command `netscribe healthcheck [--addr ADDR]` asks `/healthz` of the address (default the configured `listen`, `https` when TLS is on, certificate not verified because it talks to itself) and exits 0 on `ok` and 1 otherwise, in two seconds at most. The `Dockerfile` and `compose.yaml` get a `HEALTHCHECK` that runs it, because the image has no curl.
- **Image with Chromium.** `deploy/Dockerfile.pdf` builds a second image tag `X.Y.Z-pdf` on a Debian slim base with Chromium installed, so the PDF export works in a container; the plain image stays small. `export.noSandbox` guidance for containers goes into the docs.
- **Security contact.** `SECURITY.md` names a private way to report: the GitHub private vulnerability report link, and the supported versions.

Acceptance criteria.
1. A release run attaches an SBOM per archive and for the image, and signatures that `cosign verify-blob` accepts with the documented identity.
2. The image runs as a non-root user, and `docker inspect` shows the health status turn `healthy` and then `unhealthy` when the service stops.
3. `netscribe healthcheck` exits 1 against a closed port within two seconds and 0 against `/healthz`.
4. The `-pdf` image makes a PDF through `GET /api/export/pdf` (checked in CI with the lab).
5. No action or tool of the workflow is used by a floating tag: every one is pinned by SHA.

### Slice 58 - access by group

The goal: a person can see and change only the part of the network that is theirs.

Files: `internal/store/migrations/0024_user_groups.sql`, `internal/auth/scope.go`, `internal/store/` (every read and write that lists devices), `internal/api/` (the scope from the principal), `internal/api/events.go`, `internal/render/`, `web/src/pages/Users.tsx`, `web/src/components/UserDialog.tsx`.

- **Scope.** A table `user_groups(user_id, group_id)`. A user with no row sees the whole network, as today, and an administrator is never limited. A user with rows is limited to the devices of those groups. The scope is part of the principal, built from the session or the token (a token cannot be wider than its owner).
- **Where it applies.** The store takes a `Scope` in every method that reads or changes devices, services, interfaces, links, containers, history, changes, saved filters' results, the overview counts, the topology, the exports, the search and the event stream; the API never filters after the fact and handlers never compare roles (the rule of section 3 stays). A link is shown only when both of its devices are in scope. A device in no group is visible only to unlimited users.
- **Writes.** A limited user cannot edit, delete, merge or import a device outside the scope; the answer is 404, not 403, so it does not say that the device exists. New devices made by a limited user must be put in one of their groups.
- **Scans.** Running, cancelling and scheduling a scan is global, so a limited user does not get `scans:run`, and the change feed shows them only the changes of their devices.
- **Events.** The event stream sends a limited user only events about devices in scope.
- **Metrics.** `/metrics` counts the whole network and stays for unlimited tokens only.
- **Panel.** The Users page lets an administrator choose groups for an operator or a viewer; the header shows "Limited to: group names" for a limited user.

Acceptance criteria.
1. A matrix test runs every list and read route and every export as a limited user and sees only the devices of the groups; a count of the devices in the answers equals the count in scope.
2. A write to a device outside the scope answers 404 and changes nothing, for edit, delete, merge, wake, identify and bulk edit alike.
3. A link with one end out of scope is absent from the topology, the exports and the change feed.
4. The event stream of a limited user carries no event about a device outside the scope.
5. A token of a limited user is limited the same way; a token cannot be made wider than its owner.
6. Removing a group removes it from the scope of every user, and a user left with no rows becomes unlimited only after an explicit choice of the administrator (the dialog says so; by default the user is blocked from seeing anything until a group is chosen).

### Slice 59 - sign in with LDAP

The goal: an office with a directory signs in with it, with no copy of the passwords in Netscribe.

Files: `internal/config/ldap.go`, `internal/auth/ldap.go`, `internal/auth/ldaptest/` (an in-process directory for tests), `internal/api/auth.go`, `internal/store/identities.go`, `web/src/pages/Login.tsx`, `docs/ldap.md`, `docs/ldap.ru.md`, `go.mod`.

- **Dependency.** One library, `github.com/go-ldap/ldap/v3`, added to `go.mod` with this slice; `govulncheck` in the gate covers it. Nothing else new.
- **Config `auth.ldap`.** `url` (`ldaps://` or `ldap://` with `startTLS: true`; a plain `ldap://` without it is refused), `bindDN` and `bindPassword` (a secret) of a read only search account, `userBase`, `userFilter` (for example `(uid={user})`; the user name is escaped by the library's filter escaping and may not contain a NUL), `nameAttr`, `groupAttr` (default `memberOf`), `roleMap` (group DN to role), `defaultRole` (`viewer` or `operator`, never `admin`), `timeout` (default 5s, 1 to 30). The certificate of the server is always verified, with `caFile` as the only way to trust a private authority; there is no switch to skip the check.
- **Flow.** The sign in form sends the name and password as for a local account. A local account with that name wins and is checked as before; otherwise the service binds as the search account, finds the one entry that matches `userFilter` (zero or more than one is a refusal), and binds as that entry with the given password. An empty password is refused before any network call. The roles come from `roleMap` over the groups of the entry, the highest role wins, and with no match `defaultRole` applies.
- **Accounts.** The first successful sign in creates an account keyed by `(url, DN)` in the `identities` table of slice 36, the same way OIDC does; no password is stored. The name and role are refreshed at each sign in. A person who is gone from the directory cannot sign in (the bind fails), and an administrator can still disable the account.
- **Second factor.** An LDAP account does not use the second factor of slice 35, because the directory is the authority (the docs say so); the failed-login lockout and the rate limit of section 9 apply to LDAP attempts as to any other.
- **Audit.** `ldap_login`, `ldap_login_failed` (with the reason class only: `directory`, `no user`, `bad password`, `many users`), and the existing `user_create`.

Acceptance criteria.
1. Against the in-process directory: a right password signs in and creates the account once; a wrong one, an empty one, an unknown user and a filter that matches two entries are refused with the same public message.
2. A user name with `*`, `(`, `)` or a NUL cannot change the search filter (test with injection strings).
3. `ldap://` without `startTLS`, a role of `admin` as default and a missing `userBase` fail the config check; a certificate that does not verify refuses the connection.
4. The roles follow `roleMap` and the highest wins; a person removed from a mapped group loses the role at the next sign in.
5. No bind password, user password or entry attribute beyond the mapped ones appears in a log or an answer.
6. A local administrator can still sign in when the directory is down.

### Slice 60 - remote scan agents

The goal: a network that has several segments or sites is scanned from inside each one and documented in one place.

Files: `cmd/netscribe/agent.go`, `internal/agent/` (`agent.go`, `client.go`), `internal/api/agent.go`, `internal/store/migrations/0025_agents.sql`, `internal/store/agents.go`, `internal/model/`, `internal/auth/` (the scope `agent`), `internal/health/health.go`, `web/src/pages/Agents.tsx`, `docs/agents.md`, `docs/agents.ru.md`.

- **Idea.** The same binary runs as `netscribe agent --server URL --token-file FILE` on a host in another segment. It asks the server what to scan, scans with the same collectors, and sends the result back. It has no database and no panel, and it never listens on a port.
- **Agents.** A table `agents(id, name UNIQUE, token_id, targets, interval, enabled, last_seen, version)`. `targets` and `interval` live on the server and are fetched by the agent, so an owner changes them in the panel. The credentials the collectors need (SNMP communities and users, SSH keys) stay in the agent's own config file and are never sent by the server.
- **Token and routes.** A new token scope `agent` can call only `GET /api/agent/config` and `POST /api/agent/results` (new permission `agent:push`, never given to a session or to a `read` or `write` token). Creating an agent shows its token once, as the Tokens page does. The agent talks only over https; it refuses an `http://` server except for `localhost`, and verifies the certificate (a private authority through `--ca-file`; a self-signed certificate of slice 47 is trusted by its fingerprint with `--pin SHA256`).
- **Applying a result.** `POST /api/agent/results` takes the same `Result` the local scanner produces, at most 8 MiB. The server checks every device address against the agent's `targets` and against the private-range rule of section 9, drops anything outside them, and applies the rest through `ApplyResult` with the agent's name as the source of the scan. A scan row records `agent_id`. Devices belong to the network, not to an agent; a device seen by two agents is one device.
- **Presence.** `scan.offlineAfter` counts the scans of the agent that is responsible for the device's address. When an agent has not reported for three of its intervals its devices are not counted as missed (no false offline wave), a health check `agent.stale` warns with the agent's name, and the Agents page marks it.
- **Panel.** An Agents page (`system:manage`): the list with last seen, version, number of devices and state; create (name, targets, interval, token shown once); disable; delete (the devices stay).
- **Limits.** At most 50 agents; an agent may send at most one result per interval and a second one within it answers 429.

Acceptance criteria.
1. An in-process agent against a test server sends a result that creates devices, links and a scan row with the agent's name, and a second identical result changes nothing.
2. A device outside the agent's targets, or outside private ranges, is dropped and counted; a result over 8 MiB answers 413.
3. An agent token cannot call any other route, and no other token or session can call the two agent routes (test over the route table).
4. The agent refuses `http://` for a host that is not `localhost`, and refuses a certificate that does not verify or does not match `--pin`.
5. With an agent silent for three intervals its devices do not turn offline and `agent.stale` warns; when it reports again nothing was lost.
6. A secret of the agent's config never reaches the server (test over the request body).
7. The query count of the agent routes does not grow with the number of devices.

---

## 17. Review after each slice

A separate pass, after the slice is ready and the gate is green. The task of the pass is to look for problems, not to praise what was written.

Checklist:

1. SQL only in `internal/store/migrations` and `internal/store/queries`. There are no SQL strings in other packages.
2. `collector` does not import `store`, `render` does not import `collector` and `api`, components do not call `fetch`.
3. The names of tables, fields, types and routes match sections 4, 5 and 7.
4. There are no database queries in a loop. A list and the related data come in one query or one transaction.
5. Every goroutine ends on `ctx`. There are no goroutines without an exit and no writes to a closed channel.
6. Errors are returned or logged, and none is ignored silently (`_ =` without a reason in a comment).
7. Secrets do not get into logs, API answers, exports and error messages.
8. Network code respects the security boundaries of sections 1 and 9.6: private ranges, read-only mode, fixed SSH commands.
9. Tests check the acceptance criteria and do not repeat the implementation. For every criterion with a refusal there is a test of the refusal.
10. The components of section 6 are used, and there are no self-made buttons and fields in pages.
11. There is no dead code: unused exports, SQL queries, components, styles.
12. No files and abstractions beyond section 3 appeared.
13. Every new route is declared in the route table with a permission, there is no direct registration, and there are tests for 401 and 403.
14. Data from the network (hostname, `sysDescr`, container names) is normalized when written and escaped when shown, and `dangerouslySetInnerHTML` is not used.
15. The parameters of section 9 (cookies, headers, limits, timeouts, session and token lifetimes) are not weakened.

The findings are fixed in the same pass, then the gate is run again.

---

## 18. Open questions (delete after finalization)

1. ~~Project name~~ Closed: Netscribe.
2. ~~Interface language~~ Closed: Russian and English through i18n (slice 37, amendment 74).
   Old text: **Interface language.** In the draft the interface is in English without i18n. An alternative: Russian and English at once through i18n.
3. **Topology layout.** In the draft there is one deterministic layered layout in Go, used by the panel and all exports. An alternative: `elkjs` in the interface for a nice auto-layout on a button, and then the coordinates are saved in the database and the exports take them from there.
4. **PDF.** In the draft through `chromedp` and an external Chrome. An alternative: only print styles in the HTML, with no dependency on a browser. If Chrome is needed in the Docker image, the image becomes noticeably larger, and a separate tag is possible.
5. **License.** MIT, Apache-2.0 or AGPL. It affects the repository and the README.
6. **SNMP v3.** Taken by slice 53.
   Old text: **SNMP v3.** In the draft only v2c, and the community goes in clear text (section 9.6). SNMP v3 adds authentication and encryption but complicates the config and the storage of secrets. For sensitive networks v3 is worth including in v1.
7. ~~External authentication and a second factor~~ Closed: TOTP (slice 35), OIDC (slice 36, amendment 63) and LDAP (slice 59).
   Old text: **External authentication and a second factor.** In the draft only local users with a password. Options: OIDC (single sign-on), LDAP, TOTP as a second factor.
8. ~~Password check~~ Closed: length, a ban on equality with the username and a built-in list of common passwords (amendment 27).
9. **Encryption of data at rest.** Secrets and backups: slice 56. The database file stays unencrypted (no cgo for SQLCipher); disk encryption is the answer.
   Old text: **Encryption of data at rest.** The database and the secrets of the config are not encrypted, and the protection is file permissions. Options: SQLCipher, encrypting secrets with a master key.
10. **Object permissions.** Taken by slice 58 (groups), and LDAP by slice 59.
    Old text: **Object permissions.** All users see the whole network. An option: access by segments or groups of devices.
11. **Discovery sources.** Importing devices from CSV was done in slice 29, DHCP in slice 40; CDP is slice 54. Passive listening and NetBIOS stay out.
    Old text: **Discovery sources.** Not included: DHCP leases (they depend on the router model), passive listening (slice 18 has only one active mDNS and SSDP query per scan), NetBIOS, importing devices from CSV.
12. **Forgetting devices.** Taken by slice 55.
    Old text: **Forgetting devices.** Offline devices stay forever. An option: `history.forgetAfterDays`.
13. **Charts over time.** Taken by slice 52 (uptime, device counts, interface rates without history).
    Old text: **Charts over time.** In v1 the number of devices per scan. Interface traffic (SNMP counters) and uptime are left outside v1.
14. **PostgreSQL.** In v1 only SQLite. The interfaces `Repo` and `AuthRepo` leave room for a second backend.
15. **Platforms.** In v1 only Linux.
16. **Release signing.** Taken by slice 57 (cosign and an SBOM); checking the signature inside the updater stays open.
    Old text: **Release signing.** In v1 a checksum file. An option: a `cosign` signature and an SBOM.
