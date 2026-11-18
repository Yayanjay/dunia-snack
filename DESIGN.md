# Rasa — Dunia Snack Design System

## Overview
A mobile-first Point-of-Sale and ERP interface designed for an Indonesian snack repacking and desk retail business. The aesthetic is warm, appetizing, and tactile — rich amber spices, crisp slate surfaces, high-contrast typography, and generous touch targets. The mood is energetic, trustworthy, and pragmatic. Engineered for rapid sub-5-second desk transactions, one-handed mobile operation, and instant financial clarity under bright office lighting.

## Colors
- **Primary** (#D97706): Primary checkout CTAs, active tab highlights, brand accent — warm amber
- **Primary Hover** (#B45309): Pressed states for primary buttons and interactive highlights
- **Secondary** (#0F172A): Sticky cart bar, dark contrast elements, major titles — deep slate
- **Neutral** (#94A3B8): Muted metadata, timestamp labels, placeholder text, inactive tab icons
- **Background** (#F8FAFC): App viewport background — clean cool white
- **Surface** (#FFFFFF): Product cards, modal bottom sheets, numeric keypad tiles
- **Surface Muted** (#F1F5F9): Secondary button fills, form input backgrounds, disabled surfaces
- **Text Primary** (#0F172A): Product titles, monetary figures, primary headings — near-black slate
- **Text Secondary** (#64748B): Packaging variant weights, SKU codes, secondary descriptions
- **Border** (#E2E8F0): Card outlines, dividers, input borders — crisp and recessive
- **Success** (#16A34A): Cash payment method, positive revenue figures, in-stock badges — vibrant green
- **QRIS Accent** (#0284C7): QRIS payment method button and QR scan badge — digital sky blue
- **Transfer Accent** (#7C3AED): Bank transfer payment button and verified badges — royal violet
- **Warning** (#EA580C): Low-stock alerts, repacking waste indicators, shrinkage variance — burnt orange
- **Error** (#DC2626): Out-of-stock badges, void transactions, negative margin warnings — bold crimson

## Typography
- **Display Font**: Plus Jakarta Sans — loaded from Google Fonts
- **Body Font**: Inter — loaded from Google Fonts
- **Numbers Font**: JetBrains Mono — loaded from Google Fonts (with tabular figures)

Headings and brand titles use Plus Jakarta Sans at bold and extrabold weights with tight tracking (-0.02em). Body UI, form labels, and navigation items use Inter at regular (400) and semibold (600) weights. All currency amounts (IDR), quantities, weights (grams), and math calculations use JetBrains Mono to guarantee tabular alignment across lists and dashboards.

Type scale:
- Display: 32px · bold (plus-jakarta-sans)
- Headline: 24px · bold (plus-jakarta-sans)
- Section Heading: 20px · bold (plus-jakarta-sans)
- Subhead: 16px · semibold (inter)
- Body: 14px · regular (inter)
- Small: 13px · regular (inter)
- Caption: 12px · medium (inter)
- Overline / Tag: 11px · bold uppercase (inter)
- Numeric Display: 22px · extrabold (jetbrains-mono, tabular-nums)

## Elevation
This design relies on crisp borders and tactile touch feedback rather than heavy floating shadows. Cards rest flat with a 1px border (#E2E8F0) and respond to touch with a 2% scale-down (`active:scale-[0.98]`). The sticky bottom cart bar uses a directional upward shadow (`0 -4px 20px rgba(15, 23, 42, 0.08)`). Modal sheets slide up with backdrop blur (`backdrop-blur-sm bg-slate-900/60`). Primary buttons use an active amber glow (`0 4px 14px rgba(217, 119, 6, 0.35)`). Focus states use a 3px amber ring (`0 0 0 3px rgba(217, 119, 6, 0.20)`).

## Components
- **Buttons**: Primary uses amber fill (#D97706) with white text, 14px radius, bold weight, min-height 48px. Secondary uses surface muted fill (#F1F5F9) with slate-800 text. Ghost has no fill or border, just text color change on press. Payment buttons use dedicated brand tints (Cash: Emerald, QRIS: Sky, Transfer: Violet) with high-contrast icons. All buttons trigger a 10ms haptic vibration on mobile devices.
- **Cards**: Pure white surface, 1px border (#E2E8F0), 18px corner radius. Product cards feature category chip, variant name, target weight badge, bold monospaced price, and real-time stock indicator. Tapping anywhere on the card increments the item in the cart.
- **Inputs**: 1px border, surface muted background (#F1F5F9), 10px radius, 12px vertical and 16px horizontal padding. Focus turns border to amber (#D97706) with a 3px ring. Prefix icons (such as "Rp" or calendar icons) are rendered in neutral slate (#94A3B8).
- **Chips & Badges**: Stock badges use rounded-full (pill shape) with 4px vertical and 10px horizontal padding, 12px font size. In-stock: green tint (#F0FDF4 text #16A34A). Low-stock: orange tint (#FFF7ED text #EA580C). Out-of-stock: red tint (#FEF2F2 text #DC2626).
- **Numeric Keypad**: Embedded 3×4 touch keypad for Stock Opname desk counts. Keys are 56px tall with 10px radius, white surface, bold monospace font (20px), and active gray feedback. Avoids triggering mobile OS virtual keyboards.
- **Sticky Bottom Cart Bar**: Floating dark bar (#0F172A) resting 72px above bottom screen edge, 16px radius, containing item counter badge, formatted total IDR, and one-tap "Bayar Sekarang" action button.
- **Bottom Sheet Modal**: Slide-up sheet with rounded top corners (28px radius), drag handle pill (40px × 4px), dark backdrop, and stacked full-width payment method action buttons.
- **Navigation Bar**: Fixed bottom bar, 64px height with safe-area padding (`pb-safe`), white background with 1px top border. 5 core destinations: Kasir (POS), Repack, Opname (Audit), Laporan (Dashboard), Katalog (Master Data). Active tab uses primary amber with 2px indicator.
- **Quick Action ("Ngemil Sendiri")**: Dedicated pill button anchored in header with cookie icon (`🍪`) for 2-tap owner consumption recording at unit HPP.

## Spacing
- Base unit: 4px
- Scale: 4, 8, 12, 16, 20, 24, 32, 40, 48, 64px
- Touch target minimum: 48px × 48px on all interactive elements
- Component padding: small 8×12, medium 12×16, large 16×24
- Page horizontal gutter: 16px
- Container max width: 440px (centered mobile viewport shell on desktop/tablet)
- Product grid gap: 12px

## Border Radius
- 6px: Status dots, small tag chips, category badges
- 10px: Form inputs, numeric keypad keys
- 14px: Action buttons, bottom navigation tab items
- 18px: Product cards, metric KPI summary cards
- 28px: Bottom sheet modal top corners
- 9999px: Full-pill badges, stock indicator dots, quick action buttons

## Do's and Don'ts
- Do use amber (#D97706) for primary conversion and checkout actions — never for errors or static body text
- Do format all currency with Indonesian Rupiah prefix and dot thousand separators (e.g. `Rp 15.000`)
- Do render all prices, stock counts, and gram weights in JetBrains Mono with tabular figures
- Do maintain the 48px minimum touch target for all buttons to allow rapid one-handed desk operation
- Do keep the viewport width constrained to max 440px to preserve mobile proportions on all screen sizes
- Don't invoke the native mobile OS keyboard during Stock Opname — use the embedded touch keypad
- Don't use pure black (#000000) or pure white (#FFFFFF) for text — use defined Slate tokens (#0F172A and #64748B)
- Don't hide variant stock counts or selling prices inside sub-menus or tooltips
- Don't allow sales checkout buttons to remain clickable while a transaction is submitting
- Don't mix border radiuses: keep cards at 18px and buttons at 14px consistently
