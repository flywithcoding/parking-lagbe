# Progress

Claude Code reads this file at the start of every step and updates it at the end.

## Status

States: Not started, In progress, Partial, Done.

| Step | Name | State | Finished |
| --- | --- | --- | --- |
| 1 | Project setup | Done | 2026-12-29 |
| 2 | Database | Done | 2026-12-31 |
| 3 | Go services, Redis and gateway | Done | 2026-12-29 |
| 4 | Website foundation and design system | Done | 2026-12-29 |
| 5 | Sign-in, roles and profile | Done | 2026-12-29 |
| 6 | Garage management | Done | 2026-12-29 |
| 7 | Map, location and discovery | Partial | |
| 8 | Booking | Done | 2026-12-31 |
| 9 | Payment | Partial | |
| 10 | Reviews | Done | 2026-12-31 |
| 10B | Pay at the garage | Done | 2026-12-31 |
| 11 | Home, dashboards and notifications | Done | 2026-12-31 |
| 12 | Full mobile UI and speed audit | Not started | |
| 13 | Full functional testing | Not started | |
| 14 | Pilot with real users | Not started | |
| 15 | Learn, then open to everyone | Not started | |

## Decisions

"Default" means the guide's suggestion is in use until the user changes it.

| Topic | Decision | Set by |
| --- | --- | --- |
| Launch order | Mobile-first website, pilot with real users, public website, then Android and iOS apps | User, 2026-12-29 |
| Rewards | Not in the first version. The PRD lists them as a future feature. | Default |
| Billing | Round up to the next hour | Default |
| Payment deadline | 15 minutes after booking, never later than the start | Default |
| Overnight parking | Not supported. A booking stays within one day. | Default |
| Roles | One role per account | Default |
| New garages | Live at once. An admin can suspend them. | Default |
| Payment gateway | SSLCommerz | Default |
| Pay at the garage | Added as Step 10B, before Step 11. The driver pays the owner directly by cash, bKash or Nagad. | User, 2026-12-31 |
| Pay at the garage: rules | Off until the owner turns it on for a garage. One open booking for each driver. The space is freed 30 minutes after the start unless the owner recorded the driver or the money. Online payment only after 2 no-shows in 90 days. No commission. | Default |
| Pay at the garage: commission | None during the pilot, and nothing is built for it. Decide again after the pilot. Ideas then: a monthly fee for each garage, or a balance that the owner pays later. | User, 2026-12-31 |
| Pay at the garage: owner's buttons | They work from 1 hour before the start until 24 hours after the end. Until then the owner can also correct a no-show, and it no longer counts. | Default |
| Refund rules | All of the money goes back when a customer cancels before the start. A paid booking we cannot honour is always refunded in full. | User, 2026-12-31 |
| Suspended owner or garage | Leaves the search and takes no new bookings. Bookings already made stay. | Default |
| Earnings | A refund counts from the moment it is asked for. A month holds the payments that came in during it. Sandbox and real payments are never mixed. | Default |
| Reminders | In the website only, not by email. Nobody is reminded who booked inside the time of the reminder. | Default |
| Pilot payments | **Open. Needed before Step 14.** Test payments are recommended, so no real money moves. | |
| Server and domain | **Open. Needed before Step 14.** Refunds need a fixed outgoing IP address. | |
| Logo | A white "P" on purple, made in Step 4, until there is a real logo | Default |
| Email sending service | **Open. Needed before Step 14.** | |
| Passwords | At least 8 characters | Default |
| Dev database | `parking-dev`, `snhsuojdaajsexcahibh`, in Tokyo (`ap-northeast-1`) | User, 2026-12-31 |
| Google Maps | A Maps Demo Key without billing for testing. Billing, restricted keys and daily quotas before real users (Step 14). | User, 2026-12-31 |
| Website hosting | Vercel, deployed from `main` by its GitHub connection. This replaces the container in 14.2. The Go services still need a server. | User, 2026-12-29 |

## Waiting on the user

- Protect `main` on GitHub, so changes arrive through pull requests.
- Vercel: import `flywithcoding/parking-lagbe` with **Root Directory** `app`, from a Vercel account whose GitHub can reach the repository. The account connected to Claude Code belongs to GitHub user `SamiunAlim` and cannot see it.
- Vercel also needs the `EXPO_PUBLIC_` values of `app/.env.example` before it can show the website. The Supabase library refuses to start without its two.
- Vercel's Hobby plan is for non-commercial use only. Choose a plan before real bookings.
- A logo, if there is one. Until then the simple "P" mark is used.
- In the Supabase dashboard of the dev project, under Authentication: add `https://<website address>/**` to the redirect addresses, set the site URL, keep "Confirm email" on, and set the shortest password to 8. The `/**` is needed, because the links carry where to return to.
- The final terms and privacy notice, before real people register (14.4 and 15). `/terms` and `/privacy` show a short draft that says so.
- Before Step 14, a Google Cloud project with billing: enable Maps JavaScript API, Places API (New) and Geocoding API. Make a key for the website, limited to its addresses and to Maps JavaScript; a key for the server, limited to its IP address and to Places and Geocoding; and a map ID. Set daily quotas of about 320 and a budget alert. The website key and map ID go into `app/.env.local` and Vercel, the server key (`GOOGLE_MAPS_SERVER_KEY`) into `.env`.
- Before Step 15: say whether the website opens with payment at the garage only. The user has no trade license for now. Check with SSLCommerz whether a live account needs one. Step 15 still assumes live SSLCommerz keys.
- Payment at the garage uses default rules (Decisions). Say so if one should be different.
- To finish Step 9, at the latest before Step 13: put the sandbox `SSLCZ_STORE_ID` and `SSLCZ_STORE_PASSWORD` into `.env` (not into the chat), and say whether Claude Code may open a tunnel, so that SSLCommerz can reach this computer for the test.
- `parking-dev` does not have the migrations `20261231000001_booking_views.sql`, `20261231000002_payments.sql`, `20261231000003_reviews.sql`, `20261231000004_pay_at_garage.sql` and `20261231000005_home_and_notifications.sql` yet. Say yes, and Claude Code pushes them.
- Before real online payments: how and when owners get the money that was paid online, and whether there is a commission. Until then the earnings page cannot show the PRD's "Pending settlement" (19.5).
- Step 8 uses the five defaults on rewards, billing, payment deadline, overnight parking and roles. Say so if one should be different.
- For Step 7, on a real Android phone: location, and whether the map and the sheet react to the right gestures.
- Before the Go services use `parking-dev`: set a long random password for each of the five `svc_` logins in its SQL editor. Not confirmed yet.
- Vercel comes last, the user said on 2026-12-31. The Vercel items above can wait until then.

