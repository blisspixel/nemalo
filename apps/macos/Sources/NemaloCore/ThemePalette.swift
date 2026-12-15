import Foundation

public struct RgbColor: Equatable, Sendable {
    public let r: UInt8
    public let g: UInt8
    public let b: UInt8
}

/// Resolves Nemalo's WCAG-verified selective-color Light, Dark, and System
/// themes matching internal/theme (decision 0122).
public enum ThemePaletteResolver {
    public static let fallbackLight = ThemePalette(
        name: "light",
        surface: "#FAF8F4",
        surfaceAlt: "#F1EDE4",
        border: "#D6CFC2",
        borderFocus: "#1D4ED8",
        ink: "#1C1917",
        muted: "#57534E",
        accent: "#1D4ED8",
        success: "#166534",
        warning: "#92400E",
        danger: "#B91C1C",
        network: "#0E7490",
        readerAccent: "#A63408",
        highlightBg: "#EFE6D5"
    )

    public static let fallbackDark = ThemePalette(
        name: "dark",
        surface: "#16181D",
        surfaceAlt: "#1E2128",
        border: "#313641",
        borderFocus: "#60A5FA",
        ink: "#E7E5E4",
        muted: "#A1A1AA",
        accent: "#60A5FA",
        success: "#4ADE80",
        warning: "#FBBF24",
        danger: "#F87171",
        network: "#22D3EE",
        readerAccent: "#FB923C",
        highlightBg: "#2A2F3A"
    )

    public static func normalizeMode(_ raw: String?) -> String {
        switch (raw ?? "").trimmingCharacters(in: .whitespacesAndNewlines).lowercased() {
        case "light": return "light"
        case "dark": return "dark"
        default: return "system"
        }
    }

    public static func nextMode(_ raw: String?) -> String {
        switch normalizeMode(raw) {
        case "system": return "light"
        case "light": return "dark"
        default: return "system"
        }
    }

    public static func resolve(spec: ThemeSpec?, mode: String?, osPrefersDark: Bool) -> ThemePalette {
        let light = spec?.light ?? fallbackLight
        let dark = spec?.dark ?? fallbackDark
        switch normalizeMode(mode) {
        case "light": return light
        case "dark": return dark
        default: return osPrefersDark ? dark : light
        }
    }

    public static func parseHex(_ hex: String) -> RgbColor? {
        let trimmed = hex.trimmingCharacters(in: .whitespacesAndNewlines)
        guard trimmed.count == 7, trimmed.first == "#" else { return nil }
        let hexDigits = String(trimmed.dropFirst())
        guard let value = UInt32(hexDigits, radix: 16) else { return nil }
        return RgbColor(
            r: UInt8((value >> 16) & 0xFF),
            g: UInt8((value >> 8) & 0xFF),
            b: UInt8(value & 0xFF)
        )
    }

    public static func contrastRatio(_ hexA: String, _ hexB: String) -> Double {
        guard let a = parseHex(hexA), let b = parseHex(hexB) else { return 0 }
        let la = relativeLuminance(a)
        let lb = relativeLuminance(b)
        let hi = max(la, lb)
        let lo = min(la, lb)
        return (hi + 0.05) / (lo + 0.05)
    }

    private static func relativeLuminance(_ c: RgbColor) -> Double {
        0.2126 * linear(Double(c.r) / 255.0)
            + 0.7152 * linear(Double(c.g) / 255.0)
            + 0.0722 * linear(Double(c.b) / 255.0)
    }

    private static func linear(_ v: Double) -> Double {
        v <= 0.03928 ? v / 12.92 : pow((v + 0.055) / 1.055, 2.4)
    }
}
