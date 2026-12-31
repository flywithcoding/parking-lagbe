import type { Href } from 'expo-router';
import { StyleSheet, View } from 'react-native';

import { Icon, type IconName } from '@/components/browser/Icon';
import { Button } from '@/components/ui/Button';
import { Rows } from '@/components/ui/ListRow';
import { EmptyState, ErrorState } from '@/components/ui/Message';
import { Page } from '@/components/ui/Page';
import { Loading, Skeleton } from '@/components/ui/Skeleton';
import { Tap } from '@/components/ui/Tap';
import { Txt } from '@/components/ui/Txt';
import { errorText } from '@/lib/errors';
import { formatDhaka } from '@/lib/format';
import { toast } from '@/lib/toast';
import { changeMotion } from '@/lib/web';
import { colors, radius, space } from '@/theme';

import { useNotifications, useRead, useUnread, type Notification } from './api';

const icons: Record<string, IconName> = {
  booking_confirmed: 'circle-check',
  booking_cancelled: 'circle-x',
  booking_expired: 'clock',
  no_show: 'triangle-alert',
  review: 'star',
  refunded: 'wallet',
  money_back: 'wallet',
  payment_due: 'clock',
  starts_soon: 'clock',
  ends_soon: 'clock',
  new_booking: 'calendar',
  record_arrival: 'car',
};

/** For customers and owners. `bookings` is where a booking opens, and `back` is for people without a tab for this page. */
export function NotificationsScreen({ bookings, back }: { bookings: '/bookings' | '/owner/bookings'; back?: Href }) {
  const { data, error, refetch, hasNextPage, fetchNextPage } = useNotifications();
  const unread = useUnread();
  const read = useRead();
  const all = data?.pages.flatMap((p) => p.notifications) ?? [];

  async function readAll() {
    try {
      await read.mutateAsync({ id: all[0].id, upTo: true });
    } catch (e) {
      toast.error(errorText(e));
    }
  }

  return (
    <Page title="Notifications" back={back} narrow={720}>
      {!data && error && <ErrorState text={errorText(error)} onRetry={refetch} />}
      {!data && !error && (
        <Loading>
          <Rows>
            {[1, 2, 3].map((n) => (
              <View key={n} style={styles.waiting}>
                <Skeleton width="60%" height={20} />
                <Skeleton height={36} />
              </View>
            ))}
          </Rows>
        </Loading>
      )}
      {data && !all.length && <EmptyState icon="bell" title="No notifications yet" text="News about your bookings will show here." />}
      {all.length > 0 && (
        <>
          {unread > 0 && <Button label="Mark all as read" variant="secondary" icon="check" onPress={readAll} />}
          <Rows>
            {all.map((n) => (
              // Opening the booking counts as reading. If saving that fails, the dot simply stays.
              <Row key={n.id} notification={n} href={n.booking_id ? (`${bookings}/${n.booking_id}` as Href) : undefined} onPress={() => !n.is_read && read.mutate({ id: n.id })} />
            ))}
          </Rows>
          {hasNextPage && <Button label="Show more" variant="secondary" full onPress={() => fetchNextPage()} />}
        </>
      )}
    </Page>
  );
}

function Row({ notification: n, href, onPress }: { notification: Notification; href?: Href; onPress: () => void }) {
  return (
    <Tap href={href} onPress={onPress} style={({ pressed }) => [styles.row, !n.is_read && styles.unread, pressed && styles.pressed, changeMotion]}>
      <Icon name={icons[n.type.replace(/^owner_/, '')] ?? 'bell'} color="deepPurple" />
      <View style={styles.words}>
        <View style={styles.top}>
          <Txt variant="cardTitle" style={styles.title}>
            {n.title}
          </Txt>
          {!n.is_read && <View role="img" aria-label="Unread" style={styles.dot} />}
        </View>
        <Txt variant="small">{n.message}</Txt>
        <Txt variant="small" color="neutralText">
          {formatDhaka(n.created_at)}
        </Txt>
      </View>
    </Tap>
  );
}

const styles = StyleSheet.create({
  waiting: { gap: space.sm, padding: space.md },
  row: { minHeight: 56, flexDirection: 'row', gap: space.md, padding: space.md, borderRadius: radius.md },
  unread: { backgroundColor: colors.lightLavender },
  pressed: { backgroundColor: colors.neutralFill },
  words: { flex: 1, minWidth: 0, gap: 2 },
  top: { flexDirection: 'row', alignItems: 'center', gap: space.sm },
  title: { flex: 1, minWidth: 0 },
  dot: { width: 10, height: 10, borderRadius: radius.full, backgroundColor: colors.danger },
});
