// Not an import, because this project has no types for Node.
// eslint-disable-next-line @typescript-eslint/no-require-imports
const { existsSync, readFileSync } = require('fs');

export type AuditPage = {
  name: string;
  path: string;
  /** Path of a saved sign-in, made with page.context().storageState(). */
  signedInAs?: string;
  /** The button that opens a sheet, which is then checked instead of the page. */
  tap?: string;
  /** A second button, in that sheet, that opens another sheet. */
  then?: string;
};

// Made by make-accounts.mjs. Run it before the audit.
export const customer = 'e2e/.auth/customer.json';
/** Has no vehicles and no bookings. */
export const newCustomer = 'e2e/.auth/newCustomer.json';
/** For tests that make bookings. Has one car. */
export const testCustomer = 'e2e/.auth/testCustomer.json';
/** For bookings that are paid at the garage. Has one car. */
export const garagePayer = (browser: string) => `e2e/.auth/garagePayer-${browser}.json`;
export const owner = 'e2e/.auth/owner.json';
/** Owns the garages of the search tests, one of them with many bookings. */
export const searchOwner = 'e2e/.auth/searchOwner.json';
/** Has no garages. */
export const newOwner = 'e2e/.auth/newOwner.json';
/** For tests that add garages, so that they do not change what the audit sees. */
export const testOwner = 'e2e/.auth/testOwner.json';
const data = 'e2e/.auth/data.json';
const none = 'run-make-accounts-first';
const { vehicle, garage, searched, bookings, fullDay } = existsSync(data)
  ? JSON.parse(readFileSync(data, 'utf8'))
  : { vehicle: none, garage: none, searched: {}, bookings: {}, fullDay: none };
/** The garages of the search tests, by name. */
export const garages: Record<string, string> = searched;
/** Where they are. */
export const sylhet = '/map?place=Ambarkhana&lat=24.90400&lng=91.87000';
/** Close enough that the map shows them apart. */
export const sylhetClose = `${sylhet}&radius=2000`;
const longNameText = 'Shahjalal Uposhahar Underground Parking Beside The Central Community Centre';
const longName = garages[longNameText];
const formSteps = [1, 2, 3, 4, 5, 6];

