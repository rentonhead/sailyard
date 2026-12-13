package emit

// swiftComponents are the SwiftUI components beyond buttons. They read
// their colours, sizes and look from AppTheme.swift, so the file is the
// same for every design language.
const swiftComponents = `
import SwiftUI

// MARK: - Text field

/// A labelled text field with an optional help line or error.
///
///     AppTextField("Email", text: $email, prompt: "name@example.com")
///         .textContentType(.emailAddress)
///         .keyboardType(.emailAddress)
///     AppTextField("Password", text: $password, secure: true, error: passwordError)
struct AppTextField: View {
    let label: String
    @Binding var text: String
    var prompt: String?
    var secure = false
    /// A line of help under the field.
    var message: String?
    /// Replaces the help line and marks the field as wrong.
    var error: String?

    @FocusState private var focused: Bool
    @Environment(\.isEnabled) private var isEnabled

    init(_ label: String, text: Binding<String>, prompt: String? = nil, secure: Bool = false, message: String? = nil, error: String? = nil) {
        self.label = label
        self._text = text
        self.prompt = prompt
        self.message = message
        self.error = error
        self.secure = secure
    }

    var body: some View {
        VStack(alignment: .leading, spacing: AppSpace.s2) {
            Text(label)
                .appFont(.subhead)
                .foregroundStyle(AppColor.text)
            field
                .appFont(.body)
                .foregroundStyle(AppColor.text)
                .tint(AppColor.link)
                .focused($focused)
                .padding(.horizontal, AppLook.field == .underlined ? 0 : AppSpace.s3)
                .frame(minHeight: AppSize.control)
                .background { container }
                .accessibilityLabel(label)
                .accessibilityHint(error ?? message ?? "")
            if let error {
                Label(error, systemImage: AppIcon.error.rawValue)
                    .appFont(.footnote)
                    .foregroundStyle(AppColor.onDangerSubtle)
            } else if let message {
                Text(message)
                    .appFont(.footnote)
                    .foregroundStyle(AppColor.textMuted)
            }
        }
        .opacity(isEnabled ? 1 : 0.5)
    }

    @ViewBuilder
    private var field: some View {
        let hint = prompt.map { Text($0).foregroundStyle(AppColor.textMuted) }
        if secure {
            SecureField(label, text: $text, prompt: hint)
        } else {
            TextField(label, text: $text, prompt: hint)
        }
    }

    /// The line or border: thicker and in the focus colour while typing,
    /// in the danger colour when there's an error.
    private var lineColor: Color {
        error != nil ? AppColor.danger : focused ? AppColor.focus : AppColor.borderStrong
    }

    private var lineWidth: CGFloat { error != nil || focused ? 2 : 1 }

    @ViewBuilder
    private var container: some View {
        let shape = RoundedRectangle(cornerRadius: AppRadius.sm, style: .continuous)
        switch AppLook.field {
        case .filled:
            shape.fill(AppColor.surfaceMuted)
                .overlay(alignment: .bottom) {
                    Rectangle().fill(lineColor).frame(height: lineWidth)
                }
                .clipShape(shape)
        case .outlined:
            shape.fill(AppColor.surface)
                .overlay { shape.strokeBorder(lineColor, lineWidth: lineWidth) }
        case .underlined:
            Rectangle().fill(lineColor).frame(height: lineWidth)
                .frame(maxHeight: .infinity, alignment: .bottom)
        }
    }
}

// MARK: - List row

/// A row for lists and settings screens: an icon, a title with an optional
/// subtitle, and a value or chevron at the end. Put it in a List, or in a
/// VStack inside .appCard().
///
///     AppListRow("Notifications", icon: .notifications, value: "On", chevron: true)
struct AppListRow: View {
    let title: String
    var subtitle: String?
    var icon: AppIcon?
    var value: String?
    /// Shows a chevron, for rows that open another screen.
    var chevron = false

    init(_ title: String, subtitle: String? = nil, icon: AppIcon? = nil, value: String? = nil, chevron: Bool = false) {
        self.title = title
        self.subtitle = subtitle
        self.icon = icon
        self.value = value
        self.chevron = chevron
    }

    var body: some View {
        HStack(spacing: AppSpace.s3) {
            if let icon {
                Image(icon: icon)
                    .font(.body)
                    .foregroundStyle(AppColor.onActionSubtle)
                    .frame(width: 32, height: 32)
                    .background(AppColor.actionSubtle, in: RoundedRectangle(cornerRadius: AppRadius.sm, style: .continuous))
                    .accessibilityHidden(true)
            }
            VStack(alignment: .leading, spacing: 2) {
                Text(title)
                    .appFont(.body)
                    .foregroundStyle(AppColor.text)
                if let subtitle {
                    Text(subtitle)
                        .appFont(.footnote)
                        .foregroundStyle(AppColor.textMuted)
                }
            }
            Spacer(minLength: AppSpace.s2)
            if let value {
                Text(value)
                    .appFont(.body)
                    .foregroundStyle(AppColor.textMuted)
            }
            if chevron {
                Image(systemName: "chevron.right")
                    .font(.footnote.weight(.semibold))
                    .foregroundStyle(AppColor.textMuted)
                    .accessibilityHidden(true)
            }
        }
        .frame(minHeight: AppSize.minTapTarget)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }
}

// MARK: - Tag

/// A small label for a status or a category: "New", "Paid", "3 left".
///
///     AppTag("Paid", tone: .success)
struct AppTag: View {
    enum Tone { case neutral, accent, success, warning, danger, info }

    let text: String
    var tone: Tone = .neutral

    init(_ text: String, tone: Tone = .neutral) {
        self.text = text
        self.tone = tone
    }

    var body: some View {
        Text(text)
            .appFont(.caption)
            .fontWeight(.semibold)
            .lineLimit(1)
            .padding(.horizontal, AppSpace.s2)
            .padding(.vertical, 3)
            .foregroundStyle(colors.fg)
            .background(colors.bg, in: RoundedRectangle(cornerRadius: AppRadius.xs, style: .continuous))
    }

    private var colors: (fg: Color, bg: Color) {
        switch tone {
        case .neutral: (AppColor.textMuted, AppColor.surfaceMuted)
        case .accent: (AppColor.onActionSubtle, AppColor.actionSubtle)
        case .success: (AppColor.onSuccessSubtle, AppColor.successSubtle)
        case .warning: (AppColor.onWarningSubtle, AppColor.warningSubtle)
        case .danger: (AppColor.onDangerSubtle, AppColor.dangerSubtle)
        case .info: (AppColor.onInfoSubtle, AppColor.infoSubtle)
        }
    }
}
`
