// Accounts from start to end, against the local Supabase, its mailbox and the API.
import { expect, test, type Browser, type Page } from '@playwright/test';

import { customer, owner } from './pages';

test.use({ viewport: { width: 390, height: 844 }, hasTouch: true });

const mailbox = process.env.MAILBOX_URL ?? 'http://127.0.0.1:54324';
const password = 'a-long-password';
let made = 0;
const newEmail = () => `web-${Date.now()}-${process.pid}-${++made}@example.com`;

const heading = (page: Page, name: string) => page.getByRole('heading', { level: 1, name, exact: true });
const button = (page: Page, name: string) => page.getByRole('button', { name, exact: true });
/** Earlier pages of a stack stay in the document, hidden. */
const field = (page: Page, label: string) => page.getByLabel(label, { exact: true }).filter({ visible: true });
const pathIs = (page: Page, path: string) => expect.poll(() => new URL(page.url()).pathname + new URL(page.url()).search).toBe(path);

/** The link in the newest email to this address, once `count` emails have arrived. */
async function link(email: string, count = 1): Promise<string> {
  let id = '';
  await expect
    .poll(async () => {
      const { messages } = await (await fetch(`${mailbox}/api/v1/search?query=${encodeURIComponent(`to:"${email}"`)}`)).json();
      id = messages[0]?.ID;
      return messages.length;
    }, { timeout: 15_000 })
    .toBe(count);
  const { HTML } = await (await fetch(`${mailbox}/api/v1/message/${id}`)).json();
  return /href="([^"]+)"/.exec(HTML)![1].replace(/&amp;/g, '&');
}

async function fillRegister(page: Page, email: string, role: 'Find parking' | 'Rent out my garage' = 'Find parking') {
  await button(page, role).click();
  await field(page, 'Full name').fill('Web Tester');
  await field(page, 'Email').fill(email);
  await field(page, 'Password').fill(password);
  await page.getByRole('checkbox').click();
  await button(page, 'Create account').click();
}

/** A new account, confirmed as if on another device. */
async function account(browser: Browser, page: Page, role?: 'Rent out my garage') {
  const email = newEmail();
  await page.goto('/register');
  await fillRegister(page, email, role);
  await expect(heading(page, 'Check your email')).toBeVisible();
  const other = await browser.newContext();
  const phone = await other.newPage();
  await phone.goto(await link(email));
  await expect(heading(phone, 'Email confirmed')).toBeVisible();
  expect(phone.url()).not.toContain('token'); // it would stay in the browser's history
  await other.close();
  return email;
}

async function signIn(page: Page, email: string, secret = password) {
  await field(page, 'Email').fill(email);
  await field(page, 'Password').fill(secret);
  await button(page, 'Sign in').click();
}

test('register, confirm on another device, sign in, reload and sign out', async ({ page, browser }) => {
  const email = await account(browser, page);
  await button(page, 'I have confirmed, sign in').click();
  await signIn(page, email);
  await pathIs(page, '/');

  await page.goto('/profile');
  await expect(page.getByText('Web Tester')).toBeVisible();
  await page.reload();
  await expect(page.getByText(email)).toBeVisible();

  await page.getByRole('link', { name: 'Settings' }).click();
  await button(page, 'Sign out').click();
  await page.getByRole('alertdialog').getByRole('button', { name: 'Sign out' }).click();
  await pathIs(page, '/sign-in');
  await expect(page.getByText('Please sign in again')).toHaveCount(0); // that is for a session that ended by itself
  await page.goto('/profile');
  await expect(page.getByText('You are not signed in')).toBeVisible();
});

test('an owner starts on the owner pages', async ({ page, browser }) => {
  const email = await account(browser, page, 'Rent out my garage');
  await page.goto('/sign-in');
  await signIn(page, email);
  await pathIs(page, '/owner');
  await page.goto('/');
  await pathIs(page, '/owner');
  await page.goto('/profile');
  await pathIs(page, '/owner/profile');
  await expect(page.getByRole('link', { name: 'My vehicles' })).toHaveCount(0);
});

test('sign-in returns to the same place, also through registration and the email', async ({ page, browser }) => {
  // What booking will do (step 8). The choices in the address must survive.
  const place = '/map?garage=7&start=2026-12-31T10:00&hours=2';
  await page.goto(`/sign-in?next=${encodeURIComponent(place)}`);
  await page.getByRole('link', { name: 'Create an account' }).click();
  await expect(heading(page, 'Create an account')).toBeVisible();
  const email = newEmail();
  await fillRegister(page, email);
  await expect(heading(page, 'Check your email')).toBeVisible();
  const other = await browser.newContext();
  const phone = await other.newPage();
  await phone.goto(await link(email));
  await button(phone, 'Continue').click();
  await expect.poll(() => new URL(phone.url()).searchParams.get('start')).toBe('2026-12-31T10:00');
  expect(new URL(phone.url()).pathname).toBe('/map');
  await other.close();

  await button(page, 'I have confirmed, sign in').click();
  await signIn(page, email);
  await expect.poll(() => new URL(page.url()).pathname).toBe('/map');
  expect(new URL(page.url()).searchParams.get('garage')).toBe('7');
  expect(new URL(page.url()).searchParams.get('hours')).toBe('2');
});

