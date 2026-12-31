# Parking Lagbe

A parking marketplace for Bangladesh. Drivers find and book a space, and garage owners rent theirs out. It starts as a website for phone browsers. Android and iOS apps come later, from the same code.

Built with Expo (web), Go services, Redis, PostgreSQL on Supabase, and Google Maps.

## Run it

You need Node.js 26, Go 1.27, Docker Desktop and Git.

Website, at http://localhost:8081:

```bash
cd app
npm ci
npx expo start --web
```

Local database, with Docker running. `db reset` deletes the local data and builds it again:

```bash
docker compose up -d redis
npx supabase start
npx supabase db reset
```

Check the services against it:

```bash
cd services
go vet ./...
go test ./...
```

The sign-up and access tests are skipped unless `SUPABASE_PUBLISHABLE_KEY` holds the publishable key that `npx supabase status` prints.

Emails that the local Supabase sends, such as the link that confirms a new account, arrive in the mailbox at http://127.0.0.1:54324.

API at http://localhost:8000, with two copies of the booking service. It needs `.env`, copied from `.env.example`, and the local database running:

```bash
docker compose up --build --scale booking=2
```

Check the website. This builds it, makes test accounts and garages in the local database, and opens every page. It needs Supabase and the API running, and the settings below. Restart `expo serve` after each build:

```bash
cd app
EXPO_PUBLIC_SHOW_PARTS=1 npx expo export -p web
EXPO_PUBLIC_SHOW_PARTS=1 npx expo serve --port 8090
```

```bash
cd app
export WEB_URL=http://localhost:8090
node e2e/make-accounts.mjs
AUDIT=quick npx playwright test
```

The payment tests need a payment-service that uses the stand-in for SSLCommerz in [app/e2e/gateway.mjs](app/e2e/gateway.mjs). The tests start the stand-in themselves:

```bash
SSLCZ_BASE_URL=http://host.docker.internal:9555 SSLCZ_STORE_ID=stand-in SSLCZ_STORE_PASSWORD=stand-in WEB_URL=http://localhost:8090 docker compose up -d --build payment
```

The saved sign-ins last an hour. To sign in by hand, use the accounts at the top of [app/e2e/make-accounts.mjs](app/e2e/make-accounts.mjs).

Settings: copy `.env.example` to `.env`, and `app/.env.example` to `app/.env.local`, with the publishable key that `npx supabase status` prints. Never commit the copies.

## Payments

Payments go through SSLCommerz. Put the sandbox `SSLCZ_STORE_ID` and `SSLCZ_STORE_PASSWORD` into `.env`. Without them drivers can only pay at the garage, and a garage can be booked only after its owner has allowed that (Edit garage, Price and spaces). After changing the keys, run `docker compose up -d` again. SSLCommerz reports each payment to `API_URL`, which it cannot reach on your own computer. The payment is still found there, because payment-service also asks SSLCommerz itself.

### Payments that need a person

Look at this list every day once real people pay. Each new entry is also an error in the log of payment-service, with the words "needs a person".

```sql
select * from payment.v_needs_person order by created_at;
```

- `payment`: SSLCommerz has money, but the amount is wrong, or it calls the payment risky. The booking was not confirmed. Look the `tran_id` up in the SSLCommerz panel, and return the money there. Then take it off the list: `update payment.payments set reviewed_at = now() where id = '...';`
- `refund`: SSLCommerz refused a refund, or its answer was lost. It is never sent again by itself, because the money may already be on its way. Look in the panel first.
  - The refund is there: `update payment.refunds set status = 'accepted', gateway_reference = '<its refund_ref_id>' where payment_id = '...';`
  - It is not there: `update payment.refunds set status = 'waiting' where payment_id = '...';` sends it again.

## Notifications and emails

notification-service writes the messages about bookings, reminds people, and sends the emails. While `SMTP_ADDR` is empty in `.env`, an email is only a line in its log. To send them, fill the four settings at the end of `.env.example` with those of any email service, and run `docker compose up -d` again. An email that fails is tried for about two hours. The ones that never went out:

```sql
select * from notify.emails where status = 'failed' order by created_at;
```

## Admins

There are no admin pages yet, only addresses of the API. Nobody can sign up as an admin. Make the first one in the SQL editor, from an account that exists, and sign in again:

```sql
update account.profiles set role = 'admin' where id = (select id from auth.users where email = '...');
```

| Address | What it does |
| --- | --- |
| `GET /v1/admin/accounts?q=` | People by name, email address or phone number. 50 at a time, `&after=<last id>` for more |
| `POST /v1/admin/accounts/{id}/suspend` | With `{"reason":"..."}`. The person cannot sign in again, and an owner's garages leave the search. `/restore` undoes it |
| `GET /v1/admin/garages?q=` | Garages by name, place or owner |
| `POST /v1/admin/garages/{id}/suspend` | With `{"reason":"..."}`. Bookings that exist stay. `/restore` undoes it |
| `GET /v1/admin/payments` | The payments that need a person |

Every change is recorded: `select * from account.admin_actions order by id desc;`

## Deployment

Vercel builds the website from `app/`: a merge to `main` updates the live site, and other branches get a preview address. Settings are in [app/vercel.json](app/vercel.json), and [app/api/index.js](app/api/index.js) starts the web server there. The Go services do not run on Vercel. GitHub Actions checks every pull request and every change on `main`. Vercel does not wait for those checks, so `main` must require them.

## Where things are

- [DEVELOPMENT_GUIDE.md](DEVELOPMENT_GUIDE.md): the build, step by step
- [progress.md](progress.md): what is done and what is waiting
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md): design, reasons and cost
- [docs/UI_GUIDE.md](docs/UI_GUIDE.md): interface rules
- `app/` is the website, `services/` the Go API, `supabase/` the database
