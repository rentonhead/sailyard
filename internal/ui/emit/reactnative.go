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
	w("export const size = {\n  /** Height of buttons and fields. */\n  control: %s,\n", num(t.Control))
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
	w("export const motion = {\n  fast: %d,\n  normal: %d,\n  slow: %d,\n} as const;\n", t.Motion.Fast, t.Motion.Normal, t.Motion.Slow)
	tokens := b.String()

	index := header(t, "//") + `
import { useColorScheme } from 'react-native';

import { dark, light, motion, radius, size, space, text, type Colors } from './tokens';

export { dark, light, motion, radius, size, space, text, type Colors };

export type Theme = {
  dark: boolean;
  colors: Colors;
  space: typeof space;
  radius: typeof radius;
  size: typeof size;
  text: typeof text;
  motion: typeof motion;
};

const lightTheme: Theme = { dark: false, colors: light, space, radius, size, text, motion };
const darkTheme: Theme = { dark: true, colors: dark, space, radius, size, text, motion };

/**
 * The theme for the current appearance. Use it for every colour, size and
 * text style instead of writing values in components:
 *
 *   const { colors, space, text } = useTheme();
 */
export function useTheme(): Theme {
  return useColorScheme() === 'dark' ? darkTheme : lightTheme;
}
`
	return []File{
		{"theme/tokens.ts", tokens},
		{"theme/index.ts", index},
		{"components/Button.tsx", header(t, "//") + rnButton},
		{"components/TabBar.tsx", header(t, "//") + rnTabBar},
	}
}

const rnButton = `
import type { ReactNode } from 'react';
import { ActivityIndicator, Platform, Pressable, StyleSheet, Text, View } from 'react-native';

import { useTheme } from '../theme';

export type ButtonVariant = 'primary' | 'secondary' | 'ghost' | 'destructive';

export type ButtonProps = {
  title: string;
  onPress?: () => void;
  variant?: ButtonVariant;
  disabled?: boolean;
  /** Shows a spinner and ignores presses. */
  loading?: boolean;
  /** Stretch to the width of the container. */
  fullWidth?: boolean;
  /** An icon before the title, sized and coloured by the caller. */
  icon?: ReactNode;
  accessibilityHint?: string;
  testID?: string;
};

export function Button({
  title,
  onPress,
  variant = 'primary',
  disabled = false,
  loading = false,
  fullWidth = false,
  icon,
  accessibilityHint,
  testID,
}: ButtonProps) {
  const { colors, radius, size, space, text } = useTheme();
  const inactive = disabled || loading;

  const look = {
    primary: { bg: colors.action, pressed: colors.actionPressed, fg: colors.onAction, border: undefined },
    secondary: { bg: colors.surface, pressed: colors.surfaceMuted, fg: colors.text, border: colors.borderStrong },
    ghost: { bg: 'transparent', pressed: colors.actionSubtle, fg: colors.link, border: undefined },
    destructive: { bg: colors.danger, pressed: colors.danger, fg: colors.onDanger, border: undefined },
  }[variant];

  // Grow the tap area to the platform minimum without changing the look.
  const slop = Math.max(0, (size.minTapTarget - size.control) / 2);

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ disabled: inactive, busy: loading }}
      accessibilityHint={accessibilityHint}
      disabled={inactive}
      onPress={onPress}
      hitSlop={slop}
      testID={testID}
      android_ripple={variant === 'ghost' ? { color: colors.actionSubtle } : { color: 'rgba(255, 255, 255, 0.2)' }}
      style={({ pressed }) => [
        styles.base,
        {
          minHeight: size.control,
          paddingHorizontal: space[5],
          borderRadius: radius.button,
          backgroundColor: pressed && Platform.OS === 'ios' ? look.pressed : look.bg,
          borderColor: look.border,
          borderWidth: look.border ? StyleSheet.hairlineWidth * 2 : 0,
          alignSelf: fullWidth ? 'stretch' : 'flex-start',
          opacity: disabled ? 0.4 : pressed && variant === 'destructive' && Platform.OS === 'ios' ? 0.85 : 1,
        },
      ]}
    >
      {loading ? (
        <ActivityIndicator color={look.fg} />
      ) : (
        <View style={styles.row}>
          {icon}
          <Text numberOfLines={1} style={[text.headline, { color: look.fg }]}>
            {title}
          </Text>
        </View>
      )}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: { alignItems: 'center', justifyContent: 'center', overflow: 'hidden' },
  row: { flexDirection: 'row', alignItems: 'center', gap: 8 },
});
`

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
        const color = focused ? colors.action : colors.textMuted;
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
