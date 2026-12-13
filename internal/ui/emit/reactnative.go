package emit

import (
	"fmt"
	"strings"

	"github.com/rentonhead/sailyard/internal/ui/theme"
)

func tsColor(r theme.Role) string {
	if r.Alpha < 1 {
		c := r.Color.Quantize()
		return fmt.Sprintf("'rgba(%d, %d, %d, %s)'", int(c.R*255+0.5), int(c.G*255+0.5), int(c.B*255+0.5), num(r.Alpha))
	}
	return "'" + r.Color.Hex() + "'"
}

// rnFamily is the system font family for a text style until brand fonts
// are added. Rounded has no system family name on either platform.
func rnFamily(t theme.Theme, heading bool) string {
	switch systemDesign(t, heading) {
	case "serif":
		return "Platform.select({ ios: 'Georgia', default: 'serif' })"
	case "monospaced":
		return "Platform.select({ ios: 'Menlo', default: 'monospace' })"
	}
	return "undefined"
}

// ReactNative writes the theme, a Button and a TabBar for React Native.
func ReactNative(t theme.Theme) []File {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("%s\nimport { Platform, type TextStyle } from 'react-native';\n\n", header(t, "//"))
	w("export const light = {\n")
	for _, r := range t.Light.Roles {
		w("  %s: %s,\n", r.Name, tsColor(r))
	}
	w("};\n\nexport type Colors = { [K in keyof typeof light]: string };\n\nexport const dark: Colors = {\n")
	for _, r := range t.Dark.Roles {
		w("  %s: %s,\n", r.Name, tsColor(r))
	}
	w("};\n\n/** Spacing on a 4-point grid: space[4] is 16. */\nexport const space = {\n")
	for _, s := range t.Space {
		w("  %s: %s,\n", s.Name, num(s.Value))
	}
	w("} as const;\n\nexport const radius = {\n")
	for _, s := range t.Radius {
		w("  %s: %s,\n", s.Name, num(s.Value))
	}
	button := num(t.ButtonRadius)
	if t.ButtonRadius < 0 {
		button = "999" // pill
	}
	w("  button: %s,\n  full: 999,\n} as const;\n\n", button)
	w("export const size = {\n  /** Height of fields and medium buttons. */\n  control: %s,\n", num(t.Control))
	w("  controlSmall: %s,\n  controlLarge: %s,\n", num(t.ControlSmall), num(t.ControlLarge))
	w("  /** The smallest tap area each platform recommends. */\n  minTapTarget: Platform.select({ ios: 44, default: 48 }),\n} as const;\n\n")
	w("/**\n * The type scale. Text scales with the system font size setting.\n")
	w(" * The design language's fonts are %s; until they are loaded,\n", fontsList(t))
	w(" * the system font is used.\n */\nexport const text = {\n")
	for _, s := range t.Text {
		w("  %s: {\n    fontFamily: %s,\n    fontSize: %s,\n    lineHeight: %s,\n    fontWeight: '%d',\n", s.Name, rnFamily(t, s.Heading), num(s.Size), num(s.LineHeight), s.Weight)
		if s.Tracking != 0 {
			w("    letterSpacing: %s,\n", num(s.Tracking))
		}
		w("  },\n")
	}
	w("} satisfies Record<string, TextStyle>;\n\n")
	w("export const motion = {\n  fast: %d,\n  normal: %d,\n  slow: %d,\n} as const;\n\n", t.Motion.Fast, t.Motion.Normal, t.Motion.Slow)
	lang := t.Language
	w(`export type Look = {
  /** The main button: one colour, a gradient of two neighbouring hues, or one colour on a soft shadow of itself. */
  primaryButton: 'solid' | 'gradient' | 'raised';
  /** What a button does while held on iOS. Android keeps its ripple. With Reduce Motion on, 'scale' darkens instead. */
  press: 'darken' | 'scale' | 'fade';
  buttonWeight: TextStyle['fontWeight'];
  field: 'filled' | 'outlined' | 'underlined';
  /** How cards stand off the page. */
  depth: 'border' | 'shadow' | 'both';
};

`)
	w("/**\n * How the %s design language draws components. Change a value here to\n * restyle every component that reads it.\n */\n", lang.Name)
	w("export const look: Look = {\n  primaryButton: '%s',\n  press: '%s',\n  buttonWeight: '%d',\n  field: '%s',\n  depth: '%s',\n};\n",
		lang.Buttons.Primary, lang.Buttons.Press, lang.Buttons.Weight, lang.Fields, lang.Depth)
	tokens := b.String()

	index := header(t, "//") + `
import { useSyncExternalStore } from 'react';
import { AccessibilityInfo, useColorScheme } from 'react-native';

import { dark, light, look, motion, radius, size, space, text, type Colors, type Look } from './tokens';

export { dark, light, look, motion, radius, size, space, text, type Colors, type Look };

export type Theme = {
  dark: boolean;
  colors: Colors;
  space: typeof space;
  radius: typeof radius;
  size: typeof size;
  text: typeof text;
  motion: typeof motion;
  look: Look;
};

const lightTheme: Theme = { dark: false, colors: light, space, radius, size, text, motion, look };
const darkTheme: Theme = { dark: true, colors: dark, space, radius, size, text, motion, look };

/**
 * The theme for the current appearance. Use it for every colour, size and
 * text style instead of writing values in components:
 *
 *   const { colors, space, text } = useTheme();
 */
export function useTheme(): Theme {
  return useColorScheme() === 'dark' ? darkTheme : lightTheme;
}

// One subscription for the whole app, shared by every component.
let reduceMotion = false;
const listeners = new Set<() => void>();
const setReduceMotion = (on: boolean) => {
  reduceMotion = on;
  listeners.forEach((listener) => listener());
};
AccessibilityInfo.isReduceMotionEnabled().then(setReduceMotion, () => {});
AccessibilityInfo.addEventListener('reduceMotionChanged', setReduceMotion);

/** Whether the system's Reduce Motion setting is on. */
export function useReduceMotion(): boolean {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    () => reduceMotion,
  );
}
`
	return []File{
		{"theme/tokens.ts", tokens},
		{"theme/index.ts", index},
		{"components/Button.tsx", header(t, "//") + rnButton},
		{"components/TabBar.tsx", header(t, "//") + rnTabBar},
		{"components/TextField.tsx", header(t, "//") + rnTextField},
		{"components/ListRow.tsx", header(t, "//") + rnListRow},
		{"components/Card.tsx", header(t, "//") + rnCard},
		{"components/Tag.tsx", header(t, "//") + rnTag},
	}
}

