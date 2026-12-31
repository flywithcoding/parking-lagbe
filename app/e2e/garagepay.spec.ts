// Booking now and paying at the garage, as the driver and as the owner, against the local API
// with its sweep. It also passes when the services run without the keys of SSLCommerz.
import type { Browser, Page } from '@playwright/test';

import { call, findCard, makeGarage, sql, userOf } from './api';
import { garagePayer, testOwner } from './pages';
import { expect, test } from './test';

// One after another: a driver has only one such booking at a time.
test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, actionTimeout: 10_000, storageState: async ({ browserName }, use) => use(garagePayer(browserName)) });

type Made = { id: string; name: string };
const garage = (change = {}): Promise<Made> => makeGarage({ vehicle_type: 'car', total_spaces: 3, pay_at_garage: true, ...change });
const button = (page: Page, name: string | RegExp) => page.getByRole('button', { name, exact: true }).filter({ visible: true });
const text = (page: Page, words: string | RegExp) => page.getByText(words, { exact: true }).filter({ visible: true }).first();
const title = (page: Page, name: string) => expect(page.getByRole('heading', { level: 1, name, exact: true }).filter({ visible: true })).toBeVisible({ timeout: 20_000 });

const day = new Date(Date.now() + 6 * 3_600_000 + 2 * 86_400_000).toISOString().slice(0, 10);
const at = (time: string) => `${day}T${time}:00+06:00`;
const form = (g: Made, from: string, to: string) => `/garages/${g.id}/book?day=${day}&from=${from}&to=${to}`;
const book = (as: string, g: Made): Promise<Made> =>
  call(as, '/v1/bookings', { method: 'POST', key: crypto.randomUUID(), body: { garage_id: g.id, start_time: at('10:00'), end_time: at('11:00'), payment_method: 'garage' } });
/** Only time can do this, so the rules are off for that moment. */
const change = (where: string, set: string) => sql(`alter table booking.bookings disable trigger user; update booking.bookings set ${set} where ${where}; alter table booking.bookings enable trigger user;`);
const started = (b: Made, ago: string) => change(`id = '${b.id}'`, `start_time = now() - interval '${ago}', end_time = now() - interval '${ago}' + interval '1 hour', payment_deadline = now() - interval '${ago}'`);
const paidOnline = async (g: Made, as: string): Promise<boolean> =>
  (await call(as, `/v1/bookings/quote?${new URLSearchParams({ garage_id: g.id, from: at('10:00'), to: at('11:00') })}`)).pay_online;

test.beforeEach(({ browserName }) => {
  const mine = `user_id = '${userOf(garagePayer(browserName))}'`;
  change(`${mine} and status in ('confirmed', 'in_progress', 'pending_payment')`, `status = 'cancelled'`);
  change(`${mine} and no_show_at is not null`, 'no_show_at = null');
});

async function asOwner(browser: Browser, path: string) {
  const context = await browser.newContext({ storageState: testOwner, viewport: { width: 390, height: 844 }, hasTouch: true, baseURL: test.info().project.use.baseURL });
  const page = await context.newPage();
  await page.goto(path);
  return page;
}

