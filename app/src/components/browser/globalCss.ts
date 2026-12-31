import { breakpoints, colors, contentWidth, curves, durations, fontFamily, layers, radius, space } from '@/theme';

// CSS for what React Native styles cannot say: media queries, keyframes and focus rings.
// It is written into the HTML, so the first paint is already right on every width.
// Doubled selectors win over the single classes that React Native for web makes.
const tablet = `@media (min-width: ${breakpoints.tablet}px)`;
const desktop = `@media (min-width: ${breakpoints.desktop}px)`;

export const globalCss = `
@font-face { font-family: Inter; src: url(/fonts/inter.woff2) format('woff2'); font-weight: 400 700; font-display: optional; }
@font-face { font-family: Taka; src: url(/fonts/taka.woff2) format('woff2'); font-weight: 400 700; font-display: swap; unicode-range: U+09F3; }
body { background: ${colors.background}; font-family: ${fontFamily}; overscroll-behavior-y: none; -webkit-tap-highlight-color: transparent; }
button, a, [role=button] { touch-action: manipulation; }
input, select, textarea { font-size: 16px; scroll-margin: ${space.xxl}px 0 72px; }
:focus-visible { outline: 3px solid ${colors.primary}; outline-offset: 2px; }
[tabindex="-1"]:focus-visible { outline: none; }

[data-page][data-page] { width: 100%; max-width: ${contentWidth}px; margin: 0 auto; padding: ${space.lg}px; }
[data-only=desktop][data-only] { display: none; }
[data-grid][data-grid] { display: grid; grid-template-columns: minmax(0, 1fr); gap: ${space.lg}px; align-items: start; }
[data-numbers][data-numbers] { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: ${space.sm}px; }
${tablet} { [data-numbers][data-numbers] { grid-template-columns: repeat(4, minmax(0, 1fr)); gap: ${space.lg}px; } }
${tablet} { [data-page][data-page] { padding: ${space.xl}px; } [data-grid][data-grid] { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
${desktop} {
  [data-only=desktop][data-only] { display: flex; }
  [data-only=phone][data-only] { display: none; }
}

/* The search page. A phone shows the list or the map, a desktop shows the map next to the list. */
[data-panes][data-panes] { flex-direction: row; }
[data-panes=list] [data-pane=map][data-pane], [data-panes=map] [data-pane=list][data-pane] { display: none; }
${desktop} {
  [data-panes=map] [data-pane=list][data-pane] { display: flex; flex: 0 0 440px; }
  [data-panes=map] [data-pane=list] [data-grid][data-grid] { grid-template-columns: minmax(0, 1fr); }
}
/* Scrolls sideways up to the edges of the page. */
[data-side-row][data-side-row] { margin: 0 -${space.lg}px; }
[data-side-row] > div { padding: 0 ${space.lg}px; }
${tablet} { [data-side-row][data-side-row] { margin: 0 -${space.xl}px; } [data-side-row] > div { padding: 0 ${space.xl}px; } }
[data-search-bar][data-search-bar] { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: ${space.sm}px; width: 100%; max-width: ${contentWidth}px; margin: 0 auto; padding: ${space.sm}px ${space.lg}px; }
${tablet} { [data-search-bar][data-search-bar] { grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr) auto; padding: ${space.md}px ${space.xl}px; } }
/* Room for the fields under it, also on the smallest phones. */
[data-picker-map][data-picker-map] { flex: 0 0 40%; min-height: 0; }
[data-overlay=full] [data-panel] { container-type: size; }
/* The keyboard is open: what is typed matters more. */
@container (max-height: 440px) { [data-picker-map][data-picker-map] { display: none; } }
${tablet} { [data-overlay=full] [data-panel] { container-type: normal; } [data-picker-map][data-picker-map] { flex-basis: 280px; } }
[data-map] { position: relative; width: 100%; height: 100%; overflow: hidden; background: ${colors.neutralFill}; }
[data-map-cover] { position: absolute; inset: 0; display: flex; flex-direction: column; align-items: center; justify-content: center; background: ${colors.background}; }
[data-pin] { width: 44px; height: 44px; display: flex; align-items: center; justify-content: center; }
[data-pin] > div { box-sizing: border-box; min-width: 32px; height: 32px; padding: 0 6px; display: flex; align-items: center; justify-content: center; border: 2px solid ${colors.white}; border-radius: ${radius.full}px;
  color: ${colors.white}; background: ${colors.primary}; font: 700 14px/20px ${fontFamily}; transition: transform ${durations.change}ms ${curves.out}; }
[data-pin=full] > div { background: ${colors.danger}; }
[data-pin=group] > div { min-width: 40px; height: 40px; color: ${colors.deepPurple}; background: ${colors.lightLavender}; border-color: ${colors.primary}; }
[data-pin][data-best] > div { box-shadow: 0 0 0 3px ${colors.lavender}; }
[data-pin][data-selected] > div { background: ${colors.deepPurple}; transform: scale(1.25); }
[data-me] { width: 18px; height: 18px; box-sizing: border-box; border: 3px solid ${colors.white}; border-radius: ${radius.full}px; background: ${colors.info}; box-shadow: 0 0 0 2px ${colors.info}; }

[data-enter][data-enter] { animation: page-in ${durations.page}ms ${curves.out}; }
[data-shimmer][data-shimmer] { animation: shimmer ${durations.shimmer}ms ease-in-out infinite alternate; }
[data-spin][data-spin] { animation: spin ${durations.spin}ms linear infinite; }
[data-stars] { display: flex; margin: 0 -${space.sm}px; }
[data-stars] label { position: relative; display: flex; align-items: center; justify-content: center; width: 52px; height: 48px; cursor: pointer; border-radius: ${radius.md}px; }
[data-stars] input { position: absolute; inset: 0; width: 100%; height: 100%; margin: 0; opacity: 0; cursor: pointer; }
[data-stars] label:has(:focus-visible) { outline: 3px solid ${colors.primary}; }
[data-tick] path { stroke-dasharray: 1; animation: tick ${durations.tick}ms ${curves.out}; }
@keyframes tick { from { stroke-dashoffset: 1; } }
@keyframes page-in { from { opacity: 0; transform: translateY(8px); } }
@keyframes shimmer { to { opacity: 0.45; } }
@keyframes spin { to { transform: rotate(360deg); } }

[data-overlay] { position: fixed; inset: 0; display: flex; align-items: flex-end; justify-content: center; z-index: ${layers.sheet}; }
[data-overlay=dialog] { align-items: center; padding: ${space.lg}px; z-index: ${layers.dialog}; }
[data-backdrop] { position: absolute; inset: 0; background: ${colors.backdrop}; animation: fade-in ${durations.open}ms ${curves.open}; }
[data-panel] { position: relative; box-sizing: border-box; display: flex; flex-direction: column; width: 100%; max-width: 480px; max-height: 90%;
  background: ${colors.white}; border-radius: ${radius.card}px ${radius.card}px 0 0; overflow: hidden; animation: sheet-in ${durations.open}ms ${curves.open}; }
[data-overlay=dialog] [data-panel] { border-radius: ${radius.card}px; animation-name: dialog-in; }
[data-overlay=full] [data-panel] { height: 100%; max-height: none; border-radius: 0; }
[data-scroll-area][data-scroll-area] { overscroll-behavior: contain; }
[data-drag-handle] { touch-action: none; cursor: grab; padding: ${space.md}px 0 ${space.sm}px; flex-shrink: 0; }
[data-grip] { width: 40px; height: 4px; margin: 0 auto; border-radius: 2px; background: ${colors.border}; }
[data-closing] [data-backdrop] { animation: fade-out ${durations.close}ms ${curves.in} forwards; }
[data-closing] [data-panel] { animation: sheet-out ${durations.close}ms ${curves.in} forwards; }
[data-closing][data-overlay=dialog] [data-panel] { animation-name: dialog-out; }
${tablet} {
  [data-overlay] { align-items: center; padding: ${space.xl}px; }
  [data-panel] { border-radius: ${radius.card}px; animation-name: dialog-in; }
  [data-closing] [data-panel] { animation-name: dialog-out; }
  [data-drag-handle] { display: none; }
  [data-overlay=full] [data-panel] { height: auto; max-width: 640px; max-height: 90%; border-radius: ${radius.card}px; }
}
@keyframes fade-in { from { opacity: 0; } }
@keyframes fade-out { to { opacity: 0; } }
@keyframes sheet-in { from { transform: translateY(100%); } }
@keyframes sheet-out { to { transform: translateY(100%); } }
@keyframes dialog-in { from { opacity: 0; transform: translateY(8px); } }
@keyframes dialog-out { to { opacity: 0; transform: translateY(8px); } }

[data-toasts] { position: fixed; z-index: ${layers.toast}; left: 0; right: 0; bottom: calc(72px + env(safe-area-inset-bottom)); padding: 0 ${space.lg}px;
  display: flex; flex-direction: column; align-items: center; gap: ${space.sm}px; pointer-events: none; }
[data-toast] { width: 100%; max-width: 480px; pointer-events: auto; animation: dialog-in ${durations.page}ms ${curves.out}; }
${desktop} { [data-toasts] { bottom: ${space.xl}px; } }

@media (prefers-reduced-motion: reduce) {
  *, ::before, ::after { animation-duration: .01ms !important; animation-iteration-count: 1 !important; transition-duration: .01ms !important; scroll-behavior: auto !important; }
  [data-enter][data-enter], [data-panel], [data-backdrop], [data-toast], [data-shimmer][data-shimmer], [data-spin][data-spin], [data-tick] path { animation: none !important; }
}`;
