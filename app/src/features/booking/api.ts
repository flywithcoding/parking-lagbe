import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import type { Status } from '@/components/ui/StatusBadge';
import type { VehicleType } from '@/features/account/api';
import { instant, type Period } from '@/features/search/period';
import { api } from '@/lib/api';
import { formatBDT, formatDhaka } from '@/lib/format';
import { useSession } from '@/lib/session';

export type BookingStatus = Extract<Status, 'pending_payment' | 'confirmed' | 'in_progress' | 'completed' | 'cancelled' | 'expired'>;
/** `paid` is what SSLCommerz confirmed, and `paid_at_garage` what the owner said. */
export type PaymentStatus = 'pending' | 'paid' | 'paid_at_garage' | 'failed' | 'refunded' | 'partially_refunded';

export type PaymentMethod = 'online' | 'garage';

/** A booking as its customer sees it. */
export type Booking = {
  id: string;
  garage_id: string;
  start_time: string;
  end_time: string;
  billable_hours: string;
  hourly_rate: string;
  total_price: string;
  status: BookingStatus;
  payment_status: PaymentStatus;
  payment_method: PaymentMethod;
  payment_deadline: string;
  garage_name: string;
  garage_address: string;
  garage_area: string;
  garage_district: string;
  latitude: number;
  longitude: number;
  image_path: string | null;
  vehicle_number: string | null;
  /** The payment that confirmed this booking. */
  paid_payment_id: string | null;
  /** Of the customer's own review. Null until there is one. */
  review_rating: number | null;
  review_comment: string | null;
  /** The owner said that the driver is here. */
  arrived: boolean;
  /** Nobody came to pay at the garage, so the space was given free. */
  no_show: boolean;
  /** So long the space waits for a driver who pays at the garage. Null when it does not depend on that. */
  arrive_by: string | null;
  /** The service's clock when it answered. */
  now: string;
};

/** What the owner of the garage sees. */
export type OwnerBooking = Pick<Booking, 'id' | 'garage_id' | 'garage_name' | 'start_time' | 'end_time' | 'total_price' | 'status' | 'payment_status' | 'payment_method' | 'vehicle_number' | 'arrived' | 'no_show' | 'arrive_by'> & {
  customer_name: string;
  can_record_arrival: boolean;
  can_record_payment: boolean;
};
type Part<T> = { bookings: T[]; more: boolean };

export const paymentLabel: Record<PaymentStatus, string> = {
  pending: 'Not paid',
  paid: 'Paid',
  paid_at_garage: 'Paid at the garage',
  failed: 'Payment failed',
  refunded: 'Refunded',
  partially_refunded: 'Partly refunded',
};

/** All of it goes back when a booking is cancelled, so "Paid" alone would worry people. */
export function paymentText(b: Pick<Booking, 'status' | 'payment_status' | 'payment_method' | 'total_price'>) {
  if (b.status === 'cancelled' && b.payment_status === 'paid') return 'Refund on its way';
  if (b.payment_method === 'garage' && b.payment_status === 'pending') {
    if (b.status === 'completed') return 'Payment not recorded';
    if (b.status === 'confirmed' || b.status === 'in_progress') return `Pay ${formatBDT(b.total_price)} at the garage`;
  }
  return paymentLabel[b.payment_status];
}

/** Decided on 2026-12-31. The view payment.v_refundable_booking applies it. */
export const refundRule = 'You can cancel until your booking starts and get all of your money back.';

/** The part of the ID that people read out to each other. */
export const shortId = (id: string) => id.slice(0, 8).toUpperCase();
export const timesOf = (b: Pick<Booking, 'start_time' | 'end_time'>) => `${formatDhaka(b.start_time, 'time')} – ${formatDhaka(b.end_time, 'time')}`;
export const canCancel = (b: Booking) => b.status === 'pending_payment' || b.status === 'confirmed';

/** Until this moment the space is kept, by the clock of the service. The phone's clock can be wrong. */
export const deadlineHere = (b: Booking, loadedAt: number) => hereAt(b.payment_deadline, b, loadedAt);
const hereAt = (time: string, b: Booking, loadedAt: number) => Date.parse(time) - Date.parse(b.now) + loadedAt;

/** The person is part of every key, so one account never sees what another one loaded. */
function useUserId() {
  const session = useSession();
  return session.status === 'user' ? session.id : undefined;
}

export type Quote = {
  garage_id: string;
  garage_name: string;
  garage_address: string;
  garage_area: string;
  garage_district: string;
  image_path: string | null;
  vehicle_type: VehicleType;
  open_time: string;
  close_time: string;
  hourly_rate: string;
  billable_hours: string;
  total_price: string;
  /** All through the period. */
  spaces_left: number;
  is_open: boolean;
  hold_minutes: number;
  /** The half hours of that day without a free space. */
  full: string[];
  /** So long the space waits for a driver who pays at the garage. */
  arrive_by: string;
  pay_online: boolean;
  /** The garage allows it. */
  pay_at_garage: boolean;
  /** Why this person cannot pay at the garage now. */
  garage_refusal: '' | 'unpaid_booking' | 'no_shows';
};

