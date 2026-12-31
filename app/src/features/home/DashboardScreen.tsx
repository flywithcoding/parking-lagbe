import type { Href } from 'expo-router';
import { StyleSheet, View } from 'react-native';

import { Icon } from '@/components/browser/Icon';
import { Button } from '@/components/ui/Button';
import { Card } from '@/components/ui/Card';
import { ListRow, Rows } from '@/components/ui/ListRow';
import { EmptyState, ErrorState } from '@/components/ui/Message';
import { Notice } from '@/components/ui/Notice';
import { Numbers } from '@/components/ui/Numbers';
import { Page } from '@/components/ui/Page';
import { Section } from '@/components/ui/Section';
import { Loading, Skeleton } from '@/components/ui/Skeleton';
import { Tap } from '@/components/ui/Tap';
import { Txt } from '@/components/ui/Txt';
import { timesOf, useOwnerSummary, type OwnerBooking, type OwnerSummary } from '@/features/booking/api';
import { OwnerCard } from '@/features/booking/OwnerCard';
import { canPay } from '@/features/booking/payChoice';
import { hasEarned, useEarnings } from '@/features/earnings/api';
import { SumCards } from '@/features/earnings/SumCards';
import { useGarages, type Garage } from '@/features/garage/api';
import { useUnread } from '@/features/notification/api';
import { useOwnReviews } from '@/features/review/api';
import { Stars } from '@/features/review/Stars';
import { errorText } from '@/lib/errors';
import { formatDhaka } from '@/lib/format';
import { changeMotion, data as attributes } from '@/lib/web';
import { colors, radius, space, touchSize } from '@/theme';

const bookings = '/owner/bookings' as Href;

/** PRD 19.4 and 19.5. What needs the owner comes first, then what is next, then numbers. */
export default function DashboardScreen() {
  const summary = useOwnerSummary();
  const garages = useGarages();
  const earnings = useEarnings();
  const reviews = useOwnReviews();
  // One picture at once. If one of them fails, the others still show.
  const waiting = [summary, garages, earnings, reviews].some((q) => q.isPending);
  const retry = () => void Promise.all([summary, garages, earnings, reviews].filter((q) => q.error).map((q) => q.refetch()));
  const failed = [summary, garages, earnings, reviews].find((q) => !q.data && q.error)?.error;
  return (
    <Page title="Dashboard" header={<Header />}>
      {waiting ? (
        <Loading>
          <View style={styles.waiting}>
            <Skeleton width="50%" height={28} />
            <Skeleton height={220} />
            <Skeleton height={76} />
            <Skeleton height={160} />
          </View>
        </Loading>
      ) : (
        <>
          {failed && <ErrorState text={errorText(failed)} onRetry={retry} />}
          {garages.data?.length === 0 ? (
            <EmptyState icon="warehouse" title="Add your first garage" text="Then drivers can find it and book its spaces." action={{ label: 'Add a garage', href: '/owner/garages/new' as Href }} />
          ) : (
            <>
              <ToDo summary={summary.data} garages={garages.data ?? []} />
              {summary.data && <Next summary={summary.data} />}
              {summary.data && garages.data && <Figures summary={summary.data} garages={garages.data} />}
              {earnings.data && (
                <Section title="Earnings">
                  {hasEarned(earnings.data) ? <SumCards earnings={earnings.data} /> : <Txt color="neutralText">Paid bookings will show here.</Txt>}
                  <Button label="See earnings" variant="secondary" icon="wallet" full href="/owner/earnings" />
                </Section>
              )}
              {!!reviews.data?.length && (
                <Section title="Recent reviews">
                  <View {...attributes({ grid: '' })}>
                    {reviews.data.map((r) => (
                      <Card key={r.id}>
                        <View style={styles.row}>
                          <Txt variant="cardTitle" headingLevel={3}>
                            {r.first_name}
                          </Txt>
                          <Stars rating={r.rating} size={16} />
                        </View>
                        {r.comment && <Txt numberOfLines={4}>{r.comment}</Txt>}
                        <Txt variant="small" color="neutralText">
                          {`${r.garage_name}, ${formatDhaka(r.created_at, 'date')}`}
                        </Txt>
                      </Card>
                    ))}
                  </View>
                </Section>
              )}
              <Rows>
                <ListRow icon="warehouse" label="Manage garages" note="Prices, spaces, opening hours and photos" href="/owner/garages" />
                <ListRow icon="plus" label="Add a garage" href={'/owner/garages/new' as Href} />
              </Rows>
            </>
          )}
        </>
      )}
    </Page>
  );
}

