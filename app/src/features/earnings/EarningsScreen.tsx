import type { Href } from 'expo-router';
import { View } from 'react-native';

import { ListRow, Rows } from '@/components/ui/ListRow';
import { EmptyState, ErrorState } from '@/components/ui/Message';
import { Page } from '@/components/ui/Page';
import { Section } from '@/components/ui/Section';
import { Loading, Skeleton } from '@/components/ui/Skeleton';
import { Lines } from '@/features/booking/Lines';
import { errorText } from '@/lib/errors';
import { formatBDT, formatDhaka } from '@/lib/format';
import { data as attributes } from '@/lib/web';

import { hasEarned, useEarnings, type Received } from './api';
import { SumCards } from './SumCards';

const noteOf = (r: Received) =>
  [r.at_garage ? 'At the garage, recorded by you' : 'Online', formatDhaka(r.at), Number(r.refunded) ? `${formatBDT(r.refunded)} refunded` : ''].filter(Boolean).join(', ');

export default function EarningsScreen() {
  const { data: e, error, refetch } = useEarnings();
  return (
    <Page title="Earnings">
      {!e && error && <ErrorState text={errorText(error)} onRetry={refetch} />}
      {!e && !error && (
        <Loading>
          <View {...attributes({ grid: '' })}>
            <Skeleton height={160} />
            <Skeleton height={160} />
          </View>
        </Loading>
      )}
      {e && !hasEarned(e) && <EmptyState icon="wallet" title="No earnings yet" text="Paid bookings will show here." action={{ label: 'See my garages', href: '/owner/garages' }} />}
      {e && hasEarned(e) && (
        <>
          <SumCards earnings={e} />
          {e.garages.length > 1 && (
            <Section title="By garage">
              <View {...attributes({ grid: '' })}>
                {e.garages.map((g) => (
                  <Lines
                    key={g.garage_id}
                    title={g.garage_name}
                    lines={[
                      ['Paid online', formatBDT(g.online)],
                      ['Paid at the garage', formatBDT(g.at_garage)],
                    ]}
                  />
                ))}
              </View>
            </Section>
          )}
          <Section title="Latest payments">
            <Rows>
              {e.latest.map((r) => (
                <ListRow key={`${r.booking_id}${r.at}`} icon={r.at_garage ? 'warehouse' : 'wallet'} label={`${formatBDT(r.amount)}, ${r.garage_name}`} note={noteOf(r)} href={`/owner/bookings/${r.booking_id}` as Href} />
              ))}
            </Rows>
          </Section>
        </>
      )}
    </Page>
  );
}