test('book, park, be recorded, and write a review', async ({ page, browser, browserName }) => {
  test.setTimeout(90_000); // the service moves bookings along every 15 seconds, and this waits for it twice
  const me = garagePayer(browserName);
  const g = await garage();
  const online = await paidOnline(g, me);
  await page.goto(`/garages/${g.id}?day=${day}&from=10:00&to=11:00`);
  await expect(text(page, online ? 'Pay online, or at the garage' : 'Pay at the garage: cash, bKash or Nagad')).toBeVisible();
  await page.getByRole('link', { name: 'Book now' }).filter({ visible: true }).click();
  await title(page, 'Book parking');
  if (online) {
    await expect(button(page, 'Pay now')).toHaveAttribute('aria-pressed', 'true');
    await button(page, 'Pay at the garage').click();
    await expect.poll(() => new URL(page.url()).searchParams.get('pay')).toBe('garage');
  } else {
    await expect(text(page, 'Online payment is not available now. You pay at the garage.')).toBeVisible();
    await expect(button(page, 'Pay now')).toHaveCount(0);
  }
  await expect(text(page, 'Pay ৳45.50 to the owner with cash, bKash or Nagad. Be there by 10:30 AM, or the space is given to someone else. You can cancel free until your time starts.')).toBeVisible();
  await button(page, 'Confirm booking').click();

  await title(page, 'Your space is booked');
  const id = new URL(page.url()).pathname.split('/')[2];
  await expect(text(page, 'Pay ৳45.50 at the garage')).toBeVisible();
  await expect(page.getByRole('timer')).toHaveCount(0);
  await expect(page.getByRole('link', { name: 'Pay now' })).toHaveCount(0);

  // Another one has to wait, or to be paid online.
  const other = await page.context().newPage();
  await other.goto(form(g, '14:00', '15:00'));
  await expect(text(other, /^You already have a booking to pay at a garage\./)).toBeVisible();
  await expect(button(other, 'Pay at the garage')).toHaveCount(0);
  await (online ? expect(button(other, 'Confirm booking')).toBeEnabled() : expect(button(other, 'Confirm booking')).toBeDisabled());
  await other.close();

  const b = { id, name: g.name };
  started(b, '10 minutes');
  await title(page, 'Your space is waiting'); // the page hears of it
  const theirs = await asOwner(browser, `/owner/bookings?tab=active&garage=${g.id}`);
  await expect(text(theirs, 'The driver pays you')).toBeVisible();
  await expect(text(theirs, /^The space waits until .* Press a button when the driver comes, or it is given free\.$/)).toBeVisible();
  await theirs.screenshot({ path: `e2e/shots/${browserName}/flow-owner-waiting.png` });
  await page.screenshot({ path: `e2e/shots/${browserName}/flow-driver-waiting.png` });
  await button(theirs, /^Driver is here: /).click();
  await expect(text(theirs, /^Recorded: .* is here$/)).toBeVisible();
  await expect(button(theirs, /^Driver is here: /)).toHaveCount(0);
  await title(page, 'You are parked now');
  await expect(text(page, 'Pay ৳45.50 at the garage')).toBeVisible();

  // It asks first, and names the amount.
  await button(theirs, /^Payment received from /).click();
  const dialog = theirs.getByRole('alertdialog', { name: 'Did you receive ৳45.50?' });
  await dialog.getByRole('button', { name: 'Go back' }).click();
  await expect(dialog).toHaveCount(0);
  const stateOf = () => sql(`select status || '/' || payment_status from booking.bookings where id = '${id}'`);
  expect(stateOf()).toBe('in_progress/pending');
  await button(theirs, /^Payment received from /).click();
  await dialog.getByRole('button', { name: 'Yes, I received ৳45.50' }).dblclick();
  await expect(text(theirs, 'Recorded: ৳45.50 received')).toBeVisible();
  await expect(button(theirs, /^Payment received from /)).toHaveCount(0);
  await theirs.context().close();
  await expect(text(page, 'Paid at the garage')).toBeVisible();
  expect(stateOf()).toBe('in_progress/paid_at_garage');

  started(b, '2 hours');
  await title(page, 'Completed booking');
  await button(page, `Write review of ${g.name}`).click();
  await page.getByRole('radio', { name: '5 stars, Excellent' }).check();
  await button(page, 'Submit review').click();
  await expect(text(page, 'Review submitted')).toBeVisible();
  expect(sql(`select count(*) from payment.payments where booking_id = '${id}'`)).toBe('0');
});

test('both hear of a booking while the website is open, and the owner records it from the dashboard', async ({ page, browser, browserName }) => {
  test.setTimeout(60_000);
  const me = garagePayer(browserName);
  const g = await garage();
  const link = (p: Page, name: string | RegExp) => p.getByRole('link', { name }).filter({ visible: true });
  const connected = (p: Page) => p.waitForEvent('websocket').then((socket) => socket.waitForEvent('framereceived', { predicate: (f) => String(f.payload).includes('"status":"ok"') }));

  // Everything from before is read, so that a dot can only come from the new booking.
  for (const as of [me, testOwner]) {
    const [last] = (await call(as, '/v1/notifications')).notifications;
    if (last) await call(as, '/v1/notifications/read', { method: 'POST', body: { last: last.id } });
  }
  const mine = connected(page);
  await page.goto('/');
  await mine;
  await expect(link(page, /^Notifications$/)).toBeVisible();
  const theirs = await asOwner(browser, '/owner');
  await expect(link(theirs, /^Notifications/)).toBeVisible();
  await theirs.waitForTimeout(1500); // for its connection

  const b = await book(me, g);
  // Without the push the pages ask only once a minute.
  await expect(link(page, 'Notifications, unread')).toBeVisible({ timeout: 15_000 });
  await expect(link(theirs, /^Notifications, \d+ unread$/)).toBeVisible({ timeout: 15_000 });
  await expect(link(theirs, 'Dashboard, unread')).toBeVisible();

  await link(page, 'Notifications, unread').click();
  await title(page, 'Notifications');
  await link(page, /Your parking is booked Unread/).first().click();
  await title(page, 'Your space is booked');
  expect(new URL(page.url()).pathname).toBe(`/bookings/${b.id}`);
  await page.goBack();
  await expect(link(page, /^Notifications$/)).toBeVisible(); // opening it was reading it

  // Other tests book with this owner at the same time, so only the message about this garage counts.
  await link(theirs, /^Notifications, \d+ unread$/).click();
  const message = link(theirs, /^New booking/).filter({ hasText: g.name });
  await expect(message.getByRole('img', { name: 'Unread' })).toBeVisible({ timeout: 15_000 });
  await button(theirs, 'Mark all as read').click();
  await expect(message.getByRole('img', { name: 'Unread' })).toHaveCount(0);
  await message.click();
  await title(theirs, 'Booking');
  expect(new URL(theirs.url()).pathname).toBe(`/owner/bookings/${b.id}`);
  await expect(text(theirs, 'The driver pays you')).toBeVisible();

  started({ id: b.id, name: g.name }, '10 minutes');
  await theirs.goto('/owner');
  await expect(theirs.getByRole('heading', { name: 'Needs you now' }).filter({ visible: true })).toBeVisible();
  const card = theirs.locator('[data-grid] > div').filter({ hasText: g.name });
  await card.getByRole('button', { name: /^Payment received from / }).click();
  await theirs.getByRole('button', { name: 'Yes, I received ৳45.50' }).click();
  await expect(card).toHaveCount(0, { timeout: 15_000 });
  const { garages } = await call(testOwner, '/v1/owner/earnings');
  expect(garages.find((e: { garage_id: string }) => e.garage_id === g.id)).toMatchObject({ at_garage: '45.50', garage_payments: 1, online: '0.00', online_payments: 0 });
  await theirs.context().close();
});