## Known problems

- `npm audit` reports 3 moderate problems in packages that came with the Expo template. Not investigated. `npm audit fix --force` would make breaking changes, so it was not run.
- On this Windows computer the local `supabase_vector` container (log collection) keeps restarting. Nothing here uses it.
- The gateway answers in plain text, not JSON, for an address that no service owns, or when no copy is running. The website must show its general error then.
- `eslint` 9 is marked as no longer supported, but it is the version `expo lint` installs for SDK 58.
- The browser's code gets `EXPO_PUBLIC_` settings when it is built, but the web server reads them when it runs. Set the same values for both, also in Step 14, or the two show different pages.
- React's `useId` gives other values on the server than in the browser, because Expo starts the page inside `#root`. The development server warns about it. Production shows no error.

- Whether the website notices a used up Google quota is built from Google's documented behaviour and tested only with a stand-in.
- On a phone, the sheet of a garage with a photo covers its pin. `reveal()` in `GarageMap.tsx` moves the pin up by a fixed 35% of the map, and the sheet can be taller.
- A photo that is replaced, or uploaded for a form that is never sent, stays in storage. Nothing removes it yet.
- Seen once in WebKit, while this computer was very slow: after "Clear all" in the filters, the list was right but the address kept the old filters. It then passed 5 times out of 5. Not proven: `overlaysClosed()` stops waiting after about a second, and a closing sheet then undoes the change. Look at it in Step 12.
- An owner who presses no button within 30 minutes loses a space that may be in use. The reminder reaches them only while the website is open. They can correct it, but only if the space was not booked again.
- After the owner recorded the money, a driver can still cancel before the start. The website returns nothing then, and says so.
- Without SSLCommerz keys, the search still lists garages that take only online payment. Their page says that they cannot be booked.
- WebKit crashes on this computer when another browser test runs beside it. Run it alone, with `--workers=1`.
- A review cannot be changed or deleted in the website. The PRD does not ask for it. An admin can delete one in the database, and the rating follows.
- SSLCommerz takes ৳10 to ৳500,000. A booking outside that cannot be paid, and a garage may charge less than ৳10 an hour.
- Built from SSLCommerz's own libraries and general knowledge, not yet seen from the sandbox: the answers to a refund and to a question about a refund, and whether it accepts "Not given" as the phone number of someone without one.
- A payment with a wrong amount or a risk mark, and a refund that was refused or whose answer was lost, wait for a person. Nobody is told except by the log of payment-service, `payment.v_needs_person` and `GET /v1/admin/payments` (README).
- Owners get a push only with a notification. Other changes show within 30 seconds.
- Building all service images at once can use up the memory of Docker on this computer until it hangs. Build them one at a time: `COMPOSE_PARALLEL_LIMIT=1`, or `docker compose build <service>`.
- Someone who is signed in on another device after "sign out on all devices" can use the API until their access token runs out, at most an hour. The same goes for a suspended account.

## Log

Newest first.

<!--
Rules for Claude Code

- Start of a step: set its state to In progress.
- End of a step: update the Status table (dates as YYYY-MM-DD), Decisions, Waiting on the user, and
  Known problems. Remove items that are resolved. Then add one entry at the top of the Log.
- Describe only what was really done. List failed and unrun checks as plainly as passed ones.
- Keep an entry under about 40 lines. Never put secrets here.
- Do not rewrite old entries. If one was wrong, say so in a new entry.

Entry format

### Step N: name (YYYY-MM-DD) - Done | Partial

**Done**
- N.1 What was built, with the main files

**Checks**
- Passed: command or check, and its result
- Not run: check, and why

**Different from the guide**
- What changed and why, or "Nothing"

**For the next step**
- Anything the next session must know, or "Nothing"
-->

### Step 11: Home, dashboards and notifications (2026-12-31) - Done

Steps 7 and 9 are still Partial. The user chose to go on.

**Done**
- 11.1 notification-service (`services/internal/notification/`), and migration `20261231000005_home_and_notifications.sql`
- 11.2 Notifications for customers and owners (`app/src/features/notification/`), the dot on the tab, and one live connection for the whole website (`app/src/lib/useLive.ts`). Owners open them with the bell on the dashboard. New page for one booking of an owner, which messages open
- 11.3 Emails over SMTP, written to the log while there is no service. Tried 8 times in about 2 hours
- 11.4 Reminders, safe with several copies running
- 11.5 Customer home (`app/src/features/home/HomeScreen.tsx`)
- 11.6 Owner dashboard, and earnings with two sums that are never added up
- 11.7 `/v1/admin/...` for accounts, garages and payments (README). Changes are recorded, reading is not

