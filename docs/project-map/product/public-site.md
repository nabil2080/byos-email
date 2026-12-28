# Public Site

## Purpose and pages

`apps/public-site` is an Astro/SolidJS visitor-facing site. Present page files include `index.astro`, `pricing.astro`, `security.astro`, `privacy.astro`, `support.astro`, `blog.astro`, `signup.astro`, and `login.astro`. Shared layout and navigation live in `src/layouts/Layout.astro` and `src/components/layout/*`; interactive product/story/pricing components live in `src/components/features`, `hero`, and `interactive`.

The source provides product explanation and public entry links. It is not the authenticated Control Panel or a source of truth for backend capability. `PUBLIC_CP_URL` is used for account links according to `.env.example` and redesign notes.

## Design evidence

`apps/public-site/REDESIGN_NOTES.md` records a warm editorial direction, benefit-oriented homepage, product preview, simpler pricing, ownership narrative, and the removal of a live WASM crypto demo from the marketing journey. The same notes explicitly avoid claiming every email is end-to-end encrypted and identify legal/privacy text as needing review against deployed service facts. These are documented design/content decisions, not proof that the current Astro build or deployed page matches them.

Existing named browser artifacts include [`public_home_fixed.png`](../../../tests/browser/artifacts/public_home_fixed.png), [`public_pricing_20_seats.png`](../../../tests/browser/artifacts/public_pricing_20_seats.png), and [`public_site_support_overview.png`](../../../tests/browser/artifacts/public_site_support_overview.png). They illustrate historical tested page states only.

## Known limits and unknowns

The redesign notes report that a prior full dependency installation/build was not completed and identify Node version compatibility as a constraint for that historical attempt. Current build status is UNKNOWN because this task did not install or run the app. Current page rendering, signup/login environment links, SEO output, and accessibility were not exercised. No screenshot was inferred as current; check the public-site-specific artifacts and their report provenance before using them as a design baseline.
