package emit

import (
	"fmt"
	"html"
	"net/url"
	"sort"
	"strings"

	"github.com/rentonhead/sailyard/internal/ui/color"
	"github.com/rentonhead/sailyard/internal/ui/theme"
)

// Simple line icons for the preview, drawn for it on a 24-point grid.
var previewIcons = map[string]string{
	"home":   `<path d="M4 11 12 4l8 7v9h-5v-6H9v6H4z"/>`,
	"search": `<circle cx="11" cy="11" r="6.5"/><path d="m16 16 4.5 4.5"/>`,
	"bell":   `<path d="M6 16V11a6 6 0 0 1 12 0v5l1.5 2h-15zM10 20.5a2 2 0 0 0 4 0"/>`,
	"person": `<circle cx="12" cy="8" r="4"/><path d="M4.5 20.5a7.5 7.5 0 0 1 15 0"/>`,
	"chev":   `<path d="m9 6 6 6-6 6"/>`,
	"lock":   `<rect x="5" y="10.5" width="14" height="10" rx="2"/><path d="M8 10.5V8a4 4 0 0 1 8 0v2.5"/>`,
	"globe":  `<circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17M12 3.5c3 3.2 3 13.8 0 17M12 3.5c-3 3.2-3 13.8 0 17"/>`,
}

func icon(name, color string, weight float64) string {
	return fmt.Sprintf(`<svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="%s" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">%s</svg>`,
		color, num(weight), previewIcons[name])
}

func cssFamily(t theme.Theme, heading bool) string {
	name := t.Language.Fonts.Body
	if heading {
		name = t.Language.Fonts.Heading
	}
	fallback := map[string]string{"default": "system-ui, sans-serif", "rounded": "ui-rounded, system-ui, sans-serif", "serif": "ui-serif, Georgia, serif", "monospaced": "ui-monospace, Menlo, monospace"}[systemDesign(t, heading)]
	return fmt.Sprintf("'%s', %s", name, fallback)
}

