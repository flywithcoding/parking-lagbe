import { useQuery } from '@tanstack/react-query';

import { api } from '@/lib/api';
import { useSession } from '@/lib/session';

/** Two kinds of money that are never added up: what the payment company confirmed, less refunds, and what the owner recorded. */
type Sums = {
  online: string;
  online_month: string;
  /** Already taken off. */
  online_refunded: string;
  online_payments: number;
  at_garage: string;
  at_garage_month: string;
  garage_payments: number;
};

export type Received = { booking_id: string; garage_name: string; at_garage: boolean; amount: string; refunded: string; at: string };
export type Earnings = Sums & {
  garages: (Sums & { garage_id: string; garage_name: string })[];
  /** The last twenty. */
  latest: Received[];
  /** The online payments were made in the sandbox: no real money. */
  test: boolean;
};

/** Under "bookings", because every change of a booking can change it. */
export function useEarnings() {
  const session = useSession();
  const user = session.status === 'user' ? session.id : undefined;
  return useQuery({ queryKey: ['bookings', user, 'owner', 'earnings'], enabled: !!user, queryFn: ({ signal }) => api<Earnings>('/v1/owner/earnings', { signal }) });
}

export const hasEarned = (e: Earnings) => e.online_payments + e.garage_payments > 0;
