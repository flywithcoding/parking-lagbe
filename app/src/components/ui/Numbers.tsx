import type { Href } from 'expo-router';
import { StyleSheet, View } from 'react-native';

import { changeMotion, data } from '@/lib/web';
import { colors, radius, space } from '@/theme';

import { Tap } from './Tap';
import { Txt } from './Txt';

type Item = { label: string; value: string | number; href?: Href };

/** A few numbers side by side: two in a row on a phone, four on a wide screen. */
export function Numbers({ items }: { items: Item[] }) {
  return (
    <View {...data({ numbers: '' })}>
      {items.map(({ label, value, href }) => {
        const words = (
          <>
            {/* The space keeps the two lines apart when they are read as one text. */}
            <Txt variant="title">{`${value} `}</Txt>
            <Txt variant="small" color="neutralText">
              {label}
            </Txt>
          </>
        );
        return href ? (
          <Tap key={label} href={href} style={({ pressed }) => [styles.box, pressed && styles.pressed, changeMotion]}>
            {words}
          </Tap>
        ) : (
          <View key={label} style={styles.box}>
            {words}
          </View>
        );
      })}
    </View>
  );
}

const styles = StyleSheet.create({
  box: { minWidth: 0, padding: space.md, borderRadius: radius.card, borderWidth: 1, borderColor: colors.border, backgroundColor: colors.white },
  pressed: { borderColor: colors.primary },
});
