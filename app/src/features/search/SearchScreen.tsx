import { router, useScrollToTop, type Href } from 'expo-router';
import { lazy, useEffect, useRef, useState, type ComponentRef } from 'react';
import { Pressable, ScrollView, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import type { Pin } from '@/components/browser/GarageMap';
import { Icon } from '@/components/browser/Icon';
import { MapSlot } from '@/components/browser/MapSlot';
import { PageTitle } from '@/components/browser/PageTitle';
import { locationPermission } from '@/components/browser/position';
import { useReducedMotion } from '@/components/browser/useReducedMotion';
import { Button } from '@/components/ui/Button';
import { fieldStyles } from '@/components/ui/Field';
import { IconButton } from '@/components/ui/IconButton';
import { EmptyState, ErrorState } from '@/components/ui/Message';
import { Notice } from '@/components/ui/Notice';
import { goBack } from '@/components/ui/Page';
import { Loading } from '@/components/ui/Skeleton';
import { Txt } from '@/components/ui/Txt';
import { dhaka } from '@/features/garage/position';
import { errorText } from '@/lib/errors';
import { formatBDT } from '@/lib/format';
import { useMyLocation } from '@/lib/useMyLocation';
import { useNow } from '@/lib/useNow';
import { changeMotion, data as attributes } from '@/lib/web';
import { colors, layers, radius, space } from '@/theme';

import { maxRadius, useSearch, type Area, type Filters, type Found, type Results as SearchResults } from './api';
import { countFilters, defaultRadius, filterParams, setChoices, sortOptions, useChoices, writeArea, type Place } from './choices';
import { FilterSheet, noFilters } from './FilterSheet';
import { GarageCard, GarageCardSkeleton, garageHref, spacesLabel } from './GarageCard';
import { GarageSheet } from './GarageSheet';
import { LocationSheet, type LocationTalk } from './LocationSheet';
import { lastOrigin } from './origin';
import { readPeriod, type Period } from './period';
import { PeriodButton } from './PeriodButton';
import { PlaceSheet } from './PlaceSheet';

const GarageMap = lazy(async () => ({ default: (await import('@/components/browser/maps')).GarageMap }));

const pageSize = 20;
const widest = 20_000;
const nowhere = { place: undefined, lat: undefined, lng: undefined, near: undefined, area: undefined };
const pinOf = (g: Found): Pin => ({
  id: g.id,
  latitude: g.latitude,
  longitude: g.longitude,
  full: !g.spaces_left,
  label: `${g.name}, ${formatBDT(g.price_per_hour)} per hour, ${spacesLabel(g.spaces_left)}`,
});

/** Finds garages in a list or on a map. `back` is for people who do not have the tabs of a customer. */
export function SearchScreen({ back }: { back?: Href }) {
  const now = useNow();
  const choices = useChoices();
  const { filters, view } = choices;
  const period = now ? readPeriod(choices.period, now) : null;
  const { top } = useSafeAreaInsets();

  const me = useMyLocation();
  const mine = choices.nearMe && me.on ? me.settled : null;
  const looking = choices.nearMe && me.on && !me.settled && !me.problem;
  const place = choices.place ?? { ...dhaka, name: 'Dhaka' };
  const origin = mine ? { position: mine } : { position: { latitude: place.latitude, longitude: place.longitude }, name: place.name };
  const where = mine ? 'you' : place.name;

  // Where the map was moved to. Close to the person it would give away where they are, so then it
  // stays out of the address.
  const [myArea, setMyArea] = useState<Area | null>(null);
  const moved = mine ? myArea : choices.area;
  const area: Area = moved ?? { ...origin.position, radius: choices.radius };
  const { data: found, error, refetch, isPlaceholderData } = useSearch(area, origin.position, period, filters);

  // One sheet at a time. The count gives each opening a fresh start.
  const [sheet, setSheet] = useState<'place' | 'filters' | 'location' | 'garage' | null>(null);
  const [openings, setOpenings] = useState(0);
  const [talk, setTalk] = useState<LocationTalk>('ask');
  const [chosen, setChosen] = useState<Found | null>(null);
  const openSheet = (which: NonNullable<typeof sheet>) => {
    setOpenings(openings + 1);
    setSheet(which);
  };
  const close = () => setSheet(null);

  // The map loads when someone first wants it, and then stays: every new one costs money.
  const [mapUsed, setMapUsed] = useState(false);
  if (view === 'map' && now && !mapUsed) setMapUsed(true);

  const { latitude, longitude } = origin.position;
  const { name } = origin as { name?: string };
  useEffect(() => lastOrigin.set({ position: { latitude, longitude }, name }), [latitude, longitude, name]);

  function goTo(p: Place) {
    me.stop();
    setChoices({ ...nowhere, place: p.name, lat: p.latitude.toFixed(5), lng: p.longitude.toFixed(5) });
  }
  function nearMe() {
    setMyArea(null);
    me.start();
    setChoices({ ...nowhere, near: 'me' });
  }
  function onPermission(permission: Awaited<ReturnType<typeof locationPermission>>) {
    if (permission === 'granted') return nearMe();
    setTalk(permission === 'denied' ? 'refused' : 'ask');
    openSheet('location');
  }
  const askForLocation = async () => onPermission(await locationPermission());
  // The home page sends people here for this, because only this page explains why it asks.
  useEffect(() => {
    if (!choices.askNearMe) return;
    setChoices({ near: undefined });
    void locationPermission().then(onPermission);
    // Only once for each arrival, whatever else changes on this page.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [choices.askNearMe]);
  function applyFilters(next: Filters, far: number) {
    const again = far !== choices.radius;
    if (again) setMyArea(null);
    setChoices({ ...filterParams(next, far), ...(again && { area: undefined }) });
  }
  function onMove(to: Area) {
    if (mine) setMyArea(to);
    else setChoices({ area: writeArea(to) });
    return writeArea(to);
  }
  function resetArea() {
    setMyArea(null);
    setChoices({ area: undefined });
  }
  function select(id: string) {
    const garage = found?.garages.find((g) => g.id === id);
    if (!garage) return;
    setChosen(garage);
    openSheet('garage');
  }

  const count = countFilters(filters, choices.radius);
  const useMe = () => void askForLocation();
  const empty =
    countFilters(filters, defaultRadius) > 0
      ? { label: 'Clear filters', onPress: () => applyFilters(noFilters, choices.radius) }
      : !moved && choices.radius < widest
        ? { label: 'Search within 20 km', onPress: () => applyFilters(filters, widest) }
        : { label: 'Choose another area', onPress: () => openSheet('place') };

  return (
    <View style={[styles.page, { paddingTop: top }]}>
      <PageTitle>Map</PageTitle>
      <View {...({ role: 'search' } as object)} style={styles.header}>
        <View {...attributes({ searchBar: '' })}>
          <View style={styles.place}>
            {back && <IconButton icon="arrow-left" label="Back" onPress={() => goBack(back)} />}
            <Pressable
              {...({ 'aria-haspopup': 'dialog' } as object)}
              role="button"
              aria-label={`Search near ${where}. Change the place`}
              onPress={() => openSheet('place')}
              style={[fieldStyles.box, styles.placeButton, changeMotion]}
            >
              <Icon name="search" size={20} color="deepPurple" />
              <Txt variant="label" numberOfLines={1} style={styles.shrink}>
                {`Near ${where}`}
              </Txt>
            </Pressable>
          </View>
          <Button label={count ? `Filters (${count})` : 'Filters'} variant="secondary" onPress={() => openSheet('filters')} />
          <PeriodButton period={period} now={now} onChange={(p) => setChoices(p)} />
          <Button
            label={view === 'map' ? 'List' : 'Map'}
            aria={view === 'map' ? 'List only' : 'Map view'}
            icon={view === 'map' ? 'list' : 'map'}
            variant="secondary"
            onPress={() => setChoices({ view: view === 'map' ? undefined : 'map' })}
          />
        </View>
        {looking && (
          <View style={styles.note}>
            <Notice tone="info">{`Finding your location. Until then you see garages near ${place.name}.`}</Notice>
          </View>
        )}
        {me.problem && (
          <View style={styles.note}>
            <Notice>{`${me.problem.message}. You see garages near ${place.name}.`}</Notice>
            <View style={styles.actions}>
              <Button label="Choose an area" variant="secondary" onPress={() => openSheet('place')} />
              {me.problem.refused ? (
                <Button
                  label="How to allow it"
                  variant="secondary"
                  onPress={() => {
                    setTalk('refused');
                    openSheet('location');
                  }}
                />
              ) : (
                <Button label="Try again" variant="secondary" onPress={nearMe} />
              )}
            </View>
          </View>
        )}
      </View>

      <View role="main" {...attributes({ panes: view })} style={styles.panes}>
        <ListPane>
          <Txt variant="title" headingLevel={1}>
            {moved ? 'Parking in this part of the map' : `Parking near ${where}`}
          </Txt>
          {moved && <Button label={`Back to garages near ${where}`} variant="secondary" onPress={resetArea} />}
          {error && !found && <ErrorState text={errorText(error)} onRetry={refetch} />}
          {!error && !found && (
            <Loading label="Looking for garages">
              <View {...attributes({ grid: '' })}>
                {[1, 2, 3, 4].map((n) => (
                  <GarageCardSkeleton key={n} />
                ))}
              </View>
            </Loading>
          )}
          {found && period && <Results key={`${writeArea(area)}${JSON.stringify([filters, period])}`} found={found} period={period} from={name} busy={isPlaceholderData} sort={filters.sort} empty={empty} />}
        </ListPane>
        <View {...attributes({ pane: 'map' })} style={styles.pane}>
          {mapUsed && (
            <MapSlot fallback={<NoMap />}>
              <GarageMap
                fallback={<NoMap />}
                pins={(found?.garages ?? []).map(pinOf)}
                view={{ key: moved ? writeArea(moved) : `${latitude},${longitude},${choices.radius}`, area, whole: !moved }}
                visible={view === 'map'}
                me={me.on ? me.position : null}
                selected={chosen?.id}
                best={found && found.total > 1 ? found.picks.find((p) => p.for.includes('best_match'))?.garage.id : undefined}
                maxRadius={maxRadius}
                onSelect={select}
                onMove={onMove}
              />
              <View style={styles.overMap}>
                <View role="status" style={styles.mapNote}>
                  <Txt variant="small">{mapNote(found, error, area.radius)}</Txt>
                </View>
              </View>
              <View style={styles.locate}>
                <IconButton icon="locate" label="Use my location" color="deepPurple" onPress={useMe} />
              </View>
            </MapSlot>
          )}
        </View>
      </View>

      <PlaceSheet key={`place ${sheet === 'place' ? openings : 0}`} open={sheet === 'place'} onClose={close} onPlace={goTo} onNearMe={useMe} onGarage={(id) => period && router.push(garageHref(id, period))} />
      <FilterSheet key={`filters ${sheet === 'filters' ? openings : 0}`} open={sheet === 'filters'} onClose={close} filters={filters} radius={choices.radius} onChange={applyFilters} />
      <LocationSheet about={talk} open={sheet === 'location'} onClose={close} onAgree={nearMe} onArea={() => openSheet('place')} />
      {period && <GarageSheet garage={chosen} open={sheet === 'garage'} onClose={close} period={period} from={name} />}
    </View>
  );
}

function mapNote(found: { total: number; garages: Found[] } | undefined, error: Error | null, far: number): string {
  if (!found) return error ? errorText(error) : 'Looking for garages';
  if (!found.total) return 'No garages found in this area';
  if (found.total > found.garages.length) return `The closest ${found.garages.length} of ${found.total} garages. Zoom in to see the others`;
  if (far >= maxRadius) return `${found.total} within 25 km of the centre. Zoom in to see the others`;
  return found.total === 1 ? '1 garage' : `${found.total} garages`;
}

function ListPane({ children }: { children: React.ReactNode }) {
  const scroll = useRef<ComponentRef<typeof ScrollView>>(null);
  const toTop = useRef({ scrollToTop: () => {} });
  const reduced = useReducedMotion();
  useScrollToTop(toTop); // runs when the active tab is tapped
  useEffect(() => {
    toTop.current = { scrollToTop: () => scroll.current?.scrollTo({ y: 0, animated: !reduced }) };
  }, [reduced]);
  return (
    <View {...attributes({ pane: 'list' })} style={styles.pane}>
      <ScrollView ref={scroll} style={styles.scroll}>
        <View {...attributes({ page: '', enter: '' })} style={styles.content}>
          {children}
        </View>
      </ScrollView>
    </View>
  );
}

type ResultsProps = {
  found: SearchResults;
  period: Period;
  from?: string;
  busy: boolean;
  sort: Filters['sort'];
  empty: { label: string; onPress: () => void };
};

function Results({ found, period, from, busy, sort, empty }: ResultsProps) {
  const [shown, setShown] = useState(pageSize);
  if (!found.total) return <EmptyState icon="map-pin" title="No garages found in this area" action={empty} />;
  const more = Math.min(found.garages.length, shown + pageSize) - shown;
  return (
    <View style={[styles.results, busy && styles.old, changeMotion]}>
      <Txt role="status" color="neutralText">
        {`${found.total} ${found.total === 1 ? 'garage' : 'garages'}, ${sortOptions.find((s) => s.value === sort)!.label.toLowerCase()} first`}
      </Txt>
      {found.total > 1 && (
        <View style={styles.group}>
          <Txt variant="heading" headingLevel={2}>
            Recommended parking
          </Txt>
          <ScrollView {...attributes({ sideRow: '' })} horizontal contentContainerStyle={styles.rowContent} showsHorizontalScrollIndicator={false}>
            {found.picks.map((p) => (
              <View key={p.garage.id} style={styles.pick}>
                <GarageCard garage={p.garage} period={period} from={from} reasons={p.for} />
              </View>
            ))}
          </ScrollView>
        </View>
      )}
      <View style={styles.group}>
        {found.total > 1 && (
          <Txt variant="heading" headingLevel={2}>
            All garages
          </Txt>
        )}
        <View {...attributes({ grid: '' })}>
          {found.garages.slice(0, shown).map((g) => (
            <GarageCard key={g.id} garage={g} period={period} from={from} />
          ))}
        </View>
      </View>
      {more > 0 && <Button label={`Show ${more} more`} variant="secondary" full onPress={() => setShown(shown + pageSize)} />}
      {more <= 0 && found.total > found.garages.length && <Txt color="neutralText">{`These are the first ${found.garages.length}. Use the filters or a smaller area to see others.`}</Txt>}
    </View>
  );
}

function NoMap() {
  return (
    <View style={styles.noMap}>
      <EmptyState icon="map" title="The map is not available now" text="The list still works." action={{ label: 'Show the list', onPress: () => setChoices({ view: undefined }) }} />
    </View>
  );
}

const styles = StyleSheet.create({
  page: { flex: 1, minHeight: 0 },
  header: { backgroundColor: colors.white, borderBottomWidth: 1, borderBottomColor: colors.border, zIndex: layers.header },
  place: { flexDirection: 'row', alignItems: 'center', gap: space.xs, minWidth: 0 },
  placeButton: { flex: 1, minWidth: 0, paddingHorizontal: space.md, gap: space.sm },
  shrink: { flexShrink: 1 },
  note: { gap: space.sm, paddingHorizontal: space.lg, paddingBottom: space.sm },
  actions: { flexDirection: 'row', flexWrap: 'wrap', gap: space.sm },
  panes: { flex: 1, minHeight: 0 },
  pane: { flex: 1, minWidth: 0, minHeight: 0 },
  scroll: { flex: 1 },
  content: { gap: space.lg },
  results: { gap: space.xl },
  old: { opacity: 0.6 },
  group: { gap: space.md },
  rowContent: { gap: space.md },
  pick: { width: 280 },
  overMap: { position: 'absolute', top: space.sm, left: space.sm, right: space.sm, alignItems: 'center', pointerEvents: 'none' },
  mapNote: { backgroundColor: colors.white, borderRadius: radius.sm, borderWidth: 1, borderColor: colors.border, paddingVertical: space.xs, paddingHorizontal: space.md },
  locate: { position: 'absolute', left: space.md, bottom: space.xxl, backgroundColor: colors.white, borderRadius: radius.md, borderWidth: 1, borderColor: colors.border },
  noMap: { flex: 1, justifyContent: 'center' },
});
