# How the colours are built

`sailyard ui init` turns one accent colour into every colour an app needs: eleven-step scales, the colours components use in light and dark mode, and Material's full colour scheme. This page explains the rules, and why each one is there. The code is in [`internal/ui/color`](../internal/ui/color) and [`internal/ui/theme`](../internal/ui/theme).

## OKLCH, not HSL

Everything is computed in OKLCH: lightness, chroma (how colourful) and hue, built on [OKLab](https://bottosson.github.io/posts/oklab/). In HSL, a yellow and a blue at "50% lightness" look nothing alike in brightness. In OKLCH, equal lightness looks equally light whatever the hue, so a scale built on it is even across hues.

Some OKLCH colours can't be shown on an sRGB screen. When that happens, the colour keeps its lightness and hue and loses chroma until it fits. Clipping the RGB channels instead would shift the hue.

## Eleven steps

Each scale has steps from 50 (lightest) to 950 (darkest) at fixed lightness. The light and dark ends hold little colour and the middle holds the most. That chroma curve follows the average of Tailwind's v4 palettes, measured in OKLCH from [their colour file](https://github.com/tailwindlabs/tailwindcss/blob/main/packages/tailwindcss/src/compat/colors.ts).

The accent keeps its exact value in the step closest to its lightness. The two steps on each side move a little towards it, so the scale stays even around a seed that doesn't sit exactly on a step.

## Hue drift

A colour that only gets lighter or darker at a fixed hue looks wrong at the ends: dark yellows turn olive and light blues turn lilac. Hand-tuned palettes rotate the hue along the scale instead. Warm hues move towards red as they darken and towards yellow as they lighten, and blues and cyans move towards violet as they darken. Sailyard does the same. For every 30 degrees of hue it stores how far the lightest and darkest steps turn, fitted to the same Tailwind palettes and smoothed. A yellow seed's 900 step comes out amber-brown, not olive.

## Greys with a tint

The grey scale isn't pure grey. Each design language gives it a hue and a small chroma: Friendly's greys are warm and Technical's are cool. That's what makes a page feel warm or cool even where there's no accent colour on screen.

## Colour harmony

The tertiary colour is for things that should stand apart from the accent, such as a second chart series or a highlight. Each language places it on the colour wheel by a classic harmony:

| Harmony | Tertiary hue | Used by |
| --- | --- | --- |
| tonal | accent + 60° (what Material's default scheme does) | Neutral |
| analogous | accent + 30° | Friendly, Editorial |
| split | accent + 150° | Modern |
| complementary | accent + 180° | Technical |
| triadic | accent + 120° | none yet |

The secondary colour keeps the accent's hue with much less chroma, for quiet fills.

## Status colours

Danger, success, warning and info each have a hue band: danger stays between 18° and 40° so it always reads as red. Inside its band, each status colour turns towards the accent by half the difference, at most 15°, the way [Material's `Blend.harmonize`](https://github.com/material-foundation/material-color-utilities) does. A green next to a purple brand turns slightly cooler, and the screen looks like one palette.

When the accent already sits within 25° of a status hue, the status colour turns away instead. A red brand's Save and Delete buttons would otherwise look the same. As a last check, the danger fill must be at least 0.1 apart from the action colour in OKLab. If it isn't, it moves to the nearest step that is, as long as that step still stands out from the page and carries a readable label. Darker steps are tried first, because a deeper red reads as more serious than a paler one.

## Dark mode

Saturated colours vibrate against dark backgrounds and tire the eyes, so Material's [dark theme guidance](https://m2.material.io/design/color/dark-theme) uses lighter, less saturated versions. In dark mode the accent keeps 85% of the chroma the screen actually shows at each step. Muting what's shown, not what's asked for, matters for light blues: the sRGB gamut already holds them back, and muting the requested chroma alone would change nothing.

Fills move towards the light end in dark mode, and text uses the light end of the greys.

## Text on colour

Each fill gets white text or the darkest step of its own scale. The WCAG ratio alone prefers dark text on mid-tones such as orange or green, where most people read white more easily. So the fill's lightness decides first: below an OKLab lightness of 0.65, about where Material switches to light text, white is used whenever it reaches 4.5:1. If neither white nor dark text reaches 4.5:1, the fill moves one step further from the page and tries again.

## Gradients

The Modern language draws its main button as a gradient. The second colour is the action colour turned 25° along the wheel, a neighbouring hue, so the gradient looks like light on one colour rather than two colours. Its lightness moves until the label still reaches 4.5:1 on it and it still stands out from the page at 3:1. If both can't hold, the button is drawn in one colour.

## What's checked

The tests build every language with its own accent and with 300 other accents, and check in light and dark mode:

- body text at 7:1 against every surface, other text at 4.5:1;
- button labels at 4.5:1 on both stops of a gradient and on the pressed colour;
- buttons, field borders and focus rings at 3:1 against the page (WCAG 2.2, 1.4.11);
- that danger stays apart from the action colour;
- that Material's `primary` is the same colour as the app's action colour.

Contrast is measured with the [WCAG 2.2](https://www.w3.org/TR/WCAG22/) formula. We looked at APCA, which models perceived contrast more closely, especially in dark mode. Its reference code is licensed for web content only ([licence](https://github.com/Myndex/apca-w3/blob/master/LICENSE.md)), so it isn't used here.