**Checks** (local database, services in Docker with two copies of notification-service, production build)
- Passed: all 40 Go tests, none skipped, and `go vet`. They cover: the same event twice gives one notification and one email; two copies send each reminder once; earnings equal a hand-made sum with a refund; no phone or email of a customer in what an owner gets; the garages of a suspended owner leave the search
- Passed: quick audit of both home pages, earnings and notifications, full and empty, in Chromium and WebKit. It found one jump on the home page of a new customer, now fixed. Looked at by eye: 320, 390 and 1366 px, Chromium
- Passed: all 110 browser tests in Chromium, and 53 in WebKit (home, garage payment, tabs, booking, review, account). Two tests were changed: a link name that became ambiguous, and a new test that other tests disturbed
- Passed: `tsc`, `expo lint`, `expo install --check`. First page 495 KB of JavaScript (was 490, limit 550)
- Not run: a real email, a real phone, payment, search and garage form tests in WebKit, `go test -race` (no C compiler here), CI (not pushed), the migration on `parking-dev`

**Different from the guide**
- Browser push is not in the plan, so reminders need an open website

**For the next step**
- While checking permissions, a wrong command suspended all 908 garages of the local test database. All were put back as they were, from the database's own old row versions. Test permissions only with the services' own logins, in Go tests

### Step 10B: Pay at the garage (2026-12-31) - Done

Steps 7 and 9 are still Partial. The user asked for Step 11 and then chose to build this one first.

**Done**
- 10B.1 Migration `20261231000004_pay_at_garage.sql`: the switch on a garage, the way to pay, arrival, no-show and who recorded the money. A check in the table makes `paid` impossible for these bookings. One open booking is a unique index, and the no-show limit is in `guard_booking`
- 10B.2 `POST /v1/bookings` takes `payment_method` (left out means online). Paid at the garage is confirmed at once and never reaches payment-service
- 10B.3 `POST /v1/owner/bookings/{id}/arrival` and `/garage-payment` (`services/internal/booking/garagepay.go`)
- 10B.4 `Sweep` gives the space of a no-show free, and completes a booking whose driver came
- 10B.5, 10B.6 The choice in the booking form, what a booking says, the owner's buttons and the switch under "Price and spaces"
- 10B.7 `ONLINE_PAYMENT` in `compose.yaml` is on only when both SSLCommerz keys are set. The keys themselves stay with payment-service
- 10B.8 A review also after `paid_at_garage`

**Checks** (local database, services in Docker, production build)
- Passed: every row of Verify, in `garagepay_test.go` and `garagepay.spec.ts`. All 34 Go tests, none skipped, and `go vet`
- Passed: the six browser tests of this step in Chromium and WebKit, and in Chromium again with services that have no SSLCommerz keys
- Passed: the older browser tests: 79 in Chromium, and booking, payment and review (33) in WebKit. Four of those failed at first, with a crash, while an audit ran beside them, and passed alone
- Passed: quick audit of the new and changed pages in Chromium, and of the 12 new or most changed ones in WebKit. Looked at by eye: 390 and 320 px, Chromium
- Passed: `tsc`, `expo lint`, `expo install --check`. First page 490 KB of JavaScript (limit 550)
- Not run: a real phone, `go test -race` (no C compiler here), CI (not pushed), `supabase db reset` (it would delete the local data), the migration on `parking-dev`

**Different from the guide**
- The owner's buttons work from 1 hour before the start. The guide gave only an end
- An owner can correct a no-show within the same 24 hours. If the space was booked again, only after the booked time is over
- The search recommends only garages that can be paid

**For the next step**
- Step 11: remind the owner before `arrive_by`. Events now carry `payment_method` and `no_show`. Earnings must keep `paid` and `paid_at_garage` apart

### Step 10: Reviews (2026-12-31) - Done

Steps 7 and 9 are still Partial. The user asked for this step knowing that.

**Done**
- 10.1 `POST /v1/bookings/{id}/review` and `GET /v1/garages/{id}/reviews` in garage-service (`services/internal/garage/review.go`), 20 on a page. The gateway sends only the first of the booking paths there. New migration `20261231000003_reviews.sql`
- 10.2 `review_rating` and `review_comment` on a customer's bookings, read from the review itself. No stored flag
- 10.3 Write review (`app/src/features/review/`), on every paid, completed booking until it is sent. The stars are real radio buttons
- 10.4 View reviews: a sheet on the garage page, over the sheet of a pin, and on the owner's garages. First names only, and "Md." keeps the next name
- 10.5 "No reviews yet", never a number or stars

**Checks** (local database, services in Docker, production build)
- Passed: every row of PRD 28.6, in `review_test.go` and `review.spec.ts`. Deleting a review is tested only in Go
- Passed: all 33 Go tests, none skipped, and `go vet`. Also: six reviews sent at once save one, and nobody can review another's booking
- Passed: through the gateway, the review path reached garage-service, and the list, one booking, quote and cancel reached booking-service
- Passed: 11 review tests and quick audit of the review sheets and changed pages, in Chromium and WebKit. Looked at by eye: 390, 320 and 1366 px, Chromium
- Passed: the older browser tests in Chromium and WebKit, `tsc`, `expo lint`, `expo install --check`
- First page: 489 KB of JavaScript with gzip (was 484, limit 550)
- Failed at first: many WebKit tests, because the computer was out of memory. Run in small groups they all passed, the last one 3 times. One search test, see Known problems
- Not run: the audit of pages this step did not change, CI, `go test -race` (no C compiler here), `supabase db reset` with the new migration, and a real phone