const rnTabBar = `
import type { ReactNode } from 'react';
import { Pressable, StyleSheet, Text, View } from 'react-native';

import { useTheme } from '../theme';

export type Tab = {
  key: string;
  label: string;
  /** Draw the icon in the given colour and size, e.g. from the icon map. */
  icon: (props: { color: string; size: number; focused: boolean }) => ReactNode;
  /** A number or short text shown on the icon. */
  badge?: number | string;
};

export type TabBarProps = {
  tabs: Tab[];
  active: string;
  onChange: (key: string) => void;
  /** The bottom safe-area inset, e.g. useSafeAreaInsets().bottom. */
  bottomInset?: number;
};

/**
 * A bottom tab bar drawn with the theme. With Expo Router or React
 * Navigation, render it from the navigator's tabBar prop and map the
 * routes to tabs.
 */
export function TabBar({ tabs, active, onChange, bottomInset = 0 }: TabBarProps) {
  const { colors, space, text } = useTheme();

  return (
    <View
      accessibilityRole="tabbar"
      style={[
        styles.bar,
        {
          backgroundColor: colors.surface,
          borderTopColor: colors.border,
          paddingBottom: Math.max(bottomInset, space[2]),
          paddingTop: space[2],
        },
      ]}
    >
      {tabs.map((tab) => {
        const focused = tab.key === active;
        const color = focused ? colors.link : colors.textMuted;
        return (
          <Pressable
            key={tab.key}
            accessibilityRole="tab"
            accessibilityState={{ selected: focused }}
            accessibilityLabel={tab.badge ? tab.label + ', ' + tab.badge : tab.label}
            onPress={() => onChange(tab.key)}
            style={styles.tab}
          >
            <View>
              {tab.icon({ color, size: 24, focused })}
              {tab.badge !== undefined && tab.badge !== '' ? (
                <View style={[styles.badge, { backgroundColor: colors.danger, borderColor: colors.surface }]}>
                  <Text style={[text.caption, styles.badgeText, { color: colors.onDanger }]}>
                    {typeof tab.badge === 'number' && tab.badge > 99 ? '99+' : tab.badge}
                  </Text>
                </View>
              ) : null}
            </View>
            <Text numberOfLines={1} style={[text.caption, { color, marginTop: 2, fontWeight: focused ? '600' : '400' }]}>
              {tab.label}
            </Text>
          </Pressable>
        );
      })}
    </View>
  );
}

const styles = StyleSheet.create({
  bar: { flexDirection: 'row', borderTopWidth: StyleSheet.hairlineWidth },
  tab: { flex: 1, alignItems: 'center', justifyContent: 'center', minHeight: 48 },
  badge: {
    position: 'absolute',
    top: -4,
    left: 14,
    minWidth: 18,
    height: 18,
    borderRadius: 9,
    borderWidth: 2,
    paddingHorizontal: 4,
    alignItems: 'center',
    justifyContent: 'center',
  },
  badgeText: { fontSize: 11, lineHeight: 13, fontWeight: '700' },
});
`
