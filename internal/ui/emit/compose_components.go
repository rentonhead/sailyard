package emit

// composeComponents are the Compose components. They read colours, sizes
// and the design language's look from AppTheme.kt, so the file is the same
// for every language. Nothing here needs material-icons: the chevron is
// drawn, and icons come in as slots.
const composeComponents = `
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Badge
import androidx.compose.material3.BadgedBox
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonColors
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.LocalContentColor
import androidx.compose.material3.LocalMinimumInteractiveComponentSize
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.NavigationBarItemDefaults
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TextField
import androidx.compose.material3.TextFieldDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.scale
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.RectangleShape
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp

enum class AppButtonVariant {
    /** The one main action on a screen. */
    Primary,

    /** A light fill of the accent: a second action that still stands out. */
    Tonal,

    /** A border and no fill: a second action that stays quiet. */
    Outline,

    /** Text only: the least important actions, such as "Not now". */
    Ghost,

    /** Deletes or ends something. */
    Destructive,
}

enum class AppButtonSize { Small, Medium, Large }

/**
 * The app's button: five variants in three sizes. The design language
 * decides the shape and how the primary button is drawn (see AppLook).
 * Presses show Material's ripple. Material buttons are never shorter than
 * 40.dp, so small buttons are at least that tall.
 *
 *     AppButton("Continue", onClick = ::next, fullWidth = true)
 *     AppButton("Not now", onClick = ::close, variant = AppButtonVariant.Ghost)
 */
@Composable
fun AppButton(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    variant: AppButtonVariant = AppButtonVariant.Primary,
    size: AppButtonSize = AppButtonSize.Medium,
    enabled: Boolean = true,
    loading: Boolean = false,
    fullWidth: Boolean = false,
    icon: (@Composable () -> Unit)? = null,
) {
    val colors = AppTheme.colors
    val height = when (size) {
        AppButtonSize.Small -> AppSize.controlSmall
        AppButtonSize.Medium -> AppSize.control
        AppButtonSize.Large -> AppSize.controlLarge
    }
    val padding = PaddingValues(
        horizontal = when (size) {
            AppButtonSize.Small -> AppSpace.s3
            AppButtonSize.Medium -> AppSpace.s5
            AppButtonSize.Large -> AppSpace.s6
        },
    )
    val active = enabled && !loading
    val gradient = variant == AppButtonVariant.Primary && AppLook.primaryButton == AppPrimaryButton.Gradient && active
    val raised = variant == AppButtonVariant.Primary && AppLook.primaryButton == AppPrimaryButton.Raised && active
    val fg = when (variant) {
        AppButtonVariant.Primary -> colors.onAction
        AppButtonVariant.Tonal -> colors.onActionSubtle
        AppButtonVariant.Outline -> colors.text
        AppButtonVariant.Ghost -> colors.link
        AppButtonVariant.Destructive -> colors.onDanger
    }
    val base = modifier
        .heightIn(min = height)
        .then(if (fullWidth) Modifier.fillMaxWidth() else Modifier)
        .then(
            if (raised) {
                Modifier.shadow(6.dp, AppButtonShape, ambientColor = colors.action, spotColor = colors.action)
            } else {
                Modifier
            },
        )
        .then(
            if (gradient) {
                Modifier.background(Brush.horizontalGradient(listOf(colors.action, colors.actionGradient)), AppButtonShape)
            } else {
                Modifier
            },
        )
    val style = (if (size == AppButtonSize.Small) MaterialTheme.typography.bodyMedium else MaterialTheme.typography.bodyLarge)
        .copy(fontWeight = AppLook.buttonWeight)
    val content: @Composable RowScope.() -> Unit = {
        if (loading) {
            CircularProgressIndicator(modifier = Modifier.size(20.dp), color = fg, strokeWidth = 2.dp)
        } else {
            if (icon != null) {
                icon()
                Spacer(Modifier.width(AppSpace.s2))
            }
            Text(text, style = style, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
    }
    // A loading button is disabled but keeps its colours, so the spinner
    // stays visible on it.
    val container = when {
        gradient -> Color.Transparent
        variant == AppButtonVariant.Tonal -> colors.actionSubtle
        variant == AppButtonVariant.Destructive -> colors.danger
        else -> colors.action
    }
    val filled = if (loading) {
        ButtonDefaults.buttonColors(containerColor = container, contentColor = fg, disabledContainerColor = container, disabledContentColor = fg)
    } else {
        ButtonDefaults.buttonColors(containerColor = container, contentColor = fg)
    }
    // Material reserves 48.dp around a smaller button, and the gradient and
    // shadow above would be drawn on that larger box. Turning the reserve
    // off keeps them on the button; touches are still caught 48.dp wide,
    // because the system widens small touch targets on its own.
    CompositionLocalProvider(LocalMinimumInteractiveComponentSize provides Dp.Unspecified) {
        AppButtonBody(variant, onClick, base, active, loading, fg, filled, padding, content)
    }
}

@Composable
private fun AppButtonBody(
    variant: AppButtonVariant,
    onClick: () -> Unit,
    base: Modifier,
    active: Boolean,
    loading: Boolean,
    fg: Color,
    filled: ButtonColors,
    padding: PaddingValues,
    content: @Composable RowScope.() -> Unit,
) {
    val colors = AppTheme.colors
    when (variant) {
        AppButtonVariant.Outline -> OutlinedButton(
            onClick = onClick,
            modifier = base,
            enabled = active,
            shape = AppButtonShape,
            border = BorderStroke(1.dp, colors.borderStrong),
            colors = if (loading) {
                ButtonDefaults.outlinedButtonColors(contentColor = fg, disabledContentColor = fg)
            } else {
                ButtonDefaults.outlinedButtonColors(contentColor = fg)
            },
            contentPadding = padding,
            content = content,
        )
        AppButtonVariant.Ghost -> TextButton(
            onClick = onClick,
            modifier = base,
            enabled = active,
            shape = AppButtonShape,
            colors = if (loading) {
                ButtonDefaults.textButtonColors(contentColor = fg, disabledContentColor = fg)
            } else {
                ButtonDefaults.textButtonColors(contentColor = fg)
            },
            contentPadding = padding,
            content = content,
        )
        else -> Button(
            onClick = onClick,
            modifier = base,
            enabled = active,
            shape = AppButtonShape,
            // A gradient is drawn behind a see-through button.
            colors = filled,
            contentPadding = padding,
            content = content,
        )
    }
}

/**
 * A text field in this design language's style: filled, outlined or
 * underlined. The label is Material's own, so it floats and is read out
 * with the field.
 *
 *     AppTextField(email, { email = it }, label = "Email")
 */
@Composable
fun AppTextField(
    value: String,
    onValueChange: (String) -> Unit,
    label: String,
    modifier: Modifier = Modifier,
    placeholder: String? = null,
    /** A line of help under the field. */
    message: String? = null,
    /** Replaces the help line and marks the field as wrong. */
    error: String? = null,
    secure: Boolean = false,
    enabled: Boolean = true,
    keyboardOptions: KeyboardOptions = KeyboardOptions.Default,
) {
    val colors = AppTheme.colors
    val support: (@Composable () -> Unit)? = (error ?: message)?.let { line -> { Text(line) } }
    val hint: (@Composable () -> Unit)? = placeholder?.let { line -> { Text(line) } }
    val visual = if (secure) PasswordVisualTransformation() else VisualTransformation.None
    if (AppLook.field == AppFieldLook.Outlined) {
        OutlinedTextField(
            value = value,
            onValueChange = onValueChange,
            modifier = modifier.fillMaxWidth(),
            enabled = enabled,
            label = { Text(label) },
            placeholder = hint,
            supportingText = support,
            isError = error != null,
            visualTransformation = visual,
            keyboardOptions = keyboardOptions,
            singleLine = true,
            shape = RoundedCornerShape(AppRadius.sm),
            colors = OutlinedTextFieldDefaults.colors(
                focusedBorderColor = colors.focus,
                unfocusedBorderColor = colors.borderStrong,
                errorBorderColor = colors.danger,
                cursorColor = colors.link,
                focusedLabelColor = colors.link,
                errorSupportingTextColor = colors.onDangerSubtle,
            ),
        )
    } else {
        val fill = if (AppLook.field == AppFieldLook.Filled) colors.surfaceMuted else Color.Transparent
        TextField(
            value = value,
            onValueChange = onValueChange,
            modifier = modifier.fillMaxWidth(),
            enabled = enabled,
            label = { Text(label) },
            placeholder = hint,
            supportingText = support,
            isError = error != null,
            visualTransformation = visual,
            keyboardOptions = keyboardOptions,
            singleLine = true,
            shape = if (AppLook.field == AppFieldLook.Filled) {
                RoundedCornerShape(topStart = AppRadius.sm, topEnd = AppRadius.sm)
            } else {
                RectangleShape
            },
            colors = TextFieldDefaults.colors(
                focusedContainerColor = fill,
                unfocusedContainerColor = fill,
                errorContainerColor = fill,
                disabledContainerColor = fill,
                focusedIndicatorColor = colors.focus,
                unfocusedIndicatorColor = colors.borderStrong,
                errorIndicatorColor = colors.danger,
                cursorColor = colors.link,
                focusedLabelColor = colors.link,
                errorSupportingTextColor = colors.onDangerSubtle,
            ),
        )
    }
}

/** A card: the raised surface with this design language's corners and depth. */
@Composable
fun AppCard(
    modifier: Modifier = Modifier,
    padding: PaddingValues = PaddingValues(AppSpace.s4),
    content: @Composable ColumnScope.() -> Unit,
) {
    val colors = AppTheme.colors
    Card(
        modifier = modifier,
        shape = RoundedCornerShape(AppRadius.lg),
        colors = CardDefaults.cardColors(containerColor = colors.surface, contentColor = colors.text),
        elevation = CardDefaults.cardElevation(
            defaultElevation = when (AppLook.depth) {
                AppDepth.Shadow -> 2.dp
                AppDepth.Both -> 0.5.dp
                AppDepth.Border -> 0.dp
            },
        ),
        border = if (AppLook.depth == AppDepth.Shadow) null else BorderStroke(1.dp, colors.border),
    ) {
        Column(Modifier.padding(padding), content = content)
    }
}

/**
 * A row for lists and settings screens: an icon, a title with an optional
 * subtitle, and a value or chevron at the end.
 *
 *     AppListRow("Notifications", value = "On", chevron = true, onClick = ::openNotifications)
 */
@Composable
fun AppListRow(
    title: String,
    modifier: Modifier = Modifier,
    subtitle: String? = null,
    /** Drawn in the row's icon colour; any Icon or Image works. */
    icon: (@Composable () -> Unit)? = null,
    value: String? = null,
    /** Shows a chevron, for rows that open another screen. */
    chevron: Boolean = false,
    onClick: (() -> Unit)? = null,
) {
    val colors = AppTheme.colors
    val type = MaterialTheme.typography
    Row(
        modifier = modifier
            .fillMaxWidth()
            .then(if (onClick != null) Modifier.clickable(onClick = onClick) else Modifier)
            .heightIn(min = 48.dp)
            .padding(horizontal = AppSpace.s4, vertical = AppSpace.s2),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(AppSpace.s3),
    ) {
        if (icon != null) {
            Box(
                Modifier.size(32.dp).background(colors.actionSubtle, RoundedCornerShape(AppRadius.sm)),
                contentAlignment = Alignment.Center,
            ) {
                CompositionLocalProvider(LocalContentColor provides colors.onActionSubtle) { icon() }
            }
        }
        Column(Modifier.weight(1f)) {
            Text(title, style = type.bodyLarge, color = colors.text)
            if (subtitle != null) {
                Text(subtitle, style = type.bodyMedium, color = colors.textMuted)
            }
        }
        if (value != null) {
            Text(value, style = type.bodyLarge, color = colors.textMuted)
        }
        if (chevron) {
            // Drawn rather than taken from an icon set; mirrored right to left.
            val flip = if (LocalLayoutDirection.current == LayoutDirection.Rtl) -1f else 1f
            val tint = colors.textMuted
            Canvas(Modifier.size(width = 8.dp, height = 14.dp).scale(scaleX = flip, scaleY = 1f)) {
                val stroke = 2.dp.toPx()
                val mid = Offset(size.width, size.height / 2)
                drawLine(tint, Offset(0f, 0f), mid, stroke, StrokeCap.Round)
                drawLine(tint, mid, Offset(0f, size.height), stroke, StrokeCap.Round)
            }
        }
    }
}

enum class AppTagTone { Neutral, Accent, Success, Warning, Danger, Info }

/**
 * A small label for a status or a category: "New", "Paid", "3 left".
 *
 *     AppTag("Paid", tone = AppTagTone.Success)
 */
@Composable
fun AppTag(text: String, modifier: Modifier = Modifier, tone: AppTagTone = AppTagTone.Neutral) {
    val c = AppTheme.colors
    val (fg, bg) = when (tone) {
        AppTagTone.Neutral -> c.textMuted to c.surfaceMuted
        AppTagTone.Accent -> c.onActionSubtle to c.actionSubtle
        AppTagTone.Success -> c.onSuccessSubtle to c.successSubtle
        AppTagTone.Warning -> c.onWarningSubtle to c.warningSubtle
        AppTagTone.Danger -> c.onDangerSubtle to c.dangerSubtle
        AppTagTone.Info -> c.onInfoSubtle to c.infoSubtle
    }
    Text(
        text,
        modifier = modifier
            .background(bg, RoundedCornerShape(AppRadius.xs))
            .padding(horizontal = AppSpace.s2, vertical = 3.dp),
        style = MaterialTheme.typography.labelMedium,
        fontWeight = FontWeight.SemiBold,
        color = fg,
        maxLines = 1,
    )
}

/** One tab of AppTabBar. */
data class AppTab(
    val key: String,
    val label: String,
    val icon: @Composable () -> Unit,
    /** A number or short text on the icon; null for none. */
    val badge: String? = null,
)

/** A bottom tab bar: Material's NavigationBar in the theme's colours. */
@Composable
fun AppTabBar(
    tabs: List<AppTab>,
    selected: String,
    onSelect: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    val colors = AppTheme.colors
    NavigationBar(modifier = modifier, containerColor = colors.surface) {
        tabs.forEach { tab ->
            NavigationBarItem(
                selected = tab.key == selected,
                onClick = { onSelect(tab.key) },
                icon = {
                    if (tab.badge != null) {
                        BadgedBox(badge = { Badge { Text(tab.badge) } }) { tab.icon() }
                    } else {
                        tab.icon()
                    }
                },
                label = { Text(tab.label) },
                colors = NavigationBarItemDefaults.colors(
                    selectedIconColor = colors.onActionSubtle,
                    selectedTextColor = colors.text,
                    indicatorColor = colors.actionSubtle,
                    unselectedIconColor = colors.textMuted,
                    unselectedTextColor = colors.textMuted,
                ),
            )
        }
    }
}
`