**Different from the guide**
- Search cards have no "View reviews", because the whole card is a link. The garage page and the pin's sheet have it
- Changed in the tests: the stand-in map hides a pin until it has a position, which had counted as a layout shift. The bookings test looks on later pages too, because old runs fill the first

**For the next step**
- Step 10B was added to the guide after this step, at the user's request. Nothing of it is built
- `ReviewsButton` and `Stars` can be used on the dashboards
- WebKit here: one worker and a few test files at a time

### Step 9: Payment (2026-12-31) - Partial

Left: a real sandbox payment. It needs the sandbox keys and a tunnel.

**Done**
- 9.1 to 9.3 payment-service (`services/internal/payment/`): starts a payment, sends the returning browser on to the website, and believes a notice only after asking SSLCommerz. New migration `20261231000002_payments.sql`
- 9.4 `payment.succeeded` confirms the booking, tested through Redis
- 9.5 Looks up payments without an answer by itself, also right when the customer returns
- 9.6 Refunds, at most one for each payment, and the list `payment.v_needs_person`
- 9.7 Pay page and `/payment/<id>` with a clear state for every outcome. The question before cancelling names the refund

**Checks** (local database, services in Docker, production build, `app/e2e/gateway.mjs` in place of SSLCommerz)
- Passed: all 32 Go tests, none skipped, and `go vet`. They cover success, failure, wrong amount, wrong currency, risky, repeated notices, gateway down, forged notices and returns, late payments with and without a free space, and a second payment refunded once
- Passed: all 14 payment tests in the browser, Chromium and WebKit: closing the page, Back, a lost notice, two tabs, paying after the deadline
- Passed: quick audit of the payment and booking pages in Chromium and WebKit. Payment pages looked at by eye: 390, 320 and 1366 px, Chromium
- Passed: the 72 older browser tests in Chromium and WebKit, `tsc`, `expo lint`, `expo install --check`
- Passed: the store password is in no container log. No real one exists yet; commits hold only the stand-in's made-up words. A Go test checks errors and the database
- First page: 484 KB of JavaScript with gzip (was 482, limit 550)
- Failed at first: WebKit payment tests, twice, and one Chromium audit page. The computer was out of memory ("cannot allocate memory"). Run one at a time they passed, and the last two to fail then passed 5 times each
- Not run: a real sandbox payment or refund, CI, `go test -race` (no C compiler here), `supabase db reset` with the new migration (it was applied to the existing local database), and a real phone

**Different from the guide**
- `tran_id` is the first 30 hex characters of the payment's ID, because SSLCommerz allows 30
- The SSLCommerz documentation site refuses automated reading, so their official libraries on GitHub were used

**For the next step**
- To finish: keys in `.env`, a tunnel to port 8000 with its address as `API_URL`, then pay, fail, cancel and refund once each, and compare the answers with `sslcommerz.go`
- The payment tests need payment-service started with the stand-in's address (README)

### Step 8: Booking (2026-12-31) - Done

**Done**
- 8.1 My bookings by status, one booking, and the owner's bookings (`services/internal/booking/read.go`). They read garages and customers through the views `booking.v_garage` and `booking.v_booking` in a new migration
- 8.2 `GET /v1/bookings/quote`: hours, total, spaces left, and the full half hours of that day
- 8.3 Booking form. Choices are in the address. Closed and full times cannot be chosen and say why. Each set of choices has one key, also when it is sent again
- 8.4 Booking page with the countdown, by the service's clock. It never changes a status itself
- 8.5 My bookings with the seven tabs, refreshed by `useLiveBookings`
- 8.6 Cancel, after a question with garage, time and amount paid
- 8.7 Owner's bookings: upcoming, active, past, for all garages or one

**Checks** (local database, services in Docker, production build)
- Passed: 40 parallel requests for 2 spaces through the gateway, two copies answering 38 and 37 writes: exactly 2 bookings
- Passed: a test for every row of PRD 28.4, the same key twice, and one customer cannot see or cancel another's booking
- Passed: with a limit of 20 seconds and no website open, the space was free 0.4 s after the deadline and the booking was expired after 7 s
- Passed: at 390×844, book, countdown, cancel, and the space returns. All 8 booking tests in Chromium and WebKit
- Passed: quick audit of the booking pages in Chromium and WebKit, and of the search pages in Chromium. Looked at by eye: 390, 320 and 1366 px, Chromium
- Passed: all Go tests, `go vet`, `tsc`, `expo lint`, `expo install --check`, and the older browser tests in Chromium, search also in WebKit
- First page: 482 KB of JavaScript with gzip (was 481, limit 550)
- Not run: CI, `go test -race` (no C compiler here), the account, garage, navigation and overlay tests in WebKit, and a real phone

**Different from the guide**
- A vehicle must fit the garage. The database refuses another type (`PL009`), and the form asks for a vehicle
- A key that is used again for another garage or time is refused, not answered with the old booking

**For the next step**
- The question before cancelling says nothing about refunds, because the rules are open. PRD 17.2 wants them there: `CancelButton.tsx`
- `PayScreen.tsx` is a placeholder. The tick when a booking is confirmed belongs to Step 9
- A closing sheet undoes a change to the address made at the same moment. Use `keepInAddress` in `lib/address.ts`
- `make-accounts.mjs` puts bookings in every state into the local database, with the triggers off for that moment
- With little free memory, browsers crash here ("Target crashed"). Run one browser at a time then

