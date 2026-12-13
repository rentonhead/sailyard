package emit

// The Flutter widgets. They read colours, sizes and the design language's
// look from app_theme.dart, so these files are the same for every
// language.

const flutterButton = `
import 'package:flutter/material.dart';

import 'app_theme.dart';

enum AppButtonVariant {
  /// The one main action on a screen.
  primary,

  /// A light fill of the accent: a second action that still stands out.
  tonal,

  /// A border and no fill: a second action that stays quiet.
  outline,

  /// Text only: the least important actions, such as "Not now".
  ghost,

  /// Deletes or ends something.
  destructive,
}

enum AppButtonSize { small, medium, large }

/// The app's button: five variants in three sizes. The design language
/// decides the corners and how the primary button is drawn (see AppLook).
/// FilledButton, OutlinedButton and TextButton are themed too, so plain
/// Material buttons match.
///
///     AppButton(label: 'Continue', onPressed: next, fullWidth: true)
///     AppButton(label: 'Not now', variant: AppButtonVariant.ghost, onPressed: close)
class AppButton extends StatelessWidget {
  const AppButton({
    super.key,
    required this.label,
    required this.onPressed,
    this.variant = AppButtonVariant.primary,
    this.size = AppButtonSize.medium,
    this.loading = false,
    this.fullWidth = false,
    this.icon,
  });

  final String label;
  final VoidCallback? onPressed;
  final AppButtonVariant variant;
  final AppButtonSize size;

  /// Shows a spinner and ignores presses.
  final bool loading;

  /// Stretch to the width of the container.
  final bool fullWidth;
  final Widget? icon;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    final text = Theme.of(context).textTheme;
    final onTap = loading ? null : onPressed;
    final height = switch (size) {
      AppButtonSize.small => AppSize.controlSmall,
      AppButtonSize.medium => AppSize.control,
      AppButtonSize.large => AppSize.controlLarge,
    };
    final sizing = ButtonStyle(
      minimumSize: WidgetStatePropertyAll(Size(height, height)),
      padding: WidgetStatePropertyAll(EdgeInsets.symmetric(
        horizontal: switch (size) {
          AppButtonSize.small => AppSpace.s3,
          AppButtonSize.medium => AppSpace.s5,
          AppButtonSize.large => AppSpace.s6,
        },
      )),
      textStyle: WidgetStatePropertyAll(
        (size == AppButtonSize.small ? text.bodyMedium : text.bodyLarge)?.copyWith(fontWeight: AppLook.buttonWeight),
      ),
    );
    final style = sizing.merge(_style(colors));
    final child = loading
        ? SizedBox.square(
            dimension: 20,
            child: CircularProgressIndicator(strokeWidth: 2, color: _foreground(colors)),
          )
        : Text(label, maxLines: 1, overflow: TextOverflow.ellipsis);

    final Widget button = switch (variant) {
      AppButtonVariant.primary || AppButtonVariant.tonal || AppButtonVariant.destructive =>
        FilledButton.icon(onPressed: onTap, style: style, icon: loading ? null : icon, label: child),
      AppButtonVariant.outline =>
        OutlinedButton.icon(onPressed: onTap, style: style, icon: loading ? null : icon, label: child),
      AppButtonVariant.ghost =>
        TextButton.icon(onPressed: onTap, style: style, icon: loading ? null : icon, label: child),
    };
    return fullWidth ? SizedBox(width: double.infinity, child: button) : button;
  }

  // A loading button is disabled but keeps its colours, so the spinner
  // stays visible on it.
  ButtonStyle _style(AppColors colors) => switch (variant) {
        AppButtonVariant.primary => FilledButton.styleFrom(
            backgroundColor: colors.action,
            foregroundColor: colors.onAction,
            disabledBackgroundColor: loading ? colors.action : null,
            disabledForegroundColor: loading ? colors.onAction : null,
            elevation: AppLook.primaryButton == AppPrimaryButton.raised ? 3 : 0,
            shadowColor: colors.action,
            backgroundBuilder: AppLook.primaryButton == AppPrimaryButton.gradient ? _gradient(colors) : null,
          ),
        AppButtonVariant.tonal => FilledButton.styleFrom(
            backgroundColor: colors.actionSubtle,
            foregroundColor: colors.onActionSubtle,
            disabledBackgroundColor: loading ? colors.actionSubtle : null,
            disabledForegroundColor: loading ? colors.onActionSubtle : null,
          ),
        AppButtonVariant.outline => OutlinedButton.styleFrom(
            foregroundColor: colors.text,
            disabledForegroundColor: loading ? colors.text : null,
            side: BorderSide(color: colors.borderStrong),
          ),
        AppButtonVariant.ghost => TextButton.styleFrom(
            foregroundColor: colors.link,
            disabledForegroundColor: loading ? colors.link : null,
          ),
        AppButtonVariant.destructive => FilledButton.styleFrom(
            backgroundColor: colors.danger,
            foregroundColor: colors.onDanger,
            disabledBackgroundColor: loading ? colors.danger : null,
            disabledForegroundColor: loading ? colors.onDanger : null,
          ),
      };

  /// A left-to-right gradient of the action colour and its neighbour,
  /// drawn under the label. Disabled buttons stay flat.
  static ButtonLayerBuilder _gradient(AppColors colors) => (context, states, child) {
        if (states.contains(WidgetState.disabled)) return child ?? const SizedBox.shrink();
        return DecoratedBox(
          decoration: BoxDecoration(gradient: LinearGradient(colors: [colors.action, colors.actionGradient])),
          child: child,
        );
      };

  Color _foreground(AppColors colors) => switch (variant) {
        AppButtonVariant.primary => colors.onAction,
        AppButtonVariant.tonal => colors.onActionSubtle,
        AppButtonVariant.outline => colors.text,
        AppButtonVariant.ghost => colors.link,
        AppButtonVariant.destructive => colors.onDanger,
      };
}
`