// Preview writes an HTML page that shows each theme: its colour scales
// and a phone screen in light and dark mode.
func Preview(themes []theme.Theme) string {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }

	families := map[string]bool{}
	for _, t := range themes {
		families[t.Language.Fonts.Heading] = true
		families[t.Language.Fonts.Body] = true
	}
	var q []string
	for f := range families {
		q = append(q, "family="+url.QueryEscape(f)+":wght@400;500;600;700;800")
	}
	sort.Strings(q)

	w(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Sailyard design languages</title>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?%s&display=swap">
<style>
  body { margin: 0; font: 15px/1.5 system-ui, sans-serif; background: #f4f4f2; color: #1a1a1a; }
  main { max-width: 1180px; margin: 0 auto; padding: 40px 24px 80px; }
  h1 { font-size: 30px; margin: 0 0 6px; letter-spacing: -0.5px; }
  .lead { color: #555; margin: 0 0 40px; max-width: 680px; }
  section { background: #fff; border-radius: 20px; padding: 28px; margin-bottom: 32px; box-shadow: 0 1px 2px rgba(0,0,0,.06); }
  .head { display: flex; align-items: baseline; gap: 14px; flex-wrap: wrap; }
  .head h2 { margin: 0; font-size: 26px; }
  .meta { color: #666; font-size: 13px; }
  .grid { display: flex; flex-wrap: wrap; gap: 28px; align-items: flex-start; margin-top: 22px; }
  .info { flex: 1 1 440px; min-width: 0; }
  .scale { display: grid; grid-template-columns: 84px repeat(11, 1fr); gap: 3px; margin-bottom: 6px; font-size: 11px; }
  .scale span:first-child { align-self: center; color: #555; }
  .chip { height: 34px; border-radius: 6px; display: flex; align-items: flex-end; padding: 3px 4px; box-sizing: border-box; font-size: 9.5px; font-variant-numeric: tabular-nums; }
  .chip.anchor { outline: 2px solid #1a1a1a; outline-offset: 1px; }
  .facts { margin-top: 16px; font-size: 13px; color: #444; display: grid; grid-template-columns: 110px 1fr; gap: 4px 12px; }
  .facts b { font-weight: 600; color: #1a1a1a; }
  .phone { width: 300px; border-radius: 34px; padding: 10px; background: #111; }
  .screen { border-radius: 26px; overflow: hidden; height: 690px; display: flex; flex-direction: column; }
  .body { flex: 1; padding: 18px 16px 0; display: flex; flex-direction: column; gap: 12px; overflow: hidden; }
  .body > * { flex-shrink: 0; }
  .row { display: flex; align-items: center; gap: 12px; padding: 0 14px; min-height: 48px; }
  .row + .row { border-top: 1px solid var(--border); }
  .btn { display: flex; align-items: center; justify-content: center; font-weight: 600; box-sizing: border-box; padding: 0 18px; }
  .tabs { display: flex; border-top: 1px solid var(--border); padding: 8px 4px 18px; }
  .tab { flex: 1; display: flex; flex-direction: column; align-items: center; font-size: 11px; gap: 2px; position: relative; }
  .badge { position: absolute; top: -4px; left: calc(50%% + 4px); min-width: 16px; height: 16px; border-radius: 8px; font-size: 10px; font-weight: 700; display: flex; align-items: center; justify-content: center; padding: 0 4px; box-sizing: border-box; }
  .field { display: flex; align-items: center; padding: 0 14px; box-sizing: border-box; font-size: 15px; }
  .cap { text-align: center; font-size: 12px; color: #777; margin-top: 8px; }
  .sheets { display: flex; flex-wrap: wrap; gap: 16px; margin-top: 24px; }
  .sheet { flex: 1 1 460px; min-width: 0; border-radius: 16px; padding: 20px; box-sizing: border-box; }
  .sheet h3 { margin: 0 0 10px; font-size: 12px; font-weight: 600; text-transform: uppercase; letter-spacing: .6px; opacity: .7; }
  .sheet h3 + * { margin-bottom: 18px; }
  .line { display: flex; flex-wrap: wrap; gap: 10px; align-items: center; }
  .fields { display: grid; grid-template-columns: repeat(auto-fill, minmax(190px, 1fr)); gap: 14px; }
  footer { color: #777; font-size: 12px; }
</style>
</head>
<body>
<main>
<h1>Design languages</h1>
<p class="lead">Each language is a complete look: colour scales, type, corners, density, depth, buttons and fields. Pick one in <code>sailyard.yaml</code>, set your brand colour as the accent, and <code>sailyard ui init</code> writes the theme and components for your framework. Every text and background pair below is checked for contrast in light and dark mode.</p>
`, strings.Join(q, "&"))

	for _, t := range themes {
		l := t.Language
		w(`<section><div class="head"><h2 style="font-family:%s">%s</h2><span class="meta">%s</span></div>`,
			html.EscapeString(cssFamily(t, true)), html.EscapeString(l.Name), html.EscapeString(l.Summary))
		w(`<div class="grid"><div class="info">`)
		for _, s := range t.Scales {
			w(`<div class="scale"><span>%s</span>`, s.Name)
			for i, c := range s.Scale.Colors() {
				fg := "#ffffff"
				if color.Contrast(c, color.RGB{}) > color.Contrast(c, color.RGB{R: 1, G: 1, B: 1}) {
					fg = "#000000"
				}
				cls := "chip"
				if i == s.Scale.Anchor {
					cls += " anchor"
				}
				w(`<span class="%s" style="background:%s;color:%s" title="%s.%d %s">%d</span>`, cls, c.Hex(), fg, s.Name, color.Steps[i], c.Hex(), color.Steps[i])
			}
			w(`</div>`)
		}
		mono := ""
		if l.Fonts.Mono != "" {
			mono = ", " + l.Fonts.Mono + " for numbers and code"
		}
		button := fmt.Sprintf("%s pt corners", num(t.ButtonRadius))
		if t.ButtonRadius < 0 {
			button = "pill-shaped"
		}
		primary := map[string]string{"solid": "one solid colour", "gradient": "a gradient of two neighbouring hues", "raised": "solid, on a soft shadow of its own colour"}[l.Buttons.Primary]
		press := map[string]string{"darken": "darkens", "scale": "shrinks slightly", "fade": "fades"}[l.Buttons.Press]
		w(`<div class="facts"><b>Fonts</b><span>%s headings, %s body%s</span><b>Accent</b><span>%s</span><b>Harmony</b><span>%s: the tertiary colour sits %s° from the accent</span><b>Corners</b><span>%s to %s pt; buttons %s</span><b>Density</b><span>controls %s pt high</span><b>Buttons</b><span>primary is %s; on iOS a pressed button %s</span><b>Fields</b><span>%s</span><b>Depth</b><span>%s</span><b>Icons</b><span>%s strokes</span></div>`,
			html.EscapeString(l.Fonts.Heading), html.EscapeString(l.Fonts.Body), html.EscapeString(mono), t.Accent.Hex(),
			l.Harmony, num(l.HarmonyTurn()),
			num(t.Radius[0].Value), num(t.Radius[len(t.Radius)-1].Value), button, num(t.Control), primary, press, l.Fields,
			map[string]string{"shadow": "soft shadows", "border": "hairline borders, no shadows", "both": "hairline borders and a light shadow"}[l.Depth], l.Icons)
		w(`</div>`)
		for _, m := range []theme.Mode{t.Light, t.Dark} {
			phone(&b, t, m)
		}
		w(`</div><div class="sheets">`)
		for _, m := range []theme.Mode{t.Light, t.Dark} {
			sheet(&b, t, m)
		}
		w(`</div></section>`)
	}
	w(`<footer>Fonts load from Google Fonts for this page. In the generated themes the system font is used until the font files are added to the app. The icons on this page are simple placeholders; apps use SF Symbols on iOS and Material icons in Flutter through the icon map.</footer>
</main>
</body>
</html>
`)
	return b.String()
}

func phone(b *strings.Builder, t theme.Theme, m theme.Mode) {
	w := func(format string, a ...any) { fmt.Fprintf(b, format, a...) }
	c := func(name string) string { return m.Get(name).Hex() }
	head, body := html.EscapeString(cssFamily(t, true)), html.EscapeString(cssFamily(t, false))
	r := func(name string) string {
		for _, s := range t.Radius {
			if s.Name == name {
				return num(s.Value)
			}
		}
		return "0"
	}
	stroke := map[string]float64{"light": 1.4, "regular": 1.8, "bold": 2.3}[t.Language.Icons]
	card := fmt.Sprintf("background:%s;border-radius:%spx;", c("surface"), r("lg"))
	switch t.Language.Depth {
	case "border":
		card += "border:1px solid " + c("border") + ";"
	case "both":
		card += "border:1px solid " + c("border") + ";box-shadow:0 1px 3px rgba(0,0,0,.08);"
	case "shadow":
		card += "box-shadow:0 4px 14px rgba(0,0,0,.10);"
		if m.Dark {
			card = fmt.Sprintf("background:%s;border-radius:%spx;", c("surfaceMuted"), r("lg"))
		}
	}
	h := num(t.Control)
	disp, bd, cap := t.Style("title"), t.Style("body"), t.Style("footnote")

	w(`<div><div class="phone"><div class="screen" style="background:%s;color:%s;--border:%s;font-family:%s">`, c("background"), c("text"), c("border"), body)
	w(`<div class="body">`)
	w(`<div style="font-family:%s;font-size:%spx;line-height:%spx;font-weight:%d;letter-spacing:%spx">Settings</div>`, head, num(disp.Size), num(disp.LineHeight), disp.Weight, num(disp.Tracking))
	w(`<div class="field" style="height:%spx;background:%s;border-radius:%spx;color:%s;gap:8px">%sSearch</div>`, h, c("surfaceMuted"), r("md"), c("textMuted"), icon("search", c("textMuted"), stroke))
	w(`<div style="%s">`, card)
	for _, row := range []struct{ icon, label, value string }{{"person", "Account", "tag"}, {"globe", "Language", "English"}, {"lock", "Privacy", ""}} {
		value := fmt.Sprintf(`<span style="color:%s;font-size:%spx">%s</span>`, c("textMuted"), num(cap.Size), row.value)
		if row.value == "tag" {
			value = previewTag(t, m, "accent", "Pro")
		}
		w(`<div class="row" style="font-size:%spx"><span style="display:flex;width:30px;height:30px;align-items:center;justify-content:center;border-radius:%spx;background:%s">%s</span><span style="flex:1">%s</span>%s%s</div>`,
			num(bd.Size), r("sm"), c("actionSubtle"), icon(row.icon, c("onActionSubtle"), stroke), row.label, value, icon("chev", c("textMuted"), stroke))
	}
	w(`</div>`)
	w(`<div style="font-size:%spx;color:%s;padding:0 4px">Signed in as Deniz. Your data stays on this device until you turn on sync.</div>`, num(cap.Size), c("textMuted"))
	w(`<div style="font-size:%spx;line-height:%spx;color:%s;background:%s;border-radius:%spx;padding:10px 12px">Backup finished</div>`, num(cap.Size), num(cap.LineHeight), c("onSuccessSubtle"), c("successSubtle"), r("md"))
	w(`%s`, previewButton(t, m, "primary", "medium", "Save changes", "width:100%"))
	w(`<div style="display:flex;gap:8px">%s%s</div>`, previewButton(t, m, "outline", "medium", "Cancel", "flex:1"), previewButton(t, m, "destructive", "medium", "Delete", "flex:1"))
	w(`%s`, previewButton(t, m, "ghost", "medium", "Learn more", "width:100%"))
	w(`</div><div class="tabs" style="background:%s">`, c("surface"))
	for i, tab := range []struct{ icon, label string }{{"home", "Home"}, {"search", "Explore"}, {"bell", "Inbox"}, {"person", "Settings"}} {
		col := c("textMuted")
		weight := 400
		if i == 3 {
			col, weight = c("link"), 600
		}
		badge := ""
		if i == 2 {
			badge = fmt.Sprintf(`<span class="badge" style="background:%s;color:%s">3</span>`, c("danger"), c("onDanger"))
		}
		w(`<div class="tab" style="color:%s;font-weight:%d">%s%s%s</div>`, col, weight, icon(tab.icon, col, stroke), badge, tab.label)
	}
	w(`</div></div></div><div class="cap">%s</div></div>`, map[bool]string{false: "Light", true: "Dark"}[m.Dark])
}

// rgba is a role as a CSS colour, with its alpha.
func rgba(m theme.Mode, name string) string {
	r := m.Role(name)
	if r.Alpha >= 1 {
		return r.Color.Hex()
	}
	red, green, blue := r.Color.Bytes()
	return fmt.Sprintf("rgba(%d,%d,%d,%s)", red, green, blue, num(r.Alpha))
}

// previewButton draws a button the way the generated components do.
func previewButton(t theme.Theme, m theme.Mode, variant, size, label, extra string) string {
	c := func(name string) string { return m.Get(name).Hex() }
	h := map[string]float64{"small": t.ControlSmall, "medium": t.Control, "large": t.ControlLarge}[size]
	pad := map[string]string{"small": "12", "medium": "20", "large": "24"}[size]
	font := t.Style("body")
	if size == "small" {
		font = t.Style("subhead")
	}
	radius := num(t.ButtonRadius)
	if t.ButtonRadius < 0 {
		radius = "999"
	}
	style := fmt.Sprintf("height:%spx;padding:0 %spx;border-radius:%spx;font-size:%spx;font-weight:%d;", num(h), pad, radius, num(font.Size), t.Language.Buttons.Weight)
	switch variant {
	case "primary":
		style += "color:" + c("onAction") + ";"
		switch t.Language.Buttons.Primary {
		case "gradient":
			style += fmt.Sprintf("background:linear-gradient(90deg,%s,%s);", c("action"), c("actionGradient"))
		case "raised":
			style += fmt.Sprintf("background:%s;box-shadow:0 6px 12px %s;", c("action"), rgba(m, "actionShadow"))
		default:
			style += "background:" + c("action") + ";"
		}
	case "tonal":
		style += fmt.Sprintf("background:%s;color:%s;", c("actionSubtle"), c("onActionSubtle"))
	case "outline":
		style += fmt.Sprintf("background:%s;color:%s;border:1px solid %s;", c("surface"), c("text"), c("borderStrong"))
	case "ghost":
		style += "color:" + c("link") + ";"
	case "destructive":
		style += fmt.Sprintf("background:%s;color:%s;", c("danger"), c("onDanger"))
	case "disabled":
		style += fmt.Sprintf("background:%s;color:%s;opacity:.4;", c("action"), c("onAction"))
	}
	return fmt.Sprintf(`<div class="btn" style="%s%s">%s</div>`, style, extra, label)
}

// previewTag draws a tag in one of its tones.
func previewTag(t theme.Theme, m theme.Mode, tone, label string) string {
	roles := map[string][2]string{
		"neutral": {"textMuted", "surfaceMuted"},
		"accent":  {"onActionSubtle", "actionSubtle"},
		"success": {"onSuccessSubtle", "successSubtle"},
		"warning": {"onWarningSubtle", "warningSubtle"},
		"danger":  {"onDangerSubtle", "dangerSubtle"},
		"info":    {"onInfoSubtle", "infoSubtle"},
	}[tone]
	fg, bg := roles[0], roles[1]
	return fmt.Sprintf(`<span style="display:inline-block;font-size:%spx;font-weight:600;padding:3px 8px;border-radius:%spx;background:%s;color:%s">%s</span>`,
		num(t.Style("caption").Size), num(t.Radius[0].Value), m.Get(bg).Hex(), m.Get(fg).Hex(), label)
}

// previewField draws a text field in the language's field look, in one of
// three states: "rest", "focus" or "error".
func previewField(t theme.Theme, m theme.Mode, state, label, value string) string {
	c := func(name string) string { return m.Get(name).Hex() }
	line, width := c("borderStrong"), 1
	switch state {
	case "focus":
		line, width = c("focus"), 2
	case "error":
		line, width = c("danger"), 2
	}
	sm := num(t.Radius[1].Value)
	box := fmt.Sprintf("height:%spx;font-size:%spx;", num(t.Control), num(t.Style("body").Size))
	switch t.Language.Fields {
	case "filled":
		box += fmt.Sprintf("background:%s;border-radius:%spx %spx 0 0;border-bottom:%dpx solid %s;padding:0 12px;", c("surfaceMuted"), sm, sm, width, line)
	case "outlined":
		box += fmt.Sprintf("background:%s;border-radius:%spx;border:%dpx solid %s;padding:0 %dpx;", c("surface"), sm, width, line, 13-width)
	default:
		box += fmt.Sprintf("border-bottom:%dpx solid %s;", width, line)
	}
	caret := ""
	if state == "focus" {
		caret = fmt.Sprintf(`<span style="width:2px;height:20px;background:%s;margin-left:1px"></span>`, c("link"))
	}
	text := fmt.Sprintf(`<span style="color:%s">%s</span>`, c("text"), value)
	if value == "" {
		text = fmt.Sprintf(`<span style="color:%s">name@example.com</span>`, c("textMuted"))
	}
	note := fmt.Sprintf(`<div style="font-size:%spx;color:%s;margin-top:6px">We never share it.</div>`, num(t.Style("footnote").Size), c("textMuted"))
	if state == "error" {
		note = fmt.Sprintf(`<div style="font-size:%spx;color:%s;margin-top:6px">Enter a full email address.</div>`, num(t.Style("footnote").Size), c("onDangerSubtle"))
	}
	return fmt.Sprintf(`<div><div style="font-size:%spx;color:%s;margin-bottom:8px">%s</div><div class="field" style="%s">%s%s</div>%s</div>`,
		num(t.Style("subhead").Size), c("text"), label, box, text, caret, note)
}

// sheet shows every component variant in one mode.
func sheet(b *strings.Builder, t theme.Theme, m theme.Mode) {
	w := func(format string, a ...any) { fmt.Fprintf(b, format, a...) }
	c := func(name string) string { return m.Get(name).Hex() }
	w(`<div class="sheet" style="background:%s;color:%s;font-family:%s">`, c("background"), c("text"), html.EscapeString(cssFamily(t, false)))
	w(`<h3>Buttons · %s</h3><div class="line">`, map[bool]string{false: "light", true: "dark"}[m.Dark])
	for _, v := range []struct{ variant, label string }{{"primary", "Primary"}, {"tonal", "Tonal"}, {"outline", "Outline"}, {"ghost", "Ghost"}, {"destructive", "Delete"}} {
		w(`%s`, previewButton(t, m, v.variant, "medium", v.label, ""))
	}
	w(`</div><h3>Sizes</h3><div class="line">%s%s%s%s</div>`,
		previewButton(t, m, "primary", "small", "Small", ""), previewButton(t, m, "primary", "medium", "Medium", ""),
		previewButton(t, m, "primary", "large", "Large", ""), previewButton(t, m, "disabled", "medium", "Disabled", ""))
	w(`<h3>Fields</h3><div class="fields">%s%s%s</div>`,
		previewField(t, m, "rest", "Email", ""), previewField(t, m, "focus", "Email", "deniz@"), previewField(t, m, "error", "Email", "deniz@"))
	w(`<h3>Tags</h3><div class="line">%s%s%s%s%s%s</div>`,
		previewTag(t, m, "neutral", "Draft"), previewTag(t, m, "accent", "New"), previewTag(t, m, "success", "Paid"),
		previewTag(t, m, "warning", "Due soon"), previewTag(t, m, "danger", "Overdue"), previewTag(t, m, "info", "Beta"))
	w(`</div>`)
}