### Step 7: Map tested with the real Google (2026-12-31) - Partial

Left: the check on a real Android phone.

**Done**
- The user added a Maps Demo Key without billing. No code was changed.

**Checks** (Chromium at 390×844, production build, local API, a temporary test that was removed)
- Passed: the map with `DEMO_MAP_ID`, pins, a group, the garage sheet, and a new search after dragging. Nothing goes to Google before the map is opened, and its script loads once.
- Passed: address search through our API, with suggestions and the position of the chosen place
- Passed: the owner's picker: tap, drag, and a typed position
- Passed: Google really refused a wrong key, and the website offered the list
- Looked at by eye: map, sheet, picker, suggestions and the message without a map
- Not run: a used up quota, WebKit with the real Google, a desktop size with the real Google, and a real phone

**Different from the guide**
- One demo key serves both the website and the server until billing is added

**For the next step**
- A demo key allows 100 requests a day for each Google service. Keep the automated tests on the stand-in.

### Step 2: Database, sign-up tested online (2026-12-31) - Done

**Done**
- 2.5 The user turned on the token hook in `parking-dev`

**Checks** (online, with two temporary accounts, deleted afterwards)
- Passed: an account that asks for `admin` becomes a `user`, and one that asks for `owner` becomes an `owner`
- Passed: new tokens contain `user_role`, are signed with ES256, and the Go middleware accepts them
- Passed: signed in, the REST API still cannot read `profiles`, `garages`, `bookings` or `payments`
- Not run: registering through the website with a real confirmation email. The accounts were made through the admin interface, which sends none.
- Not run: the Go services with their `svc_` logins against this project

**Different from the guide**
- Nothing new

**For the next step**
- To delete an account, delete its `account.profiles` row before its `auth.users` row

### Step 2: Database, `parking-dev` moved to Asia (2026-12-31) - Partial

**Done**
- 2.5 The user replaced the project in Ireland with `snhsuojdaajsexcahibh` in Tokyo. The repository is linked to it and the six migrations are pushed. It was empty before. The ID in the entry below is no longer in use.

**Checks**
- Passed again, on the new project: every online check of the entry below
- Not run: a sign-up and a token with `user_role` online (the hook is not turned on yet), and the Go services and website against this project
- Not run: a measurement of the delay from Dhaka

**Different from the guide**
- Nothing new

**For the next step**
- Online commands need `--remote=snhsuojdaajsexcahibh`

### Step 2: Database, task 2.5 (2026-12-31) - Partial

**Done**
- 2.5 Linked the repository to `parking-dev` and pushed the six migrations, with the user's yes. The project was empty before. `seed.sql` was not pushed.

**Checks** (online, read-only)
- Passed: 6 migrations recorded, and 15 tables in 5 schemas, all with row level security and no access for `anon` or `authenticated`
- Passed: the REST API with the publishable key cannot read `profiles`, `garages`, `bookings` or `payments`. Their schemas are not exposed.
- Passed: the `booking.guard_booking` trigger is on, the `garage-images` bucket and the five `svc_` logins exist, the signing key is ES256, and email confirmation is on
- Not run: a sign-up and a token with `user_role` online. The hook has to be turned on first.
- Not run: the Go services and the website against `parking-dev`

**Different from the guide**
- Supabase CLI 3.8.0 uses the local database unless told otherwise. Online commands need `--remote=hxyzekmftvcxcuaxrmwb`, also `db push`.

**For the next step**
- The CLI labels `parking-dev` "production". That is its name for any hosted main project.

### Step 7: Map, location and discovery (2026-12-30) - Partial

Everything is built. Left: the checks that need Google keys and a real phone. The user chose to go on while Step 2 is Partial, and to build without keys.

**Done**
- 7.1, 7.2, 7.8 `services/internal/garage`: `/v1/garages/search` (cached 20 s), `/v1/garages/{id}`, `/v1/places`. Open to guests. Places is asked only when no own name matches.
- 7.3, 7.4, 7.9 `app/src/features/search`: list, filters, period, place search, garage card, recommendations with reasons
- 7.5 `components/browser/GarageMap.tsx`, with own grouping of pins. All Google code is one file, `maps.ts`, loaded when a map is first opened.
- 7.6 `lib/useMyLocation.ts`, with an explanation before the browser asks
- 7.7 Garage sheet, and `/garages/<id>` for everyone. Owners search at `/garages`.
- 7.10 `LocationPicker.tsx`: tap the map or drag the marker

**Checks** (Chromium and WebKit, production build, a stand-in for Google in `app/e2e/test.ts`)
- Passed: 17 Go tests, none skipped, with full, closed, suspended, equal prices and unrated garages
- Passed: 5,000 garages: the plan uses `garages_geog_idx`, 10 ms in the database, 40 ms for a whole search
- Passed: list, map, pins, sheet, filters, Back, and refused location. A full garage was imitated in the browser test, because bookings come in Step 8.
- Passed: no request to Google before the map is opened, and one load and one map per visit
- Passed: the list goes on when the script fails, the key is refused, or Google draws its error. Without a key nothing is loaded.
- Passed: quick audit of every page and all behaviour tests, but not in one run. One WebKit test process ran out of memory and passed when repeated.
- Passed: `tsc`, `expo lint`, `expo install --check`, `go vet`
- First page JavaScript: **481 KB** gzip, limit 550. It was 457 KB.
- Looked at by eye: search, map, sheet, garage page and picker, on phone and desktop
- **Not run: anything with the real Google** (map, map ID, Places, quota), **and a real Android phone**
- Not run: `go test -race` (no C compiler here) and CI on GitHub

