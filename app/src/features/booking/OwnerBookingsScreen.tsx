import { useLocalSearchParams } from 'expo-router';

import { EmptyState } from '@/components/ui/Message';
import { Page } from '@/components/ui/Page';
import { Select } from '@/components/ui/Select';
import { useGarages } from '@/features/garage/api';
import { keepInAddress } from '@/lib/address';

import { useOwnerBookings, type OwnerList } from './api';
import { BookingList } from './BookingList';
import { OwnerCard } from './OwnerCard';
import { TabRow } from './TabRow';

const tabs: { value: OwnerList; label: string; empty: string }[] = [
  { value: 'upcoming', label: 'Upcoming', empty: 'No upcoming bookings' },
  { value: 'active', label: 'Active', empty: 'Nobody is parked now' },
  { value: 'past', label: 'Past', empty: 'No past bookings' },
];

export default function OwnerBookingsScreen() {
  const params = useLocalSearchParams<{ tab?: string; garage?: string }>();
  const tab = tabs.find((t) => t.value === params.tab) ?? tabs[0];
  const { data: garages } = useGarages();
  const garage = garages?.find((g) => g.id === params.garage)?.id ?? '';
  // Until the garages are here, the address decides, so that nothing is loaded twice.
  const query = useOwnerBookings(tab.value, garages ? garage : (params.garage ?? ''));
  return (
    <Page title="Bookings">
      <TabRow label="Which bookings" tabs={tabs} value={tab.value} onChange={(value) => keepInAddress({ tab: value })} />
      {!!garages && garages.length > 1 && (
        <Select
          label="Garage"
          value={garage}
          onChange={(id) => keepInAddress({ garage: id })}
          options={[{ value: '', label: 'All garages' }, ...garages.map((g) => ({ value: g.id, label: g.name }))]}
        />
      )}
      <BookingList
        query={query}
        card={(b) => <OwnerCard booking={b} />}
        empty={<EmptyState icon="calendar" title={tab.empty} text={tab.value === 'upcoming' ? 'Bookings for your garages will show here.' : undefined} />}
      />
    </Page>
  );
}
