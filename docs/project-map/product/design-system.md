# Product Design System, Responsiveness, and Accessibility

## Component organization

The inspected apps keep most UI components and styling inside each app: Webmail under `apps/webmail/src/components` and `src/app.css`; Control Panel under `apps/control-plane/src/components` and `src/app.css`; public site under `apps/public-site/src/components` and `src/styles/global.css`; Support CRM under `apps/support-crm/src/components`, `App.css`, and `index.css`. Shared behavior is repeated or separately implemented in app-local code. A repository-wide shared product component package was not found in the inspected app paths.

## Visible design patterns

- Webmail: fixed top toolbar, persistent mailbox sidebar, message list/reading pane, compose drawer, module switcher, settings navigation, warm neutral surfaces, dark theme variants, and mobile-specific controls.
- Control Panel: sidebar/header/workspace shell, desktop sidebar collapse, command-palette search, breadcrumbs, mobile navigation drawer, and page-local forms/tables/dialogs.
- Public site: shared Astro layout/navigation, editorial pages, interactive marketing components, and an independent public-facing style system.
- Support CRM: operator dashboard and tabbed data workflows with action-specific modals/menus.

These are source observations. Their original rationale is UNKNOWN unless a dated design report states it.

## Responsiveness

Responsive modifiers and mobile components exist across the apps, with historical 375px/390px/768px/desktop screenshot evidence in browser artifacts and reports. Examples include Webmail mobile bars and Calendar mobile views, and Control Panel's mobile drawer. This does not establish that all current screens avoid overflow or remain usable at every width; this task did not run browser measurements.

## Accessibility

Source includes labels, test IDs, keyboard handlers, focusable controls, and some aria attributes, especially in navigation, command palette, security forms, and dialogs. A complete accessibility audit was not found in the inspected evidence. Current keyboard order, focus restoration, screen-reader announcements, contrast, reduced-motion behavior, and WCAG conformance remain UNKNOWN at product-wide scope.

## Design references and provenance

- Webmail: `docs/webmail_design_consistency_report.md`, `docs/webmail_design_refinements_report.md`, `docs/webmail_settings_and_layout_report.md`, `docs/webmail_production_refinement_report.md`, `docs/webmail_mengto_anti_slop_redesign_report.md`.
- Control Panel: `docs/control_panel_ui_report.md` and onboarding/security reports.
- Public site: `apps/public-site/REDESIGN_NOTES.md`.
- Existing image files live in `tests/browser/artifacts/`; names such as `gmail_fixed_split_layout`, `settings_header_cleaned`, `control_panel_desktop_*`, and `calendar_*_mobile*` denote historical test states. They are not regenerated or presumed current by this task.

## Future review questions

1. Which tokens/components should be shared versus intentionally app-specific?
2. Which responsive widths and interaction states are supported acceptance targets for each product surface?
3. What accessibility conformance target and audit ownership should apply?
4. Which dated screenshot suite should be regenerated after any future visual changes?