**Different from the guide**
- The browser's own location is used, not `expo-location`, which hides errors while following. The package is unused now.
- Near a person, the moved map stays out of the address, because it would give away where they are
- `/garages/<id>/book` is a placeholder for Step 8

**For the next step**
- Step 8: build `app/src/app/garages/[id]/book.tsx`. It gets `day`, `from` and `to`; read them with `readPeriod()` from `features/search/period.ts`. Guests already sign in first and return.
- Build and serve for tests with `EXPO_PUBLIC_SHOW_PARTS=1` and `EXPO_PUBLIC_GOOGLE_MAPS_WEB_KEY=e2e-test-key`. Import `test` from `e2e/test.ts`, or a page with a map would reach Google.
- Step 11: `GarageCard` is ready for the home page

### Step 6: Garage management (2026-12-29) - Done

Started while Step 2 was Partial, because the user chose it. Everything ran on the local Supabase.

**Done**
- 6.1 `services/internal/garage`: `/v1/amenities` and `/v1/owner/garages`. Shared input checks moved to `platform/input.go`.
- 6.2 `components/browser/photoFile.ts` and `features/garage/PhotoField.tsx`: upright, 1600 and 480 px, progress and retry
- 6.3 `features/garage/GarageFormProvider.tsx` and `sections.tsx`: six steps at `?step=n` on phones, one page from 1024 px, with a draft
- 6.4 `LocationPicker.tsx`: the phone's position, or two numbers pasted from Google Maps. The map comes in 7.10.
- 6.5 `GaragesScreen.tsx`: photo, status, price, free spaces, hours, Edit, Bookings, and Close or Open

**Checks** (Chromium and WebKit, production build)
- Passed: Go tests, none skipped: another owner gets 404, a customer 403, a photo path of someone else is refused, and capacity cannot go below bookings
- Passed: all 194 tests in Chromium in one run: the quick audit of every page, with all form steps, the picker and the list, and all behaviour tests
- Passed in WebKit, but not in one run: 185 of 194 passed. The other 9 stopped on browser crashes, test processes that died (code 134) and timeouts, most likely because this computer ran out of memory. No check of the website itself failed. All 9 passed when run one at a time.
- Passed, at 390×844: create with a 12-megapixel photo, reload halfway, finish, edit, close and reopen. Edit opens a filled form, and an empty description saves as null.
- Seen once and not explained: a page stayed on "Loading" after a reload while memory was short. Five more tries did not repeat it.
- Not run when this was written: CI on GitHub
- Passed: `tsc`, `expo lint`, `expo install --check`, `go vet`
- First page JavaScript: **457 KB** gzip, limit 550. It was 438 KB.
- Looked at by eye: the form, the picker and the list, on phone and desktop
- Not run: a real phone, a real camera, and `go test -race` (no C compiler here; CI runs it)

**Different from the guide**
- Own code shrinks photos, straight to the size we keep, because phones can refuse a canvas as large as their photos. The unused `expo-image-picker` and `expo-image-manipulator` were removed.
- Sending a new garage twice with the same photo updates the first one, so a lost answer makes no duplicate
- PRD sections F and G share one step
- The audit no longer calls list rows covered when they are only scrolled out of a sheet. It now fails if a signed-in page ends up on another page: before, an expired sign-in checked the sign-in page and passed.

**For the next step**
- Step 7: `/v1/garages/...` is free for the public pages. Small photo: the same path with `-small` before the ending. For 7.10 change only `LocationPicker.tsx`, and never move a position the owner has set.
- Step 8: the Bookings button should open the bookings of that garage
- `lib/draft.ts` keeps a form on the device. `Sheet` has `full`, for full screen on phones.
- Run `make-accounts.mjs` with the same `WEB_URL` as the tests. On this computer use at most 2 browsers at once, and run WebKit in parts with 1.

### Step 5: Sign-in, roles and profile (2026-12-29) - Done

Started while Step 2 was Partial, because the user asked for it. Everything ran on the local Supabase.

**Done**
- 5.1 `services/internal/account`: `/v1/me` and `/v1/vehicles`, also in `compose.yaml`. Unknown fields such as `role` are refused with 422.
- 5.2 `src/features/auth`: register, sign in, forgotten and new password, confirmation. Local Supabase now asks for confirmation.
- 5.3 Guests can open home and map. `withNext()` in `src/lib/next.ts` returns people to the same address, with its choices.
- 5.4 `src/lib/session.ts`. Loaded data is cleared when the person changes.
- 5.5 `src/components/nav/Guard.tsx`, used by the layouts
- 5.6 `src/features/account`: profile, settings, change password, vehicles
- 5.7 `app/e2e/make-accounts.mjs`. It stops if any address is not on this computer.

**Checks** (Chromium and WebKit, production build)
- Passed: register, confirm on another device, sign in, reload, sign out, and the other account tests, 16 in each browser
- Passed: Go tests against real sign-ups. Another person's vehicle answers 404 to read, change and delete. `role` cannot be changed, by the service or by its database login.
- Passed: a customer who opens an owner page is sent home, with the PRD message
- Passed: 403 for a customer where an owner is needed. There is no owner endpoint before Step 6, so this used a test route with `RequireRole("owner")`.
- Passed: every message in PRD 26.1
- Passed: quick audit of all 32 pages, 96 checks in each browser, and the older behaviour tests
- Passed once by hand: a suspended account cannot sign in, and is told why
- Passed: `tsc`, `expo lint`, `expo install --check`, `go vet`
- First page JavaScript: **438 KB** gzip, limit 550. It was 344 KB. Supabase is the main addition.
- Not run: a real phone, a real mail app, and the online Supabase project
- Not run: the changed CI on GitHub, because no pull request is open. The website job now starts Supabase and the API.

