import { StyleSheet, View } from 'react-native';

import { Card } from '@/components/ui/Card';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { Txt } from '@/components/ui/Txt';
import { formatBDT, formatDhaka } from '@/lib/format';
import { space } from '@/theme';

import { paymentText, shortId, timesOf, type OwnerBooking } from './api';
import { OwnerButtons } from './OwnerButtons';

/** The driver reads "Pay ৳90 at the garage", and the owner is the one who gets it. */
const ownerPaymentText = (b: OwnerBooking) => (b.payment_method === 'garage' && b.payment_status === 'pending' && (b.status === 'confirmed' || b.status === 'in_progress') ? 'The driver pays you' : paymentText(b));

function arrivalText(b: OwnerBooking) {
  if (b.no_show) return 'You did not record that the driver came, so the space was given free.';
  if (b.arrive_by) return `The space waits until ${formatDhaka(b.arrive_by, 'time')}. Press a button when the driver comes, or it is given free.`;
  return b.arrived ? 'The driver came.' : undefined;
}

/** A booking as the owner of the garage sees it, with the buttons that work now. `level` is that of its heading. */
export function OwnerCard({ booking: b, level = 2 }: { booking: OwnerBooking; level?: 2 | 3 }) {
  const arrival = arrivalText(b);
  return (
    <Card>
      <StatusBadge status={b.status} />
      <View>
        <Txt variant="cardTitle" headingLevel={level} numberOfLines={2}>
          {b.customer_name}
        </Txt>
        <Txt>{b.vehicle_number ?? 'No vehicle given'}</Txt>
      </View>
      <View>
        <Txt variant="label">{`${formatDhaka(b.start_time, 'date')}, ${timesOf(b)}`}</Txt>
        <Txt variant="small" color="neutralText" numberOfLines={2}>
          {b.garage_name}
        </Txt>
        <Txt variant="small" color="neutralText">{`Booking ID ${shortId(b.id)}`}</Txt>
      </View>
      <View style={styles.row}>
        <Txt variant="cardTitle">{formatBDT(b.total_price)}</Txt>
        <Txt variant="small" color="neutralText">
          {ownerPaymentText(b)}
        </Txt>
      </View>
      {arrival && <Txt variant="small">{arrival}</Txt>}
      <OwnerButtons booking={b} />
    </Card>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: space.sm },
});
