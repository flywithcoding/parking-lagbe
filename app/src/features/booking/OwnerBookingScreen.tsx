import { useLocalSearchParams, type Href } from 'expo-router';
import { View } from 'react-native';

import { EmptyState, ErrorState } from '@/components/ui/Message';
import { Page } from '@/components/ui/Page';
import { Loading, Skeleton } from '@/components/ui/Skeleton';
import { ApiError, errorText } from '@/lib/errors';

import { useOwnerBooking } from './api';
import { OwnerCard } from './OwnerCard';

const back = '/owner/bookings' as Href;

/** One booking of the owner's garages. Notifications and emails open it. */
export default function OwnerBookingScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const { data, error, refetch } = useOwnerBooking(id);
  const missing = error instanceof ApiError && error.status === 404;
  return (
    <Page title="Booking" back={back} narrow>
      {data && <OwnerCard booking={data} />}
      {!data && missing && <EmptyState icon="calendar" title="We could not find this booking" action={{ label: 'All bookings', href: back }} />}
      {!data && error && !missing && <ErrorState text={errorText(error)} onRetry={refetch} />}
      {!data && !error && (
        <Loading>
          <View>
            <Skeleton height={280} />
          </View>
        </Loading>
      )}
    </Page>
  );
}