**Different from the guide**
- Signing out while a dialog was open left an empty page. Fixed in `overlays.ts`, for every dialog.
- `+html.tsx` takes the tokens of an email link out of the address before the router starts, or they stay in the browser's history
- React Hook Form checks the fields itself, without Zod, which would add to the first page
- Added drafts of `/terms` and `/privacy`, because registration asks for consent

**For the next step**
- Forms: `FormInput` and `lib/validate.ts`. Pages with a back button: `Page` with `back` and `narrow`.
- To leave a page from a dialog: close it, wait for `overlaysClosed()`, then go. To redirect, use `GoTo`.
- Step 7: owners are sent away from the customer pages, but PRD 7.4 lets them browse garages. Put garage pages outside `(customer)`, or change `CustomerGuard`.
- Step 8: send guests who book to `withNext('/sign-in', <this booking's address>)`
- Before an audit run `make-accounts.mjs`, and restart `expo serve` after each build. More than about 4 browsers at once made tests time out here.

### Website hosting on Vercel (2026-12-29) - Partial

Outside the numbered steps, asked for by the user.

**Done**
- `app/vercel.json`, `app/api/index.js` and the `expo-server` package, following Expo's Vercel instructions
- Hashed files are cached for a year. Search engines are told not to list the site (`noindex`): remove that header in Step 15.
- CI also runs on every change to `main`

**Checks**
- Passed: `npx tsc --noEmit`, `npx expo lint`, `npx expo install --check`
- Passed: `vercel build` in a clean copy, with CLI 48 and Node 22. The newest CLI could not load its builders on this Windows computer.
- Passed: 61 Chromium tests (quick audit) against that build's output, served by a small local server that imitates Vercel
- Not run: a real deployment, because the repository is not connected to Vercel
- Not run: WebKit tests, and the changed CI file on GitHub, because it is not pushed

**For the next step**
- Set `EXPO_PUBLIC_` values in Vercel before Step 5, or sign-in fails. Never set `EXPO_PUBLIC_SHOW_PARTS` there.

### Step 4: Website foundation and design system (2026-12-29) - Done

**Done**
- 4.1 Packages added, unused template packages removed, `@types/react-dom` added
- 4.2 `+html.tsx`, manifest, icons (a simple "P", no logo was given), Inter and a ৳ sign font in `public/fonts`
- 4.3 `theme.ts`
- 4.4 Shared parts in `src/components/ui`, browser-only code in `src/components/browser`
- 4.5 `/dev/parts`, only with `EXPO_PUBLIC_SHOW_PARTS=1`. Without it the page says "Page not found".
- 4.6 `supabase.ts`, `api.ts`, `errors.ts`, `queryClient.ts`
- 4.7 `formatBDT()` and `formatDhaka()` in `src/lib/format.ts`
- 4.8 Customer tabs at `/`, owner tabs at `/owner`, `/sign-in`, and a sidebar from 1024 px. The screens are empty states for now.
- 4.9 Audit of 13 pages, plus `overlay`, `navigation` and `format` tests, also in CI

**Checks** (Chromium and WebKit, production build)
- Passed: `tsc`, `expo lint`, `expo install --check`, `expo export -p web`
- Passed: quick audit and all behaviour tests, 61 in each browser
- Passed: audit at all 11 sizes, 143 in each browser. It ran before the last change, to icon shapes and the greatest button width. The quick audit ran after it.
- Passed: an open sheet locks the page behind. Escape, backdrop, close button, Back and a drag close it, and focus returns.
- Passed: with reduced motion nothing slides or scales
- Passed: no `$` amount, and no colour or z-index value outside `theme.ts`
- First page JavaScript: **344 KB** gzip, limit 550. Supabase is not in it yet, because no screen uses it. A trial build with it came to about 414 KB.
- Looked at by eye: phone and desktop pages, all parts, open sheets
- Not run: a real phone, the on-screen keyboard, and safe areas on a phone with a notch
- Not run: `api.ts` and `supabase.ts` against a real service. No screen calls them until Step 5.
- Not run: CI on GitHub, because no pull request is open

**Different from the guide**
- The reference `+html.tsx` was too old for SDK 58: pages had no styles, titles or scripts. Fixed there too.
- Page titles use React's `<title>`, because `expo-router/head` leaves them out of the first HTML
- `TabShell` is kept out of the React Compiler. With it, tapping a tab changed the address but not the screen.

**For the next step**
- Every screen uses `Page`. Put a page without tabs outside the `(tabs)` folder, and add each new page to `e2e/pages.ts`.
- Nothing protects the owner or customer pages yet. Step 5 does that.
- `TabShell` has an `unread` list for the dot on a tab. Nothing uses it yet, and it has not been looked at.
- Set `EXPO_PUBLIC_SHOW_PARTS=1` for both `expo export` and `expo serve` before an audit

### Step 3: Go services, Redis and gateway (2026-12-29) - Done

Started while Step 2 was Partial, because the user asked for it. Step 3 does not need `parking-dev`.

**Done**
- 3.1 `docker compose up --build --scale booking=2` runs the gateway, Redis and two booking copies
- 3.2 `internal/platform/service.go`: settings, logging, database, Redis, background jobs, clean shutdown. `cmd/booking/main.go` is now about 30 lines.
- 3.3 `internal/platform/http.go`: `Problem`, `Fail` and `WriteJSON`, with PRD 26 wording. Unknown addresses, wrong methods and crashes answer in JSON too.
- 3.4 `Limit` (30 writes a minute per user, on booking and cancelling) and `LimitReads` (300 a minute per address)
- 3.5 One log line per request, with the route pattern. Successful health checks are left out.
- Tests in `services/tests/platform_test.go`

