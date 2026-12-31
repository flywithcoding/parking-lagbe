import { router, type Href } from 'expo-router';
import { useState, type ReactNode } from 'react';
import { Pressable, ScrollView, StyleSheet, View } from 'react-native';

import { Icon } from '@/components/browser/Icon';
import { Button } from '@/components/ui/Button';
import { Card } from '@/components/ui/Card';
import { fieldStyles } from '@/components/ui/Field';
import { ListRow, Rows } from '@/components/ui/ListRow';
import { EmptyState, ErrorState } from '@/components/ui/Message';
import { Numbers } from '@/components/ui/Numbers';
import { Page } from '@/components/ui/Page';
import { Section } from '@/components/ui/Section';
import { Loading, Skeleton } from '@/components/ui/Skeleton';
import { Txt } from '@/components/ui/Txt';
import { useSummary, type Summary } from '@/features/booking/api';
import { BookingCard } from '@/features/booking/BookingCard';
import { dhaka } from '@/features/garage/position';
import { WriteReview } from '@/features/review/WriteReview';
import { useSearch } from '@/features/search/api';
import { defaultRadius, type Place } from '@/features/search/choices';
import { noFilters } from '@/features/search/FilterSheet';
import { GarageCard, GarageCardSkeleton, garageHref } from '@/features/search/GarageCard';
import { lastOrigin } from '@/features/search/origin';
import { defaultPeriod, isPast, type Period } from '@/features/search/period';
import { PeriodButton } from '@/features/search/PeriodButton';
import { PlaceSheet } from '@/features/search/PlaceSheet';
import { errorText } from '@/lib/errors';
import { formatDhaka } from '@/lib/format';
import { useSession } from '@/lib/session';
import { useMyLocation } from '@/lib/useMyLocation';
import { useNow } from '@/lib/useNow';
import { changeMotion, data as attributes, webStyle } from '@/lib/web';
import { gradients, radius, space } from '@/theme';

const nearby = 4;

/** Where the last search was, if it was a place with a name. The place of the person stays out of it. */
function lastPlace(): Place {
  const last = lastOrigin.get();
  return last?.name ? { ...last.position, name: last.name } : { ...dhaka, name: 'Dhaka' };
}

/** PRD 19.1. Search comes first, then what needs the person, then garages (UI guide 1.4). */
export default function HomeScreen() {
  const now = useNow();
  const session = useSession();
  const summary = useSummary();
  const me = useMyLocation(); // only follows people who tapped "Use my location" before
  const [place, setPlace] = useState<Place | null>(null);
  const [chosen, setChosen] = useState<Period | null>(null);
  const [openings, setOpenings] = useState(0);
  const [open, setOpen] = useState(false);

  const period = !now ? null : chosen && !isPast(chosen, now) ? chosen : defaultPeriod(now);
  const mine = place ? null : me.settled;
  const at = place ?? lastPlace();
  const search = new URLSearchParams({ ...(mine ? { near: 'me' } : { place: at.name, lat: at.latitude.toFixed(5), lng: at.longitude.toFixed(5) }), ...(chosen && period) });

  const isCustomer = session.status === 'user' && session.role === 'user';
  // Everything under the search waits for the bookings, so that nothing moves down when they arrive.
  const waiting = session.status === 'loading' || (isCustomer && summary.isPending);
  return (
    <Page
      title="Parking Lagbe"
      header={
        <View style={[styles.hero, webStyle({ backgroundImage: gradients.hero })]}>
          <View>
            <Txt variant="title" headingLevel={1}>
              Find parking near you.
            </Txt>
            <Txt>Discover, reserve and park with confidence.</Txt>
          </View>
          <View {...({ role: 'search' } as object)} style={styles.search}>
            <Pressable
              {...({ 'aria-haspopup': 'dialog' } as object)}
              role="button"
              aria-label={`Search near ${mine ? 'you' : at.name}. Change the place`}
              onPress={() => {
                setOpenings(openings + 1);
                setOpen(true);
              }}
              style={[fieldStyles.box, styles.place, changeMotion]}
            >
              <Icon name="search" size={20} color="deepPurple" />
              <Txt variant="label" numberOfLines={1} style={styles.shrink}>
                {`Near ${mine ? 'you' : at.name}`}
              </Txt>
            </Pressable>
            <PeriodButton period={period} now={now} onChange={setChosen} />
            <Button label="Find parking" icon="search" href={`/map?${search}` as Href} full />
          </View>
        </View>
      }
    >
      {waiting ? (
        <Loading>
          <View style={styles.waiting}>
            <Skeleton width="50%" height={28} />
            <Skeleton height={180} />
            <Skeleton height={76} />
          </View>
        </Loading>
      ) : (
        <>
          {isCustomer && summary.data && <Mine summary={summary.data} />}
          {isCustomer && !summary.data && summary.error && <ErrorState title="Unable to load your bookings" text={errorText(summary.error)} onRetry={summary.refetch} />}
          <Garages place={mine ? { ...mine, name: '' } : at} period={period} all={`/map?${search}` as Href}>
            {isCustomer && (
              <Rows>
                <ListRow icon="calendar" label="Booking history" href={'/bookings' as Href} />
                <ListRow icon="user" label="Profile and settings" href="/profile" />
              </Rows>
            )}
          </Garages>
        </>
      )}
      <PlaceSheet
        key={openings}
        open={open}
        onClose={() => setOpen(false)}
        onPlace={setPlace}
        onNearMe={() => router.push('/map?near=ask' as Href)}
        onGarage={(id) => period && router.push(garageHref(id, period))}
      />
    </Page>
  );
}

