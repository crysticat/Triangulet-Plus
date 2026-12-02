package main

// These strings are displayed in Settings and copied verbatim to the clipboard.
const performanceOptimizationChecklist = `Triangulet Plus performance optimization checklist

1. Measure first: record request latency, parsing time, UI/log update time, and the gap between completed packs.
2. Prefer a server-supported batch operation when available; it can reduce per-request overhead without sending many separate requests.
3. Keep opening work separate from UI rendering; update the log and counters in batches rather than repainting for every pack.
4. Use only modest, bounded concurrency if the service supports it; measure success rate and latency as concurrency changes.
5. Avoid redundant work and respond to server feedback: reuse valid session state, avoid unnecessary calls, and back off on 429/5xx or rising latency.

Do not bypass rate limits or repeatedly retry failed pack opens. Compare successful packs per minute, request duration, errors, and server response latency.`

const performanceNetworkMeasurementGuide = `Measure pack-opening requests with browser DevTools (F12)

1. Open Triangulet in the app's website window or your regular browser.
2. Press F12 (or Ctrl+Shift+I) and select the Network tab.
3. Turn on Preserve log if navigation/login would otherwise clear the list. Clear the log before a short test.
4. Select Fetch/XHR (or All if the request is not shown there). Do not enable throttling for the first baseline; record whether throttling is on.
5. Start with a small, normal pack-opening test. In Network, identify the request that corresponds to a pack opening by checking its URL, method, payload/response, and timing. Do not copy or share request headers, cookies, authorization values, or token-bearing URLs.
6. Click the request and open Timing. Record Queueing/Stalled, Request sent, Waiting for server response (TTFB), and Content Download. The total duration is shown in the request list.
7. Record the request count, total elapsed test time, successful pack count, failed/status-code count, and median or typical request duration. Compare successful packs per second = successful packs / elapsed seconds.
8. Repeat the same short test under the same conditions. Use the Network waterfall to see whether requests are sequential, overlapping, or waiting on a connection.
9. To inspect client-side work, use the Performance tab for a short recording and compare scripting/rendering time with network waiting. Keep the recording brief.
10. Stop if the site returns 429/rate-limit responses, repeated errors, or clearly increasing response latency. Do not replay, modify, or automate requests from DevTools; use it only to observe normal app behavior.

Share only sanitized measurements (durations, counts, status codes). Never share cookies, Authorization headers, tokens, or full sensitive request payloads.`