test('the messages of PRD 26.1, and a wrong or missing entry', async ({ page, browser }) => {
  const email = await account(browser, page);
  await page.goto('/sign-in');
  await signIn(page, email, 'not-the-password');
  await expect(page.getByRole('alert')).toHaveText('Email or password is incorrect');
  await expect(field(page, 'Email')).toHaveValue(email); // what was typed stays

  await page.goto('/register');
  await button(page, 'Create account').click();
  for (const message of ['Enter your name', 'Enter a valid email address', 'Use at least 8 characters', 'Please agree before you continue']) {
    await expect(page.getByText(message)).toBeVisible();
  }
  await fillRegister(page, email);
  await expect(page.getByText('This email is already registered')).toBeVisible();

  // Not confirmed yet: say so, and offer the link again.
  const late = newEmail();
  await page.goto('/register');
  await fillRegister(page, late);
  await expect(heading(page, 'Check your email')).toBeVisible();
  await page.goto('/sign-in');
  await signIn(page, late);
  await expect(heading(page, 'Confirm your email first')).toBeVisible();
  await page.waitForTimeout(1100); // the local limit is one email a second
  await button(page, 'Send the link again').click();
  await expect(page.getByText('We sent a new link')).toBeVisible();
  await page.goto(await link(late, 2));
  await expect(heading(page, 'Email confirmed')).toBeVisible();
});

test('reading the terms keeps what was typed', async ({ page }) => {
  await page.goto('/register');
  await field(page, 'Full name').fill('Web Tester');
  await page.getByRole('link', { name: 'Read the terms' }).click();
  await expect(heading(page, 'Terms')).toBeVisible();
  await button(page, 'Back').click();
  await expect(field(page, 'Full name')).toHaveValue('Web Tester');
});

test('signing out everywhere ends the session on another device', async ({ page, browser }) => {
  const email = await account(browser, page);
  const context = await browser.newContext({ baseURL: new URL(page.url()).origin });
  const other = await context.newPage();
  for (const p of [page, other]) {
    await p.goto('/sign-in?next=%2Faccount%2Fsettings');
    await signIn(p, email);
    await expect(heading(p, 'Settings')).toBeVisible();
  }
  await button(page, 'Sign out on all devices Use this if you lost a phone').click();
  await page.getByRole('alertdialog').getByRole('button', { name: 'Sign out' }).click();
  await pathIs(page, '/sign-in');
  // The other device notices when its access token runs out, at most an hour later.
  await other.evaluate(() => {
    const key = Object.keys(localStorage).find((k) => k.endsWith('-auth-token'))!;
    localStorage.setItem(key, JSON.stringify({ ...JSON.parse(localStorage.getItem(key)!), expires_at: 1 }));
  });
  await other.reload();
  await expect(other.getByText('Please sign in again')).toBeVisible();
  await context.close();
});

test('a link works once, and says so afterwards', async ({ page, browser }) => {
  const email = await account(browser, page);
  const used = await link(email);
  const context = await browser.newContext();
  const phone = await context.newPage();
  await phone.goto(used);
  await expect(phone.getByText('This link no longer works')).toBeVisible();
  await expect(phone.getByRole('link', { name: 'Go to sign in' })).toBeVisible();
  await context.close();
});

test('forgotten password, with the link opened on another device', async ({ page, browser }) => {
  const email = await account(browser, page);
  await page.waitForTimeout(1100);
  await page.goto('/sign-in');
  await page.getByRole('link', { name: 'Forgot password?' }).click();
  await expect(heading(page, 'Forgot password')).toBeVisible();
  await field(page, 'Email').fill(email);
  await button(page, 'Send the link').click();
  await expect(page.getByText('Check your email')).toBeVisible();

  const context = await browser.newContext();
  const phone = await context.newPage();
  const reset = await link(email, 2);
  await phone.goto(reset);
  await expect(heading(phone, 'Choose a new password')).toBeVisible();
  await expect(field(phone, 'New password')).toBeVisible();
  expect(phone.url()).not.toContain('access_token');
  await phone.reload(); // as phones do after a visit to a password manager
  await field(phone, 'New password').fill(password);
  await button(phone, 'Save password').click();
  await expect(phone.getByRole('alert')).toContainText('Choose a password that you have not used here before');
  await field(phone, 'New password').fill('another-long-password');
  await button(phone, 'Save password').click();
  await expect(heading(phone, 'Password changed')).toBeVisible();
  await button(phone, 'Continue').click();
  await pathIs(phone, '/');
  await phone.goto('/reset-password');
  await expect(phone.getByText('Open the link from your email')).toBeVisible();
  await context.close();

  await page.goto(reset);
  await expect(page.getByText('This link no longer works')).toBeVisible();
  await page.goto('/sign-in');
  await signIn(page, email);
  await expect(page.getByRole('alert')).toHaveText('Email or password is incorrect');
  await signIn(page, email, 'another-long-password');
  await pathIs(page, '/');
});

