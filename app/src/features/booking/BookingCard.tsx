import type { Href } from 'expo-router';
import { StyleSheet, View } from 'react-native';

import { Photo } from '@/components/browser/Photo';
import { Button } from '@/components/ui/Button';
import { Card } from '@/components/ui/Card';
import { StatusBadge } from '@/components/ui/StatusBadge';
import { Tap } from '@/components/ui/Tap';
import { Txt } from '@/components/ui/Txt';
import { photoUrl } from '@/features/garage/photo';
import { canReview } from '@/features/review/api';
import { Stars } from '@/features/review/Stars';
import { WriteReview } from '@/features/review/WriteReview';
import { formatBDT, formatDhaka } from '@/lib/format';
import { space } from '@/theme';

import { canCancel, paymentText, shortId, timesOf, type Booking } from './api';
import { CancelButton } from './CancelButton';

/** A booking of the customer, with what they can do about it (PRD 19.3). `level` is that of its heading. */
export function BookingCard({ booking: b, level = 2 }: { booking: Booking; level?: 2 | 3 }) {
  const page = `/bookings/${b.id}` as Href;
  const pending = b.status === 'pending_payment';
  return (
    <Card>
      <Tap href={page} style={styles.top}>
        <Photo src={b.image_path ? photoUrl(b.image_path, 'small') : undefined} alt="" square={88} />
        <View style={styles.words}>
          <Txt variant="cardTitle" headingLevel={level} numberOfLines={2}>
            {b.garage_name}
          </Txt>
          <Txt variant="small">{formatDhaka(b.start_time, 'date')}</Txt>
          <Txt variant="small">{timesOf(b)}</Txt>
          <Txt variant="small" color="neutralText">{`Booking ID ${shortId(b.id)}`}</Txt>
        </View>
      </Tap>
      <View style={styles.row}>
        <StatusBadge status={b.status} />
        <Txt variant="cardTitle">{formatBDT(b.total_price)}</Txt>
      </View>
      <Txt variant="small" color={pending ? 'warningText' : 'neutralText'}>
        {pending ? `${paymentText(b)}. Pay by ${formatDhaka(b.payment_deadline, 'time')}` : [paymentText(b), b.arrive_by && `Be there by ${formatDhaka(b.arrive_by, 'time')}`, b.review_rating !== null ? 'Review submitted' : canReview(b) && 'Review pending'].filter(Boolean).join('. ')}
      </Txt>
      {b.review_rating !== null && <Stars rating={b.review_rating} />}
      <View style={styles.buttons}>
        {pending ? (
          <Button label="Pay" aria={`Pay for the booking at ${b.garage_name}`} href={`${page}/pay` as Href} />
        ) : (
          <Button label="View details" aria={`View details of the booking at ${b.garage_name}`} variant="secondary" href={page} />
        )}
        {canReview(b) && <WriteReview booking={b} />}
        {canCancel(b) && <CancelButton booking={b} />}
        {b.status === 'expired' && <Button label="Book again" aria={`Book again at ${b.garage_name}`} variant="plain" href={`/garages/${b.garage_id}` as Href} />}
      </View>
    </Card>
  );
}

const styles = StyleSheet.create({
  top: { flexDirection: 'row', alignItems: 'flex-start', gap: space.md },
  words: { flex: 1, minWidth: 0 },
  row: { flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: space.sm },
  buttons: { flexDirection: 'row', flexWrap: 'wrap', gap: space.sm, paddingTop: space.xs },
});