const flutterComponents = `
import 'package:flutter/material.dart';

import 'app_theme.dart';

/// A labelled text field with an optional help line or error. The field's
/// fill, line and border come from the theme's inputDecorationTheme.
///
///     AppTextField(label: 'Email', controller: email, keyboardType: TextInputType.emailAddress)
///     AppTextField(label: 'Password', obscureText: true, error: passwordError)
class AppTextField extends StatelessWidget {
  const AppTextField({
    super.key,
    required this.label,
    this.controller,
    this.onChanged,
    this.hint,
    this.message,
    this.error,
    this.obscureText = false,
    this.keyboardType,
    this.autofillHints,
    this.enabled = true,
  });

  final String label;
  final TextEditingController? controller;
  final ValueChanged<String>? onChanged;
  final String? hint;

  /// A line of help under the field.
  final String? message;

  /// Replaces the help line and marks the field as wrong.
  final String? error;
  final bool obscureText;
  final TextInputType? keyboardType;
  final Iterable<String>? autofillHints;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    final text = Theme.of(context).textTheme;
    // Merged so screen readers read the label with the field.
    return MergeSemantics(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(label, style: text.bodyMedium?.copyWith(color: colors.text)),
          const SizedBox(height: AppSpace.s2),
          TextField(
            controller: controller,
            onChanged: onChanged,
            obscureText: obscureText,
            keyboardType: keyboardType,
            autofillHints: autofillHints,
            enabled: enabled,
            style: text.bodyLarge?.copyWith(color: colors.text),
            cursorColor: colors.link,
            decoration: InputDecoration(
              hintText: hint,
              helperText: message,
              errorText: error,
              constraints: const BoxConstraints(minHeight: AppSize.control),
            ),
          ),
        ],
      ),
    );
  }
}

/// A row for lists and settings screens: an icon, a title with an optional
/// subtitle, and a value or chevron at the end.
///
///     AppListRow(title: 'Notifications', icon: AppIcons.notifications, value: 'On', chevron: true, onTap: open)
class AppListRow extends StatelessWidget {
  const AppListRow({
    super.key,
    required this.title,
    this.subtitle,
    this.icon,
    this.value,
    this.chevron = false,
    this.onTap,
  });

  final String title;
  final String? subtitle;
  final IconData? icon;
  final String? value;

  /// Shows a chevron, for rows that open another screen.
  final bool chevron;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    return ListTile(
      onTap: onTap,
      leading: icon == null
          ? null
          : Container(
              width: 32,
              height: 32,
              decoration: BoxDecoration(
                color: colors.actionSubtle,
                borderRadius: BorderRadius.circular(AppRadius.sm),
              ),
              child: Icon(icon, size: 18, color: colors.onActionSubtle),
            ),
      title: Text(title),
      subtitle: subtitle == null ? null : Text(subtitle!),
      trailing: value == null && !chevron
          ? null
          : Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (value != null) Text(value!),
                if (chevron) Icon(Icons.chevron_right, color: colors.textMuted),
              ],
            ),
    );
  }
}

enum AppTagTone { neutral, accent, success, warning, danger, info }

/// A small label for a status or a category: "New", "Paid", "3 left".
///
///     AppTag('Paid', tone: AppTagTone.success)
class AppTag extends StatelessWidget {
  const AppTag(this.label, {super.key, this.tone = AppTagTone.neutral});

  final String label;
  final AppTagTone tone;

  @override
  Widget build(BuildContext context) {
    final c = AppColors.of(context);
    final (fg, bg) = switch (tone) {
      AppTagTone.neutral => (c.textMuted, c.surfaceMuted),
      AppTagTone.accent => (c.onActionSubtle, c.actionSubtle),
      AppTagTone.success => (c.onSuccessSubtle, c.successSubtle),
      AppTagTone.warning => (c.onWarningSubtle, c.warningSubtle),
      AppTagTone.danger => (c.onDangerSubtle, c.dangerSubtle),
      AppTagTone.info => (c.onInfoSubtle, c.infoSubtle),
    };
    return DecoratedBox(
      decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(AppRadius.xs)),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: AppSpace.s2, vertical: 3),
        child: Text(
          label,
          maxLines: 1,
          style: Theme.of(context).textTheme.labelMedium?.copyWith(color: fg, fontWeight: FontWeight.w600),
        ),
      ),
    );
  }
}
`