test('nobody came: the space is given back, and the owner can correct it', async ({ page, browser, browserName }) => {
  test.setTimeout(60_000);
  const me = garagePayer(browserName);
  const g = await garage();
  const b = await book(me, g);
  await page.goto(`/bookings/${b.id}`);
  await title(page, 'Your space is booked');
  started(b, '31 minutes');
  await title(page, 'Your space was given back');
  await expect(text(page, /^The owner did not record that you came/)).toBeVisible();
  await expect(text(page, 'Not paid')).toBeVisible();

  const theirs = await asOwner(browser, `/owner/bookings?tab=past&garage=${g.id}`);
  await expect(text(theirs, 'You did not record that the driver came, so the space was given free.')).toBeVisible();
  await button(theirs, /^Driver is here: /).click();
  await title(page, 'You are parked now');
  await theirs.context().close();
});

test('after two missed bookings only online payment is left', async ({ page, browserName }) => {
  const me = garagePayer(browserName);
  const g = await garage();
  const online = await paidOnline(g, me);
  for (let i = 0; i < 2; i++) {
    const b = await book(me, g);
    change(`id = '${b.id}'`, `status = 'expired', no_show_at = now()`);
  }
  await page.goto(`${form(g, '14:00', '15:00')}&pay=garage`);
  await expect(text(page, online ? 'You missed 2 bookings, so you can only pay online for now.' : 'You missed 2 bookings, so you can only pay online for now. Online payment is not available yet.')).toBeVisible();
  if (!online) return void (await expect(button(page, 'Confirm booking')).toBeDisabled());
  await button(page, 'Confirm booking').click();
  await title(page, 'Pay to keep your space');
});

test('cancelling is free, and the payment page says where to pay', async ({ page, browserName }) => {
  const g = await garage();
  const b = await book(garagePayer(browserName), g);
  await page.goto(`/bookings/${b.id}/pay`);
  await expect(text(page, 'You pay for this booking at the garage')).toBeVisible();
  await page.goto('/bookings?tab=confirmed');
  const card = page.locator('[data-grid] > div').filter({ hasText: g.name });
  await findCard(page, card);
  await expect(card).toContainText('Pay ৳45.50 at the garage. Be there by 10:30 AM');
  await card.getByRole('button', { name: `Cancel the booking at ${g.name}` }).click();
  await expect(page.getByRole('alertdialog')).toContainText('You have not paid anything.');
  await button(page, 'Cancel booking').click();
  await expect(text(page, 'Booking cancelled')).toBeVisible();
});

test('a garage without payment on the spot, when nobody can pay online', async ({ page, browserName }) => {
  const g = await garage({ pay_at_garage: false });
  // What the services answer without the keys of SSLCommerz. The run without keys needs no help here.
  for (const path of [`**/v1/garages/${g.id}?*`, '**/v1/bookings/quote?*']) {
    await page.route(path, async (route) => {
      const res = await route.fetch();
      await route.fulfill({ response: res, json: { ...(await res.json()), pay_online: false } });
    });
  }
  const none = 'This garage cannot be booked now. It takes only online payment, and that is not available yet.';
  await page.goto(`/garages/${g.id}?day=${day}&from=10:00&to=11:00`);
  await expect(text(page, none)).toBeVisible();
  await expect(button(page, 'Book now')).toBeDisabled();
  await page.screenshot({ path: `e2e/shots/${browserName}/flow-cannot-pay.png` });
  await page.goto(form(g, '10:00', '11:00'));
  await expect(text(page, none)).toBeVisible();
  await expect(button(page, 'Confirm booking')).toBeDisabled();
});

test.describe('the owner', () => {
  test.use({ storageState: testOwner });
  test('turns it on for a garage', async ({ page }) => {
    const g = await garage({ pay_at_garage: false });
    await page.goto(`/owner/garages/${g.id}/edit?step=4`);
    const box = page.getByRole('checkbox', { name: 'Drivers can pay me at the garage' });
    await expect(box).not.toBeChecked();
    await box.click();
    await expect(box).toBeChecked();
    await button(page, 'Save').click();
    await expect.poll(() => sql(`select pay_at_garage from garage.garages where id = '${g.id}'`)).toBe('t');
  });
});
