import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import type { Booking } from '@/features/booking/api';
import { api } from '@/lib/api';
import { useSession } from '@/lib/session';

export type Review = { id: string; first_name: string; rating: number; comment: string | null; created_at: string };
/** A review of one of the owner's own garages. */
export type OwnReview = Review & { garage_id: string; garage_name: string };
type Part = { garage_name: string; avg_rating: number; review_count: number; reviews: Review[]; more: boolean };

/** PRD 18.1. The service and the database decide again. */
export const canReview = (b: Booking) => b.status === 'completed' && (b.payment_status === 'paid' || b.payment_status === 'paid_at_garage') && b.review_rating === null;

export const starNames = ['Bad', 'Poor', 'Okay', 'Very good', 'Excellent'] as const;

/** Loaded only when somebody opens the reviews. Everybody can read them. */
export const useReviews = (garage: string, open: boolean) =>
  useInfiniteQuery({
    queryKey: ['reviews', garage],
    enabled: open,
    initialPageParam: '',
    queryFn: ({ pageParam, signal }) => api<Part>(`/v1/garages/${encodeURIComponent(garage)}/reviews?${new URLSearchParams({ after: pageParam })}`, { signal }),
    getNextPageParam: (last) => (last.more ? last.reviews.at(-1)?.id : undefined),
  });

/** The newest three of all garages of the owner. */
export function useOwnReviews() {
  const session = useSession();
  const user = session.status === 'user' ? session.id : undefined;
  return useQuery({ queryKey: ['reviews', 'own', user], enabled: !!user, queryFn: ({ signal }) => api<OwnReview[]>('/v1/owner/reviews', { signal }) });
}

export const useSendReview = (booking: string) =>
  useMutation({ mutationFn: (body: { rating: number; comment: string }) => api<void>(`/v1/bookings/${booking}/review`, { method: 'POST', body }) });

/** After a review, the booking is reviewed and the garage has another rating. */
export function useRefreshReviews() {
  const cache = useQueryClient();
  return () => {
    for (const key of ['bookings', 'reviews', 'garage', 'search']) void cache.invalidateQueries({ queryKey: [key] });
  };
}