// Add every screen here in the step that builds it.
export const pages: AuditPage[] = [
  { name: 'home', path: '/' },
  { name: 'home-place', path: '/', tap: 'Search near Dhaka. Change the place' },
  { name: 'customer-home', path: '/', signedInAs: customer },
  { name: 'customer-home-none', path: '/', signedInAs: newCustomer },
  { name: 'search', path: '/map' },
  { name: 'search-list', path: sylhet },
  { name: 'search-map', path: `${sylhet}&view=map` },
  { name: 'search-pin', path: `${sylhetClose}&view=map`, tap: 'Ambarkhana Point Parking, ৳45.50 per hour, 3 spaces left' },
  { name: 'search-empty', path: '/map?place=Teknaf&lat=20.86000&lng=92.30000&radius=2000&max=5' },
  { name: 'search-place', path: sylhet, tap: 'Search near Ambarkhana. Change the place' },
  { name: 'search-filters', path: `${sylhet}&vehicle=suv&max=20000&free=1&sort=price`, tap: 'Filters (4)' },
  { name: 'search-location', path: sylhet, tap: 'Search near Ambarkhana. Change the place', then: 'Use my location' },
  { name: 'garage', path: `/garages/${longName}` },
  { name: 'reviews', path: `/garages/${longName}`, tap: 'View reviews' },
  { name: 'reviews-none', path: `/garages/${garages['Ambarkhana Point Parking']}`, tap: 'View reviews' },
  { name: 'reviews-map', path: `${sylhetClose}&view=map`, tap: 'Ambarkhana Point Parking, ৳45.50 per hour, 3 spaces left', then: 'View reviews' },
  { name: 'garage-gone', path: '/garages/00000000-0000-0000-0000-000000000000' },
  { name: 'book', path: `/garages/${longName}/book`, signedInAs: customer },
  { name: 'book-full', path: `/garages/${longName}/book?day=${fullDay}&from=10:30&to=11:30`, signedInAs: customer },
  { name: 'book-times', path: `/garages/${longName}/book?day=${fullDay}&from=09:00&to=10:00`, signedInAs: customer, tap: 'To: 10:00 AM' },
  { name: 'book-no-vehicle', path: `/garages/${longName}/book`, signedInAs: newCustomer },
  { name: 'book-garage', path: `/garages/${garages['Ambarkhana Point Parking']}/book?day=${fullDay}&from=10:00&to=12:00&pay=garage`, signedInAs: garagePayer('chromium') },
  { name: 'book-online-only', path: `/garages/${garages['Twin Garage East']}/book`, signedInAs: garagePayer('chromium') },
  { name: 'garage-online-only', path: `/garages/${garages['Twin Garage East']}` },
  { name: 'book-gone', path: '/garages/00000000-0000-0000-0000-000000000000/book', signedInAs: customer },
  { name: 'owner-search', path: sylhet.replace('/map', '/garages'), signedInAs: owner },
  { name: 'bookings', path: '/bookings' },
  { name: 'notifications', path: '/notifications' },
  { name: 'profile', path: '/profile' },
  { name: 'owner-dashboard', path: '/owner', signedInAs: searchOwner },
  { name: 'owner-dashboard-no-bookings', path: '/owner', signedInAs: owner },
  { name: 'owner-dashboard-none', path: '/owner', signedInAs: newOwner },
  { name: 'owner-notifications', path: '/owner/notifications', signedInAs: searchOwner },
  { name: 'owner-notifications-none', path: '/owner/notifications', signedInAs: newOwner },
  { name: 'owner-booking', path: `/owner/bookings/${bookings['garage-parked']}`, signedInAs: searchOwner },
  { name: 'owner-booking-missing', path: '/owner/bookings/00000000-0000-0000-0000-000000000000', signedInAs: searchOwner },
  { name: 'owner-garages', path: '/owner/garages', signedInAs: owner },
  { name: 'owner-garages-none', path: '/owner/garages', signedInAs: newOwner },
  ...formSteps.map((n) => ({ name: `garage-new-${n}`, path: `/owner/garages/new?step=${n}`, signedInAs: newOwner })),
  ...formSteps.map((n) => ({ name: `garage-edit-${n}`, path: `/owner/garages/${garage}/edit?step=${n}`, signedInAs: owner })),
  { name: 'garage-picker', path: '/owner/garages/new?step=3', signedInAs: newOwner, tap: 'Choose the location' },
  { name: 'garage-picker-placed', path: `/owner/garages/${garage}/edit?step=3`, signedInAs: owner, tap: 'Change the location' },
  { name: 'garage-districts', path: '/owner/garages/new?step=2', signedInAs: newOwner, tap: 'District: Choose' },
  { name: 'garage-missing', path: '/owner/garages/00000000-0000-0000-0000-000000000000/edit', signedInAs: owner },
  { name: 'owner-garages-rated', path: '/owner/garages', signedInAs: searchOwner },
  { name: 'owner-reviews', path: '/owner/garages', signedInAs: searchOwner, tap: `View reviews of ${longNameText}` },
  { name: 'owner-bookings', path: '/owner/bookings', signedInAs: searchOwner },
  { name: 'owner-bookings-active', path: '/owner/bookings?tab=active', signedInAs: searchOwner },
  { name: 'owner-bookings-received', path: '/owner/bookings?tab=active', signedInAs: searchOwner, tap: `Payment received from Customer For Tests, booking ${bookings['garage-parked']?.slice(0, 8).toUpperCase()}` },
  { name: 'owner-bookings-garage', path: `/owner/bookings?tab=past&garage=${longName}`, signedInAs: searchOwner },
  { name: 'owner-bookings-none', path: '/owner/bookings', signedInAs: newOwner },
  { name: 'owner-earnings', path: '/owner/earnings', signedInAs: searchOwner },
  { name: 'owner-earnings-none', path: '/owner/earnings', signedInAs: newOwner },
  { name: 'owner-profile', path: '/owner/profile', signedInAs: owner },
  { name: 'sign-in', path: '/sign-in' },
  { name: 'register', path: '/register' },
  { name: 'forgot-password', path: '/forgot-password' },
  { name: 'reset-password-no-link', path: '/reset-password' },
  { name: 'reset-password-old-link', path: '/reset-password#error=access_denied&error_code=otp_expired' },
  { name: 'confirm-no-link', path: '/confirm' },
  { name: 'confirm-old-link', path: '/confirm#error=access_denied&error_code=otp_expired' },
  { name: 'confirm-done', path: '/confirm', signedInAs: customer },
  { name: 'terms', path: '/terms' },
  { name: 'privacy', path: '/privacy' },
  { name: 'customer-bookings', path: '/bookings', signedInAs: customer },
  { name: 'customer-bookings-pending', path: '/bookings?tab=pending', signedInAs: customer },
  { name: 'customer-bookings-expired', path: '/bookings?tab=expired', signedInAs: customer },
  { name: 'customer-bookings-none', path: '/bookings', signedInAs: newCustomer },
  ...['pending', 'confirmed', 'active', 'completed', 'cancelled', 'expired'].map((state) => ({ name: `booking-${state}`, path: `/bookings/${bookings[state]}`, signedInAs: customer })),
  ...['waiting', 'unrecorded', 'no-show', 'paid'].map((state) => ({ name: `booking-garage-${state}`, path: `/bookings/${bookings[`garage-${state}`]}`, signedInAs: customer })),
  { name: 'booking-reviewed', path: `/bookings/${bookings['old-0']}`, signedInAs: customer },
  { name: 'customer-bookings-completed', path: '/bookings?tab=completed', signedInAs: customer },
  { name: 'review-write', path: `/bookings/${bookings.completed}`, signedInAs: customer, tap: `Write review of ${longNameText}` },
  { name: 'booking-cancel', path: `/bookings/${bookings.confirmed}`, signedInAs: customer, tap: `Cancel the booking at ${longNameText}` },
  { name: 'booking-pay', path: `/bookings/${bookings.pending}/pay`, signedInAs: customer },
  { name: 'booking-pay-over', path: `/bookings/${bookings.expired}/pay`, signedInAs: customer },
  ...['verifying', 'failed', 'held', 'booked', 'twice', 'late'].map((state) => ({ name: `payment-${state}`, path: `/payment/${bookings[`payment-${state}`]}`, signedInAs: customer })),
  { name: 'payment-left', path: `/payment/${bookings['payment-verifying']}?from=cancel`, signedInAs: customer },
  { name: 'payment-missing', path: '/payment/00000000-0000-0000-0000-000000000000', signedInAs: customer },
  { name: 'booking-missing', path: '/bookings/00000000-0000-0000-0000-000000000000', signedInAs: customer },
  { name: 'customer-notifications', path: '/notifications', signedInAs: customer },
  { name: 'customer-notifications-none', path: '/notifications', signedInAs: newCustomer },
  { name: 'customer-profile', path: '/profile', signedInAs: customer },
  { name: 'vehicles', path: '/vehicles', signedInAs: customer },
  { name: 'vehicle-new', path: '/vehicles/new', signedInAs: customer },
  { name: 'vehicle-edit', path: `/vehicles/${vehicle}`, signedInAs: customer },
  { name: 'vehicle-missing', path: '/vehicles/00000000-0000-0000-0000-000000000000', signedInAs: customer },
  { name: 'account-edit', path: '/account/edit', signedInAs: customer },
  { name: 'account-settings', path: '/account/settings', signedInAs: customer },
  { name: 'account-password', path: '/account/password', signedInAs: customer },
  { name: 'not-found', path: '/no-such-page' },
  // Needs a build made with EXPO_PUBLIC_SHOW_PARTS=1.
  { name: 'parts', path: '/dev/parts' },
];
