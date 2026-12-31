// The home page of a customer, the dashboard of an owner and the earnings, with the data of
// make-accounts.mjs. How a notification arrives is in garagepay.spec.ts, which makes a booking.
import type { Page } from '@playwright/test';

import { call } from './api';
import { customer, newCustomer, newOwner, searchOwner } from './pages';
import { expect, test } from './test';

test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, actionTimeout: 10_000 });

const link = (page: Page, name: string | RegExp) => page.getByRole('link', { name }).filter({ visible: true });
const heading = (page: Page, name: string | RegExp) => page.getByRole('heading', { name }).filter({ visible: true });
const taka = (amount: string) => `৳${Number(amount).toLocaleString('en-IN', { minimumFractionDigits: Number(amount) % 1 ? 2 : 0 })}`;
/** Fails unless the first is above the second. */
const above = async (page: Page, first: RegExp | string, second: RegExp | string) =>
  expect((await heading(page, first).first().boundingBox())!.y).toBeLessThan((await heading(page, second).first().boundingBox())!.y);

test('a guest searches from the home page', async ({ page }) => {
  await page.goto('/');
  await expect(heading(page, 'Garages near Dhaka')).toBeVisible();
  await page.getByRole('button', { name: 'Search near Dhaka. Change the place' }).click();
  await page.getByRole('dialog').getByRole('textbox').or(page.getByRole('dialog').getByRole('combobox')).first().fill('Ambarkhana');
  await page.getByRole('dialog').getByText('Ambarkhana', { exact: true }).first().click();
  await expect(heading(page, 'Garages near Ambarkhana')).toBeVisible();
  await expect(heading(page, 'Recommended parking')).toBeVisible();
  await link(page, 'Find parking').click();
  await expect(heading(page, 'Parking near Ambarkhana')).toBeVisible();
  expect(new URL(page.url()).pathname).toBe('/map');
});

test('"use my location" explains itself on the search page, before the browser asks', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: 'Search near Dhaka. Change the place' }).click();
  await page.getByRole('button', { name: 'Use my location' }).filter({ visible: true }).click();
  await expect.poll(() => new URL(page.url()).pathname).toBe('/map');
  await expect(page.getByRole('dialog').filter({ visible: true })).toBeVisible();
  await expect.poll(() => new URL(page.url()).search).toBe(''); // a reload does not ask again
});

test.describe('customer', () => {
  test.use({ storageState: customer });
  test('what needs the customer comes right after the search, and the numbers are those of the bookings', async ({ page }) => {
    const s = await call(customer, '/v1/bookings/summary');
    await page.goto('/');
    await expect(heading(page, 'Pay to keep your space')).toBeVisible();
    await above(page, 'Find parking near you.', 'Pay to keep your space');
    await above(page, 'Pay to keep your space', 'How was your parking?');
    await above(page, 'How was your parking?', /^Garages near/);
    await expect(link(page, `${s.active} Active bookings`)).toBeVisible();
    await expect(link(page, `${s.completed} Completed bookings`)).toBeVisible();
    await expect(link(page, `${s.to_review} Pending reviews`)).toBeVisible();
    await link(page, `${s.unpaid} Pending payments`).click();
    await expect.poll(() => page.url()).toMatch(/\/bookings\?tab=pending$/);
  });
});

test.describe('new customer', () => {
  test.use({ storageState: newCustomer });
  test('sees no empty numbers', async ({ page }) => {
    await page.goto('/');
    await expect(heading(page, /^Garages near/)).toBeVisible();
    await expect(page.getByText('Active bookings')).toHaveCount(0);
  });
});

test.describe('owner', () => {
  test.use({ storageState: searchOwner });
  test('sees what needs them first, and two sums that are never added', async ({ page }) => {
    const e = await call(searchOwner, '/v1/owner/earnings');
    await page.goto('/owner');
    await expect(heading(page, 'Needs you now')).toBeVisible();
    await above(page, 'Needs you now', 'Your garages in numbers');
    await above(page, 'Your garages in numbers', 'Earnings');
    await above(page, 'Earnings', 'Recent reviews');
    await link(page, 'See earnings').click();
    await expect(heading(page, 'Latest payments')).toBeVisible();
    const shown = page.getByRole('main').filter({ visible: true });
    await expect(shown).toContainText(taka(e.online));
    await expect(shown).toContainText(taka(e.at_garage));
    await expect(shown).toContainText('recorded by you');
    await expect(shown).not.toContainText(taka(String(Number(e.online) + Number(e.at_garage))));
  });
});

test.describe('new owner', () => {
  test.use({ storageState: newOwner });
  test('is asked to add a garage', async ({ page }) => {
    await page.goto('/owner');
    await link(page, 'Add a garage').click();
    await expect.poll(() => new URL(page.url()).pathname).toBe('/owner/garages/new');
  });
});
