import { useLocalSearchParams } from 'expo-router';

import { SignedInOnly } from '@/components/nav/SignedInOnly';
import { EmptyState } from '@/components/ui/Message';
import { Page } from '@/components/ui/Page';
import { keepInAddress } from '@/lib/address';

import { useBookings } from './api';
import { BookingCard } from './BookingCard';
import { BookingList } from './BookingList';
import { TabRow } from './TabRow';

// PRD 19.3
const tabs = [
  { value: 'all', label: 'All', status: '' },
  { value: 'pending', label: 'Pending payment', status: 'pending_payment' },
  { value: 'confirmed', label: 'Confirmed', status: 'confirmed' },
  { value: 'active', label: 'Active', status: 'in_progress' },
  { value: 'completed', label: 'Completed', status: 'completed' },
  { value: 'cancelled', label: 'Cancelled', status: 'cancelled' },
  { value: 'expired', label: 'Expired', status: 'expired' },
] as const;

export default function BookingsScreen() {
  return (
    <SignedInOnly title="Bookings" icon="calendar" text="Sign in to see your bookings.">
      <Mine />
    </SignedInOnly>
  );
}

function Mine() {
  const params = useLocalSearchParams<{ tab?: string }>();
  const tab = tabs.find((t) => t.value === params.tab) ?? tabs[0];
  const query = useBookings(tab.status);
  return (
    <Page title="Bookings">
      <TabRow label="Which bookings" tabs={tabs} value={tab.value} onChange={(value) => keepInAddress({ tab: value })} />
      <BookingList
        query={query}
        photos
        card={(b) => <BookingCard booking={b} />}
        empty={
          <EmptyState
            icon="calendar"
            title={tab.status ? `No ${tab.label.toLowerCase()} bookings` : 'No bookings yet'}
            text={tab.status ? undefined : 'Your bookings will show here.'}
            action={{ label: 'Find parking', href: '/map' }}
          />
        }
      />
    </Page>
  );
}