**Checks**
- Passed: no token 401, owner's token 403, customer's token 201 for a garage inserted by SQL
- Passed: `OPTIONS` from `WEB_ORIGIN` is allowed. From another origin it gets no allow header, so browsers refuse it.
- Passed: both copies served requests. After stopping one, 24 requests in a row succeeded.
- Passed: with Redis stopped, 5 bookings succeeded in under 0.3 s each, and their events reached the stream within 2 s of its return
- Passed: the write limit counts across both copies, the gateway replaces a forged `X-Real-Ip`, and no token appears in the logs
- Passed: `go vet`, `go build`, and `go test ./...` with 11 tests, none skipped
- Not run: `go test -race`, because this computer has no C compiler. CI runs it.
- Not run: `LimitReads` on a real route. The booking service has no public reads. Its parts are tested.
- Not run: CI on GitHub, because no pull request is open

**Different from the guide**
- Fixed in the reference code: the service exited before its open requests finished, the event consumer never recovered after Redis was wiped, and a dead Redis could hold up each request
- The limits, 30 and 300 a minute, are my choice. Many phones share one address on a mobile network, so the read limit is high.

**For the next step**
- A new service calls `platform.Run`, builds its routes on `platform.NewRouter`, and adds its block to `compose.yaml`. Use `LimitReads` on garage search in Step 7.
- If another proxy is put in front of Traefik (Step 14), set its trusted addresses, or every caller looks like one address

### Step 2: Database (2026-12-29) - Partial

Everything local is finished and every Verify check passed. Only task 2.5, the online dev project, is left.

**Done**
- 2.1 Six migrations and `seed.sql` in `supabase/`, copied from reference
- 2.2 Token hook turned on in `supabase/config.jsonc`
- 2.3 Local tokens are already signed with ES256, so no `signing_keys.json` was made
- 2.4 `supabase start` and `db reset` work, and the migrations needed no change for real Supabase
- 2.6 `database` job in `.github/workflows/ci.yml`: Supabase, Redis, reset, `go test -race ./...`
- Added `services/tests/supabase_test.go` (sign-up, token, REST access) and `guard_test.go` (`PL002`, `PL008`)

**Checks**
- Passed: `npx supabase db reset`, no errors
- Passed: `go test ./tests/` with Redis on 6379, 7 tests, none skipped, and `go vet ./...`
- Passed: a real sign-up with `role: 'admin'` creates a `user`
- Passed: the REST API with the publishable key cannot read `profiles`, `garages`, `bookings` or `payments`, signed in or not
- Passed: a new token contains `user_role`, and the Go middleware accepts it
- Passed: `anon` and `authenticated` have no access to any service table, and every table has row level security
- Passed: the CI job's commands, run locally with the same containers, but without `-race`
- Not run: `go test -race`, because this computer has no C compiler. CI runs it.
- Not run: the CI job on GitHub, because it is not pushed
- Not run: 2.5, the `parking-dev` project. It needs its reference and permission.

**Different from the guide**
- The hook is in `config.jsonc`, because the current CLI no longer writes `config.toml`
- CI pins the Supabase CLI to 3.8.0 and leaves out containers that the tests do not use

**For the next step**
- Set `SUPABASE_PUBLISHABLE_KEY` before `go test`, or the sign-up and REST tests are skipped
- The service hides a closed garage behind `v_garage_terms`, so it answers "not found". `PL002` appears only if a garage closes while a booking is being made.

### Step 1: Project setup (2026-12-29) - Done

**Done**
- 1.1 Tools: Node 26.15.1, Go 1.27.5, Git 2.55.0, Docker 29.9.3 (client only, engine not running)
- 1.2 Expo SDK 58 website in `app/`, demo screens removed, one start screen in `app/src/app/index.tsx`
- 1.3 `services/` copied from reference, unchanged
- 1.4 `supabase/` created, with project ID `parking-lagbe`
- 1.5 `.env.example`, `app/.env.example`, `compose.yaml` and the ignore rules
- 1.6 `.github/workflows/ci.yml`, on Node 26 and the Go version in `go.mod`
- 1.7 `README.md`

**Checks**
- Passed, in the project and again in a clean clone: `npx tsc --noEmit`, `npx expo lint`, `npx expo install --check`, `npx expo export -p web`, `go vet ./...`, `go build ./...`. `npm ci` passed in the clone.
- Passed: `git status` shows no secret or generated file, and every ignore rule in 1.5 matches
- Passed: the production build shows the start screen in a browser at 320 px wide
- Not run: the workflow on GitHub, because nothing is pushed yet
- Not run: `go test` and the Compose file. They need a database and Docker, and belong to Steps 2 and 3.

**Different from the guide**
- Also removed the template's `AGENTS.md`, `.claude/settings.json`, README and licence. `AGENTS.md` gave install rules that conflict with `CLAUDE.md`, and the settings file turned on a Claude plugin nobody asked for.
- Added a two-colour `app/src/theme.ts`, so the start screen follows the colour rule. Step 4 fills it in.

**For the next step**
- The Supabase CLI (3.8.0) now writes `supabase/config.jsonc`, not `config.toml`. Use that file wherever the docs say `config.toml`.
- Folders still empty hold a `.gitkeep`. Delete it when the first real file arrives.
