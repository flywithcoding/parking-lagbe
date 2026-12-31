import { router, useLocalSearchParams } from 'expo-router';

import type { Position } from '@/components/browser/position';
import { vehicleTypes } from '@/features/account/api';
import { inBangladesh } from '@/features/garage/position';

import { maxRadius, type Area, type Filters, type Sort } from './api';
import type { Period } from './period';

export type Place = Position & { name: string };

/** Everything that was chosen lives in the address, so Back, a reload and a shared link keep it. */
type Params = Partial<Record<'view' | 'place' | 'lat' | 'lng' | 'near' | 'area' | 'day' | 'from' | 'to' | 'vehicle' | 'max' | 'radius' | 'amenities' | 'free' | 'sort', string>>;

export const defaultRadius = 5000;
export const radiusOptions = [2000, 5000, 10_000, 20_000].map((m) => ({ value: String(m), label: `${m / 1000} km` }));
export const sortOptions = [
  { value: 'distance', label: 'Nearest' },
  { value: 'price', label: 'Cheapest' },
  { value: 'rating', label: 'Best rated' },
] as const;

const uuid = /^[0-9a-f-]{36}$/;

function readArea(text = ''): Area | null {
  const [latitude, longitude, radius] = text.split(',').map(Number);
  return inBangladesh({ latitude, longitude }) && radius >= 200 && radius <= maxRadius ? { latitude, longitude, radius } : null;
}
export const writeArea = (a: Area) => `${a.latitude.toFixed(4)},${a.longitude.toFixed(4)},${Math.round(a.radius)}`;

export function useChoices() {
  const p = useLocalSearchParams() as Params;
  const position = { latitude: Number(p.lat), longitude: Number(p.lng) };
  const filters: Filters = {
    vehicle: vehicleTypes.find((t) => t.value === p.vehicle)?.value ?? 'car',
    maxPrice: /^\d{1,5}(\.\d{1,2})?$/.test(p.max ?? '') ? p.max! : '',
    amenities: (p.amenities ?? '').split(',').filter((id) => uuid.test(id)),
    available: p.free === '1',
    sort: sortOptions.find((s) => s.value === p.sort)?.value ?? 'distance',
  };
  return {
    view: p.view === 'map' ? ('map' as const) : ('list' as const),
    place: p.lat && p.lng && inBangladesh(position) ? { ...position, name: p.place || 'the chosen place' } : null,
    nearMe: p.near === 'me',
    askNearMe: p.near === 'ask',
    area: readArea(p.area),
    radius: Number(radiusOptions.find((r) => r.value === p.radius)?.value ?? defaultRadius),
    period: { day: p.day, from: p.from, to: p.to } as Partial<Period>,
    filters,
  };
}

/** `undefined` takes a choice out of the address. */
export const setChoices = (change: { [K in keyof Params]: string | undefined }) => router.setParams(change);

export const filterParams = (f: Filters, radius: number) => ({
  vehicle: f.vehicle === 'car' ? undefined : f.vehicle,
  max: f.maxPrice || undefined,
  amenities: f.amenities.join(',') || undefined,
  free: f.available ? '1' : undefined,
  sort: f.sort === 'distance' ? undefined : (f.sort satisfies Sort),
  radius: radius === defaultRadius ? undefined : String(radius),
});

/** How many differ from what the page starts with. */
export const countFilters = (f: Filters, radius: number) => Object.values(filterParams(f, radius)).filter(Boolean).length;
