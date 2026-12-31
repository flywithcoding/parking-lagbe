import type { ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';

import { space } from '@/theme';

import { Txt } from './Txt';

/** A part of a page under its own heading. */
export function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <View style={styles.section}>
      <Txt variant="heading" headingLevel={2}>
        {title}
      </Txt>
      {children}
    </View>
  );
}

const styles = StyleSheet.create({ section: { gap: space.md, paddingTop: space.sm } });
