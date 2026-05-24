---
name: Soft Precision
colors:
  surface: '#fbf9f8'
  surface-dim: '#dbdad9'
  surface-bright: '#fbf9f8'
  surface-container-lowest: '#ffffff'
  surface-container-low: '#f5f3f3'
  surface-container: '#efeded'
  surface-container-high: '#e9e8e7'
  surface-container-highest: '#e4e2e2'
  on-surface: '#1b1c1c'
  on-surface-variant: '#444657'
  inverse-surface: '#303031'
  inverse-on-surface: '#f2f0f0'
  outline: '#747689'
  outline-variant: '#c4c5da'
  surface-tint: '#1f41ff'
  primary: '#0024c1'
  on-primary: '#ffffff'
  primary-container: '#0033ff'
  on-primary-container: '#c5caff'
  inverse-primary: '#bcc3ff'
  secondary: '#5f5e5e'
  on-secondary: '#ffffff'
  secondary-container: '#e2dfde'
  on-secondary-container: '#636262'
  tertiary: '#3f4141'
  on-tertiary: '#ffffff'
  tertiary-container: '#565858'
  on-tertiary-container: '#cecece'
  error: '#ba1a1a'
  on-error: '#ffffff'
  error-container: '#ffdad6'
  on-error-container: '#93000a'
  primary-fixed: '#dfe0ff'
  primary-fixed-dim: '#bcc3ff'
  on-primary-fixed: '#000d60'
  on-primary-fixed-variant: '#0029d3'
  secondary-fixed: '#e5e2e1'
  secondary-fixed-dim: '#c8c6c5'
  on-secondary-fixed: '#1c1b1b'
  on-secondary-fixed-variant: '#474746'
  tertiary-fixed: '#e2e2e2'
  tertiary-fixed-dim: '#c6c6c7'
  on-tertiary-fixed: '#1a1c1c'
  on-tertiary-fixed-variant: '#454747'
  background: '#fbf9f8'
  on-background: '#1b1c1c'
  surface-variant: '#e4e2e2'
typography:
  display-lg:
    fontFamily: Playfair Display
    fontSize: 64px
    fontWeight: '700'
    lineHeight: '1.1'
    letterSpacing: -0.02em
  display-lg-mobile:
    fontFamily: Playfair Display
    fontSize: 40px
    fontWeight: '700'
    lineHeight: '1.2'
  headline-md:
    fontFamily: Playfair Display
    fontSize: 32px
    fontWeight: '600'
    lineHeight: '1.3'
  headline-sm:
    fontFamily: Playfair Display
    fontSize: 24px
    fontWeight: '600'
    lineHeight: '1.4'
  body-lg:
    fontFamily: Hanken Grotesk
    fontSize: 18px
    fontWeight: '400'
    lineHeight: '1.6'
  body-md:
    fontFamily: Hanken Grotesk
    fontSize: 16px
    fontWeight: '400'
    lineHeight: '1.5'
  label-caps:
    fontFamily: Hanken Grotesk
    fontSize: 12px
    fontWeight: '700'
    lineHeight: '1'
    letterSpacing: 0.1em
  caption:
    fontFamily: Hanken Grotesk
    fontSize: 14px
    fontWeight: '500'
    lineHeight: '1.4'
rounded:
  sm: 0.25rem
  DEFAULT: 0.5rem
  md: 0.75rem
  lg: 1rem
  xl: 1.5rem
  full: 9999px
spacing:
  unit: 8px
  container-max: 1280px
  gutter: 24px
  margin-desktop: 64px
  margin-mobile: 20px
  section-padding: 120px
---

## Brand & Style

This design system is anchored in the concept of "Soft Precision"—a visual dialogue between the mathematical rigor of mid-century modernism and the fluid, high-resolution nature of contemporary digital interfaces. It targets a sophisticated audience that values clarity, curation, and a premium editorial experience.

The aesthetic blends **Modernism** with **Minimalism**, utilizing the bold geometric weight of the primary brand mark to dictate structural decisions. Key pillars include:
- **Structural Intent:** Thin, 1px lines serve as architectural scaffolding, creating a sense of order without the heaviness of traditional borders.
- **Intentional Breathing Room:** Generous whitespace is treated as an active element of the composition, not merely an absence of content.
- **Geometric Softness:** The 16px corner radius is a direct evolution of the interlocking logo, ensuring that even the most rigid grid feels approachable and "soft" to the touch.