test('a session that has ended returns to sign-in, and then to the same page', async ({ page, browser }) => {
  const email = await account(browser, page);
  await page.goto('/sign-in');
  await signIn(page, email);
  await pathIs(page, '/');
  // The access token has run out and the server no longer knows the session.
  const spoil = () =>
    page.evaluate(() => {
      const key = Object.keys(localStorage).find((k) => k.endsWith('-auth-token'))!;
      const s = JSON.parse(localStorage.getItem(key)!);
      localStorage.setItem(key, JSON.stringify({ ...s, expires_at: 1, refresh_token: 'gone' }));
    });
  for (const path of ['/vehicles', '/profile']) {
    await spoil();
    await page.goto(path);
    await pathIs(page, `/sign-in?next=${encodeURIComponent(path)}`);
    await expect(page.getByText('Please sign in again')).toBeVisible();
    await signIn(page, email);
    await pathIs(page, path);
  }

  // The service refuses the token while the page is open, and a fresh one does not help.
  await page.route('**/v1/vehicles', (r) => r.fulfill({ status: 401, json: { code: 'unauthenticated', message: 'Please sign in again' }, headers: { 'Access-Control-Allow-Origin': '*' } }));
  await page.getByRole('link', { name: 'My vehicles' }).click();
  await expect(page.getByText('Please sign in again')).toBeVisible();
  await pathIs(page, '/sign-in?next=%2Fvehicles');
});

test('only a path on this site is followed after sign-in', async ({ page, browser }) => {
  const email = await account(browser, page);
  const origin = new URL(page.url()).origin;
  for (const bad of ['https://evil.example', '//evil.example', '/\\evil.example', 'javascript:alert(1)']) {
    const context = await browser.newContext({ baseURL: origin });
    const p = await context.newPage();
    await p.goto(`/sign-in?next=${encodeURIComponent(bad)}`);
    await signIn(p, email);
    await expect.poll(() => p.url()).toBe(`${origin}/`);
    await context.close();
  }
});

test('a sign-in in the address works only on the pages for email links', async ({ page, browser }) => {
  const email = await account(browser, page);
  await page.goto('/sign-in');
  await signIn(page, email);
  await pathIs(page, '/');
  const tokens = await page.evaluate(() => JSON.parse(localStorage.getItem(Object.keys(localStorage).find((k) => k.endsWith('-auth-token'))!)!));
  const context = await browser.newContext({ baseURL: new URL(page.url()).origin });
  const victim = await context.newPage();
  await victim.goto(`/profile#access_token=${tokens.access_token}&refresh_token=${tokens.refresh_token}&expires_in=3600&token_type=bearer`);
  await expect(victim.getByText('You are not signed in')).toBeVisible();
  await context.close();
});

test.describe('customer', () => {
  test.use({ storageState: customer });

  test('is sent away from owner pages, with the reason', async ({ page }) => {
    for (const path of ['/owner', '/owner/garages', '/owner/earnings']) {
      await page.goto(path);
      await pathIs(page, '/');
      await expect(page.getByText('You do not have permission to access this page')).toBeVisible();
      await expect(heading(page, 'Find parking near you.')).toBeVisible();
    }
  });

  test('never sees the sign-in page while a page loads', async ({ page }) => {
    await page.addInitScript(() => {
      const w = window as unknown as { seen: string[] };
      w.seen = [];
      new MutationObserver(() => document.querySelectorAll('h1,[aria-level="1"]').forEach((h) => w.seen.push(h.textContent!))).observe(document, { childList: true, subtree: true, characterData: true });
    });
    for (const path of ['/profile', '/vehicles', '/account/settings']) {
      await page.goto(path);
      await expect(page.locator('[aria-busy=true]')).toHaveCount(0);
      await pathIs(page, path);
      const seen = await page.evaluate(() => (window as unknown as { seen: string[] }).seen);
      expect(seen.length).toBeGreaterThan(0);
      expect(seen).not.toContain('Sign in');
      expect(await page.evaluate(() => document.body.innerText)).not.toContain('not signed in');
    }
    await page.goto('/sign-in');
    await pathIs(page, '/');
  });
});

