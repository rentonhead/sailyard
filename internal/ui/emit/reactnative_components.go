package emit

// The React Native components. They read colours, sizes and the design
// language's look from the theme, so these files are the same for every
// language.

const rnButton = `
import type { ReactNode } from 'react';
import { ActivityIndicator, Platform, Pressable, StyleSheet, Text, View, type ViewStyle } from 'react-native';

import { useReduceMotion, useTheme } from '../theme';

export type ButtonVariant =
  /** The one main action on a screen. */
  | 'primary'
  /** A light fill of the accent: a second action that still stands out. */
  | 'tonal'
  /** A border and no fill: a second action that stays quiet. */
  | 'outline'
  /** Text only: the least important actions, such as "Not now". */
  | 'ghost'
  /** Deletes or ends something. */
  | 'destructive';

export type ButtonSize = 'small' | 'medium' | 'large';

export type ButtonProps = {
  title: string;
  onPress?: () => void;
  variant?: ButtonVariant;
  size?: ButtonSize;
  disabled?: boolean;
  /** Shows a spinner and ignores presses. */
  loading?: boolean;
  /** Stretch to the width of the container. */
  fullWidth?: boolean;
  /** An icon before the title, drawn in the given colour and size. */
  icon?: (props: { color: string; size: number }) => ReactNode;
  accessibilityHint?: string;
  testID?: string;
};

const ripple = Platform.OS === 'android';

/**
 * The app's button. The design language decides the corners, how the
 * primary button is drawn and how a button reacts to a press (see look in
 * theme/tokens.ts).
 *
 *   <Button title="Continue" onPress={next} fullWidth />
 *   <Button title="Not now" variant="ghost" onPress={close} />
 */
export function Button({
  title,
  onPress,
  variant = 'primary',
  size = 'medium',
  disabled = false,
  loading = false,
  fullWidth = false,
  icon,
  accessibilityHint,
  testID,
}: ButtonProps) {
  const { colors, look, radius, size: sizes, space, text } = useTheme();
  const reduceMotion = useReduceMotion();
  const inactive = disabled || loading;
  const press = look.press === 'scale' && reduceMotion ? 'darken' : look.press;
  const height = { small: sizes.controlSmall, medium: sizes.control, large: sizes.controlLarge }[size];
  const gradient = variant === 'primary' && look.primaryButton === 'gradient';
  const raised = variant === 'primary' && look.primaryButton === 'raised';

  const { bg, pressedBg, fg } = {
    primary: { bg: colors.action, pressedBg: colors.actionPressed, fg: colors.onAction },
    tonal: { bg: colors.actionSubtle, pressedBg: colors.actionSubtle, fg: colors.onActionSubtle },
    outline: { bg: colors.surface, pressedBg: colors.surfaceMuted, fg: colors.text },
    ghost: { bg: 'transparent', pressedBg: colors.actionSubtle, fg: colors.link },
    destructive: { bg: colors.danger, pressedBg: colors.danger, fg: colors.onDanger },
  }[variant];
  // Fills that keep their colour when pressed darken with a layer instead.
  const layer = gradient || variant === 'tonal' || variant === 'destructive';

  // Grow the tap area to the platform minimum without changing the look.
  const slop = Math.max(0, (sizes.minTapTarget - height) / 2);

  const shadow = (pressed: boolean): ViewStyle => {
    if (!raised) return {};
    if (ripple) return { elevation: pressed ? 1 : 3, shadowColor: colors.action };
    return {
      boxShadow: [{ offsetX: 0, offsetY: pressed ? 2 : 6, blurRadius: pressed ? 4 : 12, color: colors.actionShadow }],
    };
  };

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ disabled: inactive, busy: loading }}
      accessibilityHint={accessibilityHint}
      disabled={inactive}
      onPress={onPress}
      hitSlop={slop}
      testID={testID}
      android_ripple={{ color: variant === 'ghost' || variant === 'outline' ? colors.actionSubtle : 'rgba(255, 255, 255, 0.24)' }}
      style={({ pressed }) => {
        const held = pressed && !ripple;
        return [
          styles.base,
          {
            minHeight: height,
            paddingHorizontal: size === 'small' ? space[3] : size === 'medium' ? space[5] : space[6],
            borderRadius: radius.button,
            backgroundColor: held && press === 'darken' ? pressedBg : bg,
            // Gradients need the New Architecture; elsewhere the solid
            // colour underneath shows.
            experimental_backgroundImage: gradient
              ? 'linear-gradient(to right, ' + colors.action + ', ' + colors.actionGradient + ')'
              : undefined,
            borderColor: colors.borderStrong,
            borderWidth: variant === 'outline' ? 1 : 0,
            alignSelf: fullWidth ? 'stretch' : 'flex-start',
            overflow: ripple ? 'hidden' : 'visible',
            opacity: disabled ? 0.4 : held && press === 'fade' ? 0.7 : 1,
            transform: [{ scale: held && press === 'scale' ? 0.96 : 1 }],
          },
          shadow(held),
        ];
      }}
    >
      {({ pressed }) => (
        <>
          {layer && pressed && !ripple && press === 'darken' ? (
            <View pointerEvents="none" style={[StyleSheet.absoluteFill, styles.layer, { borderRadius: radius.button }]} />
          ) : null}
          {loading ? (
            <ActivityIndicator color={fg} />
          ) : (
            <View style={[styles.row, { gap: space[2] }]}>
              {icon?.({ color: fg, size: size === 'small' ? 16 : 20 })}
              <Text
                numberOfLines={1}
                style={[size === 'small' ? text.subhead : text.body, { color: fg, fontWeight: look.buttonWeight }]}
              >
                {title}
              </Text>
            </View>
          )}
        </>
      )}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: { alignItems: 'center', justifyContent: 'center' },
  row: { flexDirection: 'row', alignItems: 'center' },
  layer: { backgroundColor: 'rgba(0, 0, 0, 0.12)' },
});
`