## Colors

The color palette is dominated by **Electric Blue**, used as a high-frequency signal against a muted, gallery-like backdrop. 

- **Primary (Electric Blue):** Reserved for high-intent actions, brand moments, and critical wayfinding. It should never be used for large background fills unless for high-impact hero sections.
- **Neutral Scale:** We utilize a "cool-toned" neutral range. The background is a soft, off-white (#F9FAFB) to reduce eye strain and provide a more tactile, paper-like feel than pure #FFFFFF.
- **Accents:** A diluted version of the primary blue (#E6EBFF) is used for subtle highlight states, chips, and secondary containers to maintain chromatic harmony without competing for attention.

## Typography

The typographic strategy relies on a high-contrast pairing that mirrors the "Soft Precision" theme. 

**Playfair Display** provides the "Soft" editorial elegance. Use it for storytelling, headings, and pull quotes. Large display sizes should use tighter letter spacing to emphasize the thick-and-thin strokes of the serif.

**Hanken Grotesk** provides the "Precision." It is a clean, neo-grotesque sans-serif that remains highly legible at small sizes. It handles all functional UI elements, body copy, and data. 

To maintain the editorial feel:
- Use **Label-Caps** for overlines and small category labels to create a structured, "catalog" appearance.
- Maintain a generous line-height (1.5 - 1.6) for body text to ensure a luxurious reading rhythm.

## Layout & Spacing

This design system uses a **Fixed-Fluid Hybrid Grid**. Content is housed within a 12-column grid with a maximum width of 1280px, centered on the screen.

- **Editorial Rhythm:** Use vertical spacing units of 80px, 120px, and 160px between major sections to allow the "Electric Blue" elements to stand out.
- **Hairline Dividers:** Use 1px borders (#E5E7EB) to separate content sections horizontally and vertically. These lines should often extend to the edge of the container to mimic a broadsheet newspaper.
- **Mobile Reflow:** On mobile, the 12-column grid collapses to a single column with 20px side margins. Typography scales down specifically for the `display-lg` tier to maintain readability.

## Elevation & Depth

Elevation is primarily communicated through **Low-Contrast Outlines** and **Surface Layering** rather than heavy shadows.

- **Flat Depth:** Most cards and containers should sit flat on the background, separated by a 1px border or a slight tonal shift (e.g., #F9FAFB background with #FFFFFF cards).
- **Precision Shadows:** When depth is required (such as for dropdowns or floating action buttons), use extremely diffused, low-opacity shadows: `0px 10px 30px rgba(0, 51, 255, 0.04)`. Note the subtle blue tint in the shadow to maintain brand cohesion.
- **Interactive States:** Hovering over an element should not "lift" it higher; instead, use a subtle fill change or a stroke weight emphasis to maintain the modernist, flat aesthetic.

## Shapes

The shape language is defined by the **16px (1rem) corner radius**, which is applied to all primary UI containers, buttons, and input fields. This specific radius balances the "geometric" nature of the logo with a "soft" tactile feel.

- **Consistent Curvature:** Use the `rounded-lg` (16px) as the default. 
- **Nested Shapes:** When nesting elements (e.g., an image inside a card), the inner element should have a slightly smaller radius (typically 12px) to maintain visual concentricity.
- **Iconography:** Icons should be monolinear (1.5pt or 2pt stroke) with rounded terminals to match the font and logo characteristics.

## Components

### Buttons
- **Primary:** Solid #0033FF fill with white Hanken Grotesk (Medium) text. 16px radius.
- **Secondary:** 1px #0033FF border with #0033FF text. Transparent background.
- **Ghost:** No border or fill. Text-only with a subtle background highlight on hover.

### Input Fields
- **Style:** 1px border (#D1D5DB). On focus, the border transitions to #0033FF.
- **Labels:** Use `caption` style (Hanken Grotesk, 14px) positioned strictly above the field.

### Cards
- **Editorial Card:** 1px border, 16px radius, generous internal padding (32px). Headlines in Playfair Display.
- **Featured Card:** Light Electric Blue background (#E6EBFF) with primary blue text to denote special status.

### Chips & Tags
- **Design:** Small 8px radius or fully pill-shaped. High-contrast colors for status (e.g., primary blue for "New", neutral gray for "Draft").

### Lists
- Use hairline dividers between list items. Ensure 16px of vertical padding per item to maintain the "airy" editorial feel.