import { StyleSheet, View } from 'react-native';

import { Icon } from '@/components/browser/Icon';
import { Card } from '@/components/ui/Card';
import { Notice } from '@/components/ui/Notice';
import { Txt } from '@/components/ui/Txt';
import { formatBDT } from '@/lib/format';
import { data } from '@/lib/web';
import { space } from '@/theme';

import type { Earnings } from './api';

const payments = (n: number) => `${n} ${n === 1 ? 'payment' : 'payments'}`;

/** The two sums next to each other. Nothing on the website adds them up. */
export function SumCards({ earnings: e }: { earnings: Earnings }) {
  return (
    <>
      {e.test && e.online_payments > 0 && <Notice tone="info">The online payments here are tests. No real money was paid.</Notice>}
      <View {...data({ grid: '' })}>
        <Card>
          <View style={styles.top}>
            <Icon name="wallet" size={20} color="deepPurple" />
            <Txt variant="cardTitle" headingLevel={3}>
              Paid online
            </Txt>
          </View>
          <Txt variant="title">{formatBDT(e.online)}</Txt>
          <Txt variant="small">{`This month: ${formatBDT(e.online_month)}`}</Txt>
          <Txt variant="small" color="neutralText">
            {`${payments(e.online_payments)}, confirmed by the payment company.${Number(e.online_refunded) ? ` Refunds of ${formatBDT(e.online_refunded)} are already taken off.` : ''}`}
          </Txt>
        </Card>
        <Card>
          <View style={styles.top}>
            <Icon name="warehouse" size={20} color="deepPurple" />
            <Txt variant="cardTitle" headingLevel={3}>
              Paid at the garage
            </Txt>
          </View>
          <Txt variant="title">{formatBDT(e.at_garage)}</Txt>
          <Txt variant="small">{`This month: ${formatBDT(e.at_garage_month)}`}</Txt>
          <Txt variant="small" color="neutralText">
            {`${payments(e.garage_payments)}, recorded by you. Drivers paid you directly.`}
          </Txt>
        </Card>
      </View>
    </>
  );
}

const styles = StyleSheet.create({ top: { flexDirection: 'row', alignItems: 'center', gap: space.sm } });