test.describe('owner', () => {
  test.use({ storageState: owner });

  test('is sent away from customer pages', async ({ page }) => {
    for (const path of ['/vehicles', '/bookings']) {
      await page.goto(path);
      await pathIs(page, '/owner');
      await expect(page.getByText('You do not have permission to access this page')).toBeVisible();
    }
  });
});

test('guests can look around, and are asked to sign in for the rest', async ({ page }) => {
  for (const path of ['/', '/map']) {
    await page.goto(path);
    await expect(page.locator('[aria-busy=true]')).toHaveCount(0);
    await pathIs(page, path);
  }
  for (const path of ['/vehicles/new', '/account/edit', '/owner/garages']) {
    await page.goto(path);
    await pathIs(page, `/sign-in?next=${encodeURIComponent(path)}`);
    await expect(page.getByText('Please sign in again')).toHaveCount(0);
  }
});

test('profile, vehicles and password, and nothing stays for the next person', async ({ page, browser }) => {
  const second = await account(browser, page);
  const email = await account(browser, page);
  await page.goto('/sign-in');
  await signIn(page, email);
  await pathIs(page, '/');

  await page.getByRole('link', { name: 'Profile', exact: true }).click();
  await page.getByRole('link', { name: 'Edit profile' }).click();
  await field(page, 'Full name').fill('Rahima Khatun');
  await field(page, 'Mobile number (optional)').fill('12345');
  await button(page, 'Save').click();
  await expect(page.getByText('Enter a Bangladeshi mobile number')).toBeVisible();
  await field(page, 'Mobile number (optional)').fill('+880 1712 345678');
  await button(page, 'Save').click();
  await pathIs(page, '/profile');
  await expect(page.getByText('Rahima Khatun')).toBeVisible();
  await expect(page.getByText('01712-345678')).toBeVisible();

  await page.getByRole('link', { name: 'My vehicles' }).click();
  await page.getByRole('link', { name: 'Add a vehicle' }).click();
  await button(page, 'Motorcycle').click();
  await field(page, 'Registration number').fill('dhaka metro-la 11-2233');
  await field(page, 'Brand (optional)').fill('Honda');
  await field(page, 'Brand (optional)').press('Enter');
  await pathIs(page, '/vehicles');
  await expect(page.getByText('DHAKA METRO-LA 11-2233')).toBeVisible();
  await expect(page.getByText('Motorcycle, Honda')).toBeVisible();

  await page.getByRole('link', { name: 'Add a vehicle' }).click();
  await field(page, 'Registration number').fill('Dhaka Metro-La 11-2233');
  await button(page, 'Add vehicle').click();
  await expect(page.getByText('This vehicle is already on your account')).toBeVisible();
  await button(page, 'Back').click();

  await page.getByRole('link', { name: /11-2233/ }).click();
  await field(page, 'Model (optional)').fill('CB Hornet');
  await button(page, 'Save').click();
  await expect(page.getByText('Motorcycle, Honda CB Hornet')).toBeVisible();
  await page.getByRole('link', { name: /11-2233/ }).click();
  await expect(field(page, 'Model (optional)')).toHaveValue('CB Hornet');
  await button(page, 'Delete vehicle').click();
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete vehicle' }).click();
  await expect(page.getByText('No vehicles yet')).toBeVisible();
  await pathIs(page, '/vehicles');

  await page.goto('/account/password');
  await field(page, 'Current password').fill('wrong-password');
  await field(page, 'New password').fill('a-newer-password');
  await button(page, 'Save password').click();
  await expect(page.getByText('This is not your current password')).toBeVisible();
  await field(page, 'Current password').fill(password);
  await button(page, 'Save password').click();
  await expect(page.getByText('Password changed')).toBeVisible();
  await pathIs(page, '/account/settings');

  // The next person on this phone, without a reload in between.
  await button(page, 'Sign out').click();
  await page.getByRole('alertdialog').getByRole('button', { name: 'Sign out' }).click();
  await pathIs(page, '/sign-in');
  await signIn(page, second);
  await pathIs(page, '/');
  const names: string[] = [];
  await page.exposeFunction('sawName', (n: string) => names.push(n));
  await page.evaluate(() => {
    new MutationObserver(() => {
      if (document.body.innerText.includes('Rahima')) (window as unknown as { sawName: (n: string) => void }).sawName('Rahima');
    }).observe(document.body, { childList: true, subtree: true });
  });
  await page.getByRole('link', { name: 'Profile', exact: true }).click();
  await expect(page.getByText('Web Tester')).toBeVisible();
  expect(names).toEqual([]);
});