/** What a time would cost, and whether it is free. Nothing is promised before the booking is made. */
export function useQuote(garage: string, period: Period | null) {
  return useQuery<Quote>({
    queryKey: ['quote', garage, period],
    enabled: !!period,
    staleTime: 0,
    // Another time at the same garage: keep the form and only change the numbers.
    placeholderData: (previous) => (previous?.garage_id === garage ? previous : undefined),
    queryFn: ({ signal }) =>
      api<Quote>(`/v1/bookings/quote?${new URLSearchParams({ garage_id: garage, from: instant(period!.day, period!.from), to: instant(period!.day, period!.to) })}`, { signal }),
  });
}

/** After a booking or a cancellation, other pages show other numbers. */
export function useRefreshBookings() {
  const cache = useQueryClient();
  return () => {
    for (const key of ['bookings', 'garage', 'search', 'quote']) void cache.invalidateQueries({ queryKey: [key] });
  };
}

export const useBook = () =>
  useMutation({
    mutationFn: ({ key, garage, period, vehicle, pay }: { key: string; garage: string; period: Period; vehicle: string; pay: PaymentMethod }) =>
      api<{ id: string; total_price: string }>('/v1/bookings', {
        method: 'POST',
        idempotencyKey: key,
        body: { garage_id: garage, vehicle_id: vehicle, start_time: instant(period.day, period.from), end_time: instant(period.day, period.to), payment_method: pay },
      }),
  });

export const useCancel = (id: string) => useMutation({ mutationFn: () => api<void>(`/v1/bookings/${id}/cancel`, { method: 'POST' }) });

/** The owner's two buttons. */
export const useRecord = (id: string) =>
  useMutation({ mutationFn: (what: 'arrival' | 'garage-payment') => api<void>(`/v1/owner/bookings/${id}/${what}`, { method: 'POST' }) });

export function useBooking(id: string) {
  const user = useUserId();
  return useQuery({
    queryKey: ['bookings', user, 'one', id],
    enabled: !!user,
    queryFn: ({ signal }) => api<Booking>(`/v1/bookings/${encodeURIComponent(id)}`, { signal }),
    // The service gives the space of an unpaid booking free a few seconds after its last moment. Ask then, in case the push is lost.
    refetchInterval: ({ state: { data, dataUpdatedAt } }) => {
      const until = data?.status === 'pending_payment' ? data.payment_deadline : data?.arrive_by;
      return data && until ? Math.min(3_600_000, Math.max(3000, hereAt(until, data, dataUpdatedAt) - Date.now())) : false;
    },
  });
}

const nextPart = <T extends { id: string }>(last: Part<T>) => (last.more ? last.bookings.at(-1)?.id : undefined);

export function useBookings(status: BookingStatus | '') {
  const user = useUserId();
  return useInfiniteQuery({
    queryKey: ['bookings', user, 'list', status],
    enabled: !!user,
    initialPageParam: '',
    queryFn: ({ pageParam, signal }) => api<Part<Booking>>(`/v1/bookings?${new URLSearchParams({ status, after: pageParam })}`, { signal }),
    getNextPageParam: nextPart,
  });
}

export type OwnerList = 'upcoming' | 'active' | 'past';

export function useOwnerBookings(list: OwnerList, garage: string) {
  const user = useUserId();
  return useInfiniteQuery({
    queryKey: ['bookings', user, 'owner', list, garage],
    enabled: !!user,
    initialPageParam: '',
    queryFn: ({ pageParam, signal }) => api<Part<OwnerBooking>>(`/v1/owner/bookings?${new URLSearchParams({ list, garage_id: garage, after: pageParam })}`, { signal }),
    getNextPageParam: nextPart,
    refetchInterval: 30_000, // owners get a push only for some changes
  });
}

/** What the home page of a customer says about their bookings. */
export type Summary = {
  /** Booked, now or later. */
  active: number;
  unpaid: number;
  completed: number;
  to_review: number;
  /** At most two. What needs the customer is first. */
  next: Booking[];
  /** The last one that can still get a review, or nothing. */
  review: Booking[];
};

/** Only for customers. Guests and others have no bookings to ask for. */
export function useSummary() {
  const session = useSession();
  const user = session.status === 'user' ? session.id : undefined;
  return useQuery({
    queryKey: ['bookings', user, 'summary'],
    enabled: session.status === 'user' && session.role === 'user',
    queryFn: ({ signal }) => api<Summary>('/v1/bookings/summary', { signal }),
  });
}

export type OwnerSummary = {
  /** Without those that nobody paid for. */
  total: number;
  upcoming: number;
  active: number;
  completed: number;
  to_record: number;
  /** At most five. The driver pays at the garage, and there is a button to press. */
  needs: OwnerBooking[];
  next: OwnerBooking[];
};

export function useOwnerSummary() {
  const user = useUserId();
  return useQuery({
    queryKey: ['bookings', user, 'owner', 'summary'],
    enabled: !!user,
    queryFn: ({ signal }) => api<OwnerSummary>('/v1/owner/bookings/summary', { signal }),
    refetchInterval: 30_000, // a button starts to work at a moment that no push announces
  });
}

export function useOwnerBooking(id: string) {
  const user = useUserId();
  return useQuery({
    queryKey: ['bookings', user, 'owner', 'one', id],
    enabled: !!user,
    queryFn: ({ signal }) => api<OwnerBooking>(`/v1/owner/bookings/${encodeURIComponent(id)}`, { signal }),
    refetchInterval: 30_000,
  });
}