function Mine({ summary: s }: { summary: Summary }) {
  const [review] = s.review;
  // Someone new has nothing to count yet.
  if (!s.next.length && !s.completed) return null;
  return (
    <>
      {s.next.length > 0 && (
        <Section title={s.unpaid ? 'Pay to keep your space' : 'Your next parking'}>
          <View {...attributes({ grid: '' })}>
            {s.next.map((b) => (
              <BookingCard key={b.id} booking={b} level={3} />
            ))}
          </View>
        </Section>
      )}
      {/* PRD 19.2 */}
      <Numbers
        items={[
          { label: 'Active bookings', value: s.active, href: '/bookings' as Href },
          { label: 'Pending payments', value: s.unpaid, href: '/bookings?tab=pending' as Href },
          { label: 'Completed bookings', value: s.completed, href: '/bookings?tab=completed' as Href },
          { label: 'Pending reviews', value: s.to_review, href: '/bookings?tab=completed' as Href },
        ]}
      />
      {review && (
        <Section title="How was your parking?">
          <Card>
            <Txt variant="cardTitle" headingLevel={3} numberOfLines={2}>
              {review.garage_name}
            </Txt>
            <Txt variant="small">{formatDhaka(review.start_time, 'date')}</Txt>
            <WriteReview booking={review} />
          </Card>
        </Section>
      )}
    </>
  );
}

type GaragesProps = { place: Place; period: Period | null; all: Href; children: ReactNode };

/** `place` without a name is where the person is. The children come after the garages, once those are here, so they never jump. */
function Garages({ place, period, all, children }: GaragesProps) {
  const { data, error, refetch, isPlaceholderData } = useSearch({ ...place, radius: defaultRadius }, place, period, noFilters);
  const where = place.name || 'you';
  if (!data) {
    if (error) {
      return (
        <>
          <ErrorState title="Unable to load garages" text={errorText(error)} onRetry={refetch} />
          {children}
        </>
      );
    }
    return (
      <Loading label="Looking for garages">
        <View {...attributes({ grid: '' })}>
          <GarageCardSkeleton />
          <GarageCardSkeleton />
        </View>
      </Loading>
    );
  }
  if (!period || !data.total) {
    return (
      <>
        <EmptyState icon="map-pin" title={`No garages near ${where} yet`} text="Try another place." action={{ label: 'See the map', href: all }} />
        {children}
      </>
    );
  }
  const from = place.name || undefined;
  return (
    <View style={[styles.garages, isPlaceholderData && styles.old, changeMotion]}>
      {data.total > 1 && (
        <Section title="Recommended parking">
          <ScrollView {...attributes({ sideRow: '' })} horizontal contentContainerStyle={styles.row} showsHorizontalScrollIndicator={false}>
            {data.picks.map((p) => (
              <View key={p.garage.id} style={styles.pick}>
                <GarageCard garage={p.garage} period={period} from={from} reasons={p.for} />
              </View>
            ))}
          </ScrollView>
        </Section>
      )}
      <Section title={`Garages near ${where}`}>
        <View {...attributes({ grid: '' })}>
          {data.garages.slice(0, nearby).map((g) => (
            <GarageCard key={g.id} garage={g} period={period} from={from} />
          ))}
        </View>
        {data.total > nearby && <Button label={`See all ${data.total} garages`} variant="secondary" full href={all} />}
      </Section>
      {children}
    </View>
  );
}

const styles = StyleSheet.create({
  hero: { borderRadius: radius.card, padding: space.lg, gap: space.lg },
  search: { gap: space.sm, maxWidth: 480 },
  place: { paddingHorizontal: space.md, gap: space.sm },
  shrink: { flexShrink: 1 },
  waiting: { gap: space.lg },
  garages: { gap: space.lg },
  old: { opacity: 0.6 },
  row: { gap: space.md },
  pick: { width: 280 },
});