function Header() {
  const unread = useUnread();
  return (
    <View style={styles.header}>
      <Txt variant="title" headingLevel={1} style={styles.title}>
        Dashboard
      </Txt>
      <Tap
        href={'/owner/notifications' as Href}
        aria-label={unread ? `Notifications, ${unread} unread` : 'Notifications'}
        style={({ pressed }) => [styles.bell, pressed && styles.pressed, changeMotion]}
      >
        <Icon name="bell" color="deepPurple" />
        {unread > 0 && <View style={styles.dot} />}
      </Tap>
    </View>
  );
}

function ToDo({ summary: s, garages }: { summary?: OwnerSummary; garages: Garage[] }) {
  const suspended = garages.filter((g) => g.is_suspended);
  const stuck = garages.filter((g) => !g.is_suspended && g.is_active && !canPay(g));
  if (!s?.needs.length && !suspended.length && !stuck.length) return s ? <Notice tone="info">Nothing needs you now. When a driver comes to pay you, the booking shows here.</Notice> : null;
  return (
    <Section title="Needs you now">
      {suspended.map((g) => (
        <Notice key={g.id}>{`${g.name} is suspended, so drivers cannot book it. Bookings that they already made stay.`}</Notice>
      ))}
      {stuck.map((g) => (
        <View key={g.id} style={styles.stuck}>
          <Notice>{`Drivers cannot book ${g.name}, because online payment is not available yet. Let them pay at the garage.`}</Notice>
          <Button label="Edit garage" aria={`Edit garage ${g.name}`} variant="secondary" icon="pencil" href={`/owner/garages/${g.id}/edit` as Href} />
        </View>
      ))}
      {!!s?.needs.length && (
        <View {...attributes({ grid: '' })}>
          {s.needs.map((b) => (
            <OwnerCard key={b.id} booking={b} level={3} />
          ))}
        </View>
      )}
      {!!s && s.to_record > s.needs.length && <Button label={`See all bookings (${s.to_record - s.needs.length} more to record)`} variant="secondary" full href={bookings} />}
    </Section>
  );
}

const nextNote = (b: OwnerBooking) => `${formatDhaka(b.start_time, 'date')}, ${timesOf(b)}. ${b.garage_name}`;

function Next({ summary: s }: { summary: OwnerSummary }) {
  if (!s.next.length) return null;
  return (
    <Section title="Next bookings">
      <Rows>
        {s.next.map((b) => (
          <ListRow
            key={b.id}
            icon={b.status === 'in_progress' ? 'car' : 'calendar'}
            label={[b.customer_name, b.vehicle_number].filter(Boolean).join(', ')}
            note={`${b.status === 'in_progress' ? 'Parked now. ' : ''}${nextNote(b)}`}
            href={`/owner/bookings/${b.id}` as Href}
          />
        ))}
      </Rows>
    </Section>
  );
}

function Figures({ summary: s, garages }: { summary: OwnerSummary; garages: Garage[] }) {
  const sum = (of: (g: Garage) => number) => garages.reduce((n, g) => n + of(g), 0);
  const open = garages.filter((g) => g.is_active && !g.is_suspended);
  const reviews = sum((g) => g.review_count);
  const rating = reviews ? sum((g) => Number(g.avg_rating) * g.review_count) / reviews : 0;
  return (
    <Section title="Your garages in numbers">
      <Numbers
        items={[
          { label: open.length === garages.length ? 'Garages' : `Garages, ${open.length} open`, value: garages.length, href: '/owner/garages' },
          { label: 'Spaces', value: sum((g) => g.total_spaces) },
          { label: 'Free now', value: open.reduce((n, g) => n + g.spaces_left, 0) },
          { label: reviews ? `Rating, ${reviews} ${reviews === 1 ? 'review' : 'reviews'}` : 'No reviews yet', value: reviews ? rating.toFixed(1) : '–' },
          { label: 'Upcoming bookings', value: s.upcoming, href: bookings },
          { label: 'Active now', value: s.active, href: '/owner/bookings?tab=active' as Href },
          { label: 'Completed', value: s.completed, href: '/owner/bookings?tab=past' as Href },
          { label: 'All bookings', value: s.total },
        ]}
      />
    </Section>
  );
}

const styles = StyleSheet.create({
  waiting: { gap: space.lg },
  header: { flexDirection: 'row', alignItems: 'center', gap: space.sm },
  title: { flex: 1, minWidth: 0 },
  bell: { width: touchSize, height: touchSize, borderRadius: radius.md, alignItems: 'center', justifyContent: 'center' },
  pressed: { backgroundColor: colors.neutralFill },
  dot: { position: 'absolute', top: 9, right: 10, width: 10, height: 10, borderRadius: radius.full, backgroundColor: colors.danger, borderWidth: 1, borderColor: colors.white },
  row: { flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: space.sm },
  stuck: { gap: space.sm },
});
