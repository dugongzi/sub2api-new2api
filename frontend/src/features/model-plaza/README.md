# Model Plaza

## Responsibilities

- `data/datasources/`: public model-plaza API contract and request adapter.
- `presentation/pages/`: standalone and authenticated-layout page composition.
- `presentation/widgets/`: filtering, group summaries, and pricing tables.
- `__tests__/`: feature-level rendering and pricing regressions.

The public route is `/model-plaza`. Availability and authentication behavior are
controlled by the public settings returned by the backend; the backend remains
the authority for feature access and exclusive-group visibility.

`model_plaza_auto_public_models` is an opt-in display policy. When enabled, the
backend supplements every active non-exclusive group with platform defaults and
schedulable-account model mappings. Configured channel prices take precedence;
the global pricing catalog is only a display fallback and does not change
gateway availability or billing.

The catalog view compares model offers across groups. The group view shows the selected group and supports quick API key creation. The client requests `?compact=1` and hydrates official prices from the shared catalog. When `health_enabled` is advertised, the page requests `/api/v1/model-plaza/health` for the visible groups.

Both catalog views offer cost estimates. Image quotes use quantity and size. Per-second video quotes use quantity, resolution and seconds per video. Per-request models use request count and their configured tier. The browser can approximate input tokens from sample text or accept counts directly. Only numerical usage, selected tier and group/model/platform are sent to `POST /api/v1/model-plaza/estimate`. Estimates use standard service-tier billing and the current user's applicable rate. A 1h cache-write line requires a model or pricing configuration that defines this duration.