const rnTextField = `
import { useState } from 'react';
import { Text, TextInput, View, type TextInputProps, type TextStyle } from 'react-native';

import { useTheme } from '../theme';

export type TextFieldProps = Omit<TextInputProps, 'style' | 'placeholderTextColor' | 'selectionColor'> & {
  label: string;
  /** A line of help under the field. */
  message?: string;
  /** Replaces the help line and marks the field as wrong. */
  error?: string;
};

/**
 * A labelled text field with an optional help line or error. It takes
 * every TextInput prop as well.
 *
 *   <TextField label="Email" value={email} onChangeText={setEmail}
 *     keyboardType="email-address" autoComplete="email" />
 */
export function TextField({ label, message, error, editable = true, onFocus, onBlur, ...input }: TextFieldProps) {
  const { colors, look, radius, size, space, text } = useTheme();
  const [focused, setFocused] = useState(false);
  // The line or border: thicker and in the focus colour while typing, in
  // the danger colour when there's an error.
  const line = error ? colors.danger : focused ? colors.focus : colors.borderStrong;
  const width = error || focused ? 2 : 1;

  const box: TextStyle =
    look.field === 'filled'
      ? {
          backgroundColor: colors.surfaceMuted,
          borderTopLeftRadius: radius.sm,
          borderTopRightRadius: radius.sm,
          borderBottomWidth: width,
          borderColor: line,
          paddingHorizontal: space[3],
        }
      : look.field === 'outlined'
        ? {
            backgroundColor: colors.surface,
            borderRadius: radius.sm,
            borderWidth: width,
            borderColor: line,
            // Keep the text still when the border grows.
            paddingHorizontal: space[3] - (width - 1),
          }
        : { borderBottomWidth: width, borderColor: line };

  return (
    <View style={{ gap: space[2], opacity: editable ? 1 : 0.5 }}>
      <Text style={[text.subhead, { color: colors.text }]}>{label}</Text>
      <TextInput
        {...input}
        editable={editable}
        accessibilityLabel={label}
        accessibilityHint={error ?? message}
        onFocus={(e) => {
          setFocused(true);
          onFocus?.(e);
        }}
        onBlur={(e) => {
          setFocused(false);
          onBlur?.(e);
        }}
        placeholderTextColor={colors.textMuted}
        selectionColor={colors.link}
        // A line height on a TextInput shifts the text on iOS.
        style={[text.body, { lineHeight: undefined, color: colors.text, minHeight: size.control }, box]}
      />
      {error ? (
        <Text accessibilityLiveRegion="polite" style={[text.footnote, { color: colors.onDangerSubtle }]}>
          {error}
        </Text>
      ) : message ? (
        <Text style={[text.footnote, { color: colors.textMuted }]}>{message}</Text>
      ) : null}
    </View>
  );
}
`

