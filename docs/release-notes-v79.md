# Triangulet Plus v79

## Performance diagnostics
- Added **Copy steps 1-5** in Settings with the five optimization approaches discussed: measure first, use supported batching, separate opening from UI rendering, use bounded concurrency only where supported, and avoid redundant work while respecting server feedback.
- Added **Copy F12 measurement guide** for browser DevTools Network. It covers finding the normal pack-opening request, reading Timing/TTFB/Content Download, capturing request counts and status codes, measuring successful packs per second, and comparing network wait with client rendering.
- The guide warns not to share cookies, authorization headers, tokens, or sensitive request payloads, and not to replay/modify requests or bypass rate limits.

## Retained
- Five built-in themes: Red, Green, Blue, Dark, White.
- Nunito typeface.
- Automatic website session renewal.
- Existing updater and Start-button behavior.