const rnListRow = `
import type { ReactNode } from 'react';
import { Platform, Pressable, StyleSheet, Text, View } from 'react-native';

import { useTheme } from '../theme';

export type ListRowProps = {
  title: string;
  subtitle?: string;
  /** Draws the icon in the given colour and size, e.g. from the icon map. */
  icon?: (props: { color: string; size: number }) => ReactNode;
  value?: string;
  /** Shows a chevron, for rows that open another screen. */
  chevron?: boolean;
  onPress?: () => void;
  testID?: string;
};

/**
 * A row for lists and settings screens: an icon, a title with an optional
 * subtitle, and a value or chevron at the end. Put rows in a Card or a
 * FlatList.
 *
 *   <ListRow title="Notifications" value="On" chevron onPress={openNotifications} />
 */
export function ListRow({ title, subtitle, icon, value, chevron = false, onPress, testID }: ListRowProps) {
  const { colors, radius, size, space, text } = useTheme();

  const content = (
    <>
      {icon ? (
        <View style={[styles.icon, { backgroundColor: colors.actionSubtle, borderRadius: radius.sm }]}>
          {icon({ color: colors.onActionSubtle, size: 18 })}
        </View>
      ) : null}
      <View style={styles.titles}>
        <Text style={[text.body, { color: colors.text }]}>{title}</Text>
        {subtitle ? <Text style={[text.footnote, { color: colors.textMuted }]}>{subtitle}</Text> : null}
      </View>
      {value ? <Text style={[text.body, { color: colors.textMuted }]}>{value}</Text> : null}
      {chevron ? <View style={[styles.chevron, { borderColor: colors.textMuted }]} /> : null}
    </>
  );

  const row = { minHeight: size.minTapTarget, paddingVertical: space[2], gap: space[3] };

  if (!onPress) {
    return (
      <View accessible style={[styles.row, row]} testID={testID}>
        {content}
      </View>
    );
  }
  return (
    <Pressable
      accessibilityRole="button"
      onPress={onPress}
      testID={testID}
      android_ripple={{ color: colors.surfaceMuted }}
      style={({ pressed }) => [
        styles.row,
        row,
        { backgroundColor: pressed && Platform.OS !== 'android' ? colors.surfaceMuted : 'transparent' },
      ]}
    >
      {content}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: 'row', alignItems: 'center' },
  icon: { width: 32, height: 32, alignItems: 'center', justifyContent: 'center' },
  titles: { flex: 1, gap: 2 },
  // A chevron drawn with two borders, so no icon set is needed.
  chevron: { width: 8, height: 8, borderTopWidth: 2, borderRightWidth: 2, transform: [{ rotate: '45deg' }], marginRight: 4 },
});
`

const rnCard = `
import type { ReactNode } from 'react';
import { type StyleProp, View, type ViewStyle } from 'react-native';

import { useTheme } from '../theme';

export type CardProps = {
  children: ReactNode;
  /** Inner spacing; space[4] by default. */
  padding?: number;
  style?: StyleProp<ViewStyle>;
};

/** A card: the raised surface with this design language's corners and depth. */
export function Card({ children, padding, style }: CardProps) {
  const { colors, look, radius, space } = useTheme();
  return (
    <View
      style={[
        { backgroundColor: colors.surface, borderRadius: radius.lg, padding: padding ?? space[4] },
        look.depth !== 'shadow' && { borderWidth: 1, borderColor: colors.border },
        look.depth !== 'border' && {
          boxShadow: [
            look.depth === 'both'
              ? { offsetX: 0, offsetY: 1, blurRadius: 4, color: 'rgba(0, 0, 0, 0.08)' }
              : { offsetX: 0, offsetY: 4, blurRadius: 12, color: 'rgba(0, 0, 0, 0.08)' },
          ],
        },
        style,
      ]}
    >
      {children}
    </View>
  );
}
`

const rnTag = `
import { Text, View } from 'react-native';

import { useTheme } from '../theme';

export type TagTone = 'neutral' | 'accent' | 'success' | 'warning' | 'danger' | 'info';

/**
 * A small label for a status or a category: "New", "Paid", "3 left".
 *
 *   <Tag label="Paid" tone="success" />
 */
export function Tag({ label, tone = 'neutral' }: { label: string; tone?: TagTone }) {
  const { colors, radius, space, text } = useTheme();
  const [fg, bg] = {
    neutral: [colors.textMuted, colors.surfaceMuted],
    accent: [colors.onActionSubtle, colors.actionSubtle],
    success: [colors.onSuccessSubtle, colors.successSubtle],
    warning: [colors.onWarningSubtle, colors.warningSubtle],
    danger: [colors.onDangerSubtle, colors.dangerSubtle],
    info: [colors.onInfoSubtle, colors.infoSubtle],
  }[tone];
  return (
    <View
      style={{
        alignSelf: 'flex-start',
        backgroundColor: bg,
        borderRadius: radius.xs,
        paddingHorizontal: space[2],
        paddingVertical: 3,
      }}
    >
      <Text numberOfLines={1} style={[text.caption, { color: fg, fontWeight: '600' }]}>
        {label}
      </Text>
    </View>
  );
}
`
