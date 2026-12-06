(async function TrianguletOpener() {
    // === CONFIG ===
    let openDelayMs = 0.01;
    const API_PACKS = '/data/trians';
    const API_OPEN = '/api/open';
    const SESSION_RENEWAL_MESSAGES = [
        'cannot open more', "can't open more", 'cannot open any more', "can't open any more",
        'no more capsules', 'no more opens', 'open limit reached', 'opening limit reached',
        'maximum opens reached', 'session expired', 'session has expired', 're-login',
        'relogin', 'logout and login', 'log out and log in', 'please logout', 'login again'
    ];

    // Read the current website token for every request. Triangulet stores it
    // in the tokenraw cookie, and some page versions also expose triangulet.tokenraw.
    // Prefer the cookie so a refreshed website token is picked up immediately.
    function currentSiteToken() {
        try {
            const prefix = 'tokenraw=';
            const cookie = document.cookie.split(';').map(part => part.trim()).find(part => part.startsWith(prefix));
            if (cookie) {
                const raw = cookie.slice(prefix.length);
                if (raw) {
                    try { return decodeURIComponent(raw).trim(); }
                    catch (_) { return raw.trim(); }
                }
            }
        } catch (_) {}

        try {
            const site = window.triangulet || (typeof triangulet !== 'undefined' ? triangulet : null);
            const token = site && site.tokenraw;
            return token ? String(token).trim() : null;
        } catch (_) {
            return null;
        }
    }

    if (!currentSiteToken()) {
        console.error('triangulet.tokenraw not found. Aborting.');
        alert('triangulet.tokenraw not found. Make sure you are signed in to Triangulet in this window.');
        return;
    }

    // The dashboard can update the website opener's live loop delay.
    window.__triPlusSetDelay = function(ms) {
        const value = Number(ms);
        if (!Number.isFinite(value) || value < 0 || value > 60000) return false;
        openDelayMs = value;
        return true;
    };

    // === STATE ===
    const rarities = ['Uncommon', 'Rare', 'Epic', 'Legendary', 'Chroma', 'Mystical'];
    const unlocks = rarities.reduce((acc, r) => (acc[r] = {}, acc), {});
    let unique = 'NONE';
    let opened = 0;
    let running = false;
    let inFlight = false;
    let activeOpenController = null;
    // Preserve the opener's prior running state across the website's logout/login renewal.
    let resumeAfterRenewal = false;
    try { resumeAfterRenewal = sessionStorage.getItem('triPlusResumeOpeningAfterLogin') === '1'; } catch (_) {}
    let renewalPending = false;
    let selectedPack = null;
    let appRequestedRunning = null;
    if (resumeAfterRenewal) appRequestedRunning = true;
    let appControlsReady = false;
    let minimized = false;

    // === CREATE UI ===
    const box = document.createElement('div');
    Object.assign(box.style, {
        position: 'fixed', top: '10px', right: '10px', width: '260px', padding: '10px',
        background: '#1e1e1e', color: '#eee', border: '2px solid #444', borderRadius: '12px',
        zIndex: '2147483647', display: 'flex', flexDirection: 'column',
        boxShadow: '0 6px 18px rgba(0,0,0,0.8)', fontFamily: 'Titan One,sans-serif',
        transition: 'width 0.2s, height 0.2s', resize: 'both', overflow: 'auto',
        maxWidth: '400px', maxHeight: '600px'
    });
    document.body.appendChild(box);
    window.__triPlusOpenerUI = box;

    // Header container
    const headerContainer = document.createElement('div');
    headerContainer.style.display = 'flex';
    headerContainer.style.justifyContent = 'space-between';
    headerContainer.style.alignItems = 'center';
    box.appendChild(headerContainer);

    const header = document.createElement('h4');
    header.textContent = 'Triangulet Plus Opener';
    header.style.margin = '0';
    header.style.flex = '1';
    header.style.fontSize = '14px';
    header.style.userSelect = 'none';
    headerContainer.appendChild(header);

    const buttonsContainer = document.createElement('div');
    buttonsContainer.style.display = 'flex';
    buttonsContainer.style.gap = '4px';
    headerContainer.appendChild(buttonsContainer);

    const minimizeBtn = document.createElement('button');
    minimizeBtn.textContent = '–';
    Object.assign(minimizeBtn.style, {
        cursor: 'pointer', fontWeight: 'bold', fontSize: '16px',
        border: 'none', background: 'transparent', color: '#eee'
    });
    buttonsContainer.appendChild(minimizeBtn);

    const closeBtn = document.createElement('button');
    closeBtn.textContent = '×';
    Object.assign(closeBtn.style, {
        cursor: 'pointer', fontWeight: 'bold', fontSize: '16px',
        border: 'none', background: 'transparent', color: '#f33'
    });
    buttonsContainer.appendChild(closeBtn);

    const content = document.createElement('div');
    content.style.display = 'flex';
    content.style.flexDirection = 'column';
    content.style.gap = '6px';
    box.appendChild(content);

    // Pack select
    const packSelect = document.createElement('select');
    Object.assign(packSelect.style, {
        width: '100%', padding: '6px', marginBottom: '6px', background: '#333', color: '#eee', border: '1px solid #555', borderRadius: '6px'
    });
    packSelect.disabled = true;
    content.appendChild(packSelect);

    // The app dashboard owns capsule selection. If its choice arrives before the
    // website finishes loading the capsule list, keep it and apply it afterward.
    let appRequestedPack = null;
    function applyAppCapsule(name) {
        const wanted = String(name || '').trim();
        if (!wanted) return false;
        appRequestedPack = wanted;
        const option = Array.from(packSelect.options).find(o => o.value.toLowerCase() === wanted.toLowerCase());
        if (!option) {
            if (packSelect.disabled || packSelect.options.length <= 1) return true;
            if (typeof addLogLine === 'function') addLogLine('Capsule not found: ' + wanted, 'error');
            appRequestedPack = null;
            return false;
        }
        appRequestedPack = null;
        if (packSelect.value !== option.value) {
            packSelect.value = option.value;
            packSelect.dispatchEvent(new Event('change', { bubbles: true }));
        } else {
            selectedPack = option.value;
        }
        return true;
    }
    window.__triPlusSetCapsule = applyAppCapsule;
    if (typeof window.__triPlusPendingCapsule === 'string') {
        appRequestedPack = window.__triPlusPendingCapsule;
        window.__triPlusPendingCapsule = undefined;
    }

    // Accept a dashboard start/stop request even while the rest of this script
    // is still waiting for the website's capsule list.
    window.__triPlusSetRunning = function(on) {
        appRequestedRunning = !!on;
        return true;
    };
    if (typeof window.__triPlusPendingRunning === 'boolean') {
        appRequestedRunning = window.__triPlusPendingRunning;
        window.__triPlusPendingRunning = undefined;
    }
    // Renewal intent wins over a stale stopped status reported during logout.
    if (resumeAfterRenewal) appRequestedRunning = true;

    // Buttons
    const controls = document.createElement('div');
    controls.style.display = 'flex';
    controls.style.gap = '6px';
    content.appendChild(controls);

    const startBtn = document.createElement('button');
    startBtn.textContent = 'Start';
    Object.assign(startBtn.style, {
        flex: '1', padding: '6px', background: '#039162', color: 'white', border: 'none',
        borderRadius: '6px', cursor: 'pointer', boxShadow: '0 4px 0 #01744e'
    });
    startBtn.disabled = true;
    controls.appendChild(startBtn);

    const stopBtn = document.createElement('button');
    stopBtn.textContent = 'Stop';
    Object.assign(stopBtn.style, {
        flex: '1', padding: '6px', background: '#b30000', color: 'white', border: 'none',
        borderRadius: '6px', cursor: 'pointer', boxShadow: '0 4px 0 #760000'
    });
    stopBtn.disabled = true;
    controls.appendChild(stopBtn);

    // Info text
    const recent = document.createElement('p');
    recent.textContent = `RECENT UNIQUE: ${unique}`;
    recent.style.margin = '4px 0';
    content.appendChild(recent);

    const openedEl = document.createElement('p');
    openedEl.textContent = `CAPSULES OPENED: ${opened.toLocaleString()}`;
    openedEl.style.margin = '4px 0';
    content.appendChild(openedEl);

    // Logs
    const logs = document.createElement('div');
    Object.assign(logs.style, {
        maxHeight: '140px', overflow: 'auto', background: '#222', padding: '6px',
        borderRadius: '6px', fontSize: '12px', color: '#eee'
    });
    logs.textContent = 'No actions yet.';
    content.appendChild(logs);

    const counts = document.createElement('div');
    counts.style.marginTop = '6px';
    content.appendChild(counts);

    // BUTTONS
    minimizeBtn.addEventListener('click', () => {
        minimized = !minimized;
        content.style.display = minimized ? 'none' : 'flex';
        box.style.width = minimized ? '140px' : '260px';
    });

    closeBtn.addEventListener('click', () => {
        running = false;
        try { sessionStorage.removeItem('triPlusResumeOpeningAfterLogin'); } catch (_) {}
        if (activeOpenController) {
            try { activeOpenController.abort(); } catch (_) {}
            activeOpenController = null;
        }
        resumeAfterRenewal = false;
        try { sessionStorage.removeItem('triPlusResumeOpeningAfterLogin'); } catch (_) {}
        reportOpenerStatus(false);
        box.remove();
    });

    // Keep the log bounded. An endlessly growing DOM was slowing long AFK sessions.
    const MAX_LOG_LINES = 100;
    function addLogLine(text, type = 'info') {
        const el = document.createElement('div');
        el.textContent = text;
        if (type === 'error') el.style.color = '#f55';
        logs.appendChild(el);
        while (logs.childElementCount > MAX_LOG_LINES) logs.firstElementChild.remove();
        logs.scrollTop = logs.scrollHeight;
    }

    let statusReportQueue = Promise.resolve();
    function reportOpenerStatus(on) {
        const desired = !!on;
        statusReportQueue = statusReportQueue.then(() => {
            // Drop an older queued status if a newer Start/Stop changed state.
            if (desired !== running) return;
            if (typeof window.bridgeOpenerStatus !== 'function') return;
            return window.bridgeOpenerStatus(desired);
        }).catch(err => {
            console.warn('Could not report opener status to Triangulet Plus', err);
        });
        return statusReportQueue;
    }

    // Persist the actual running intent alongside the dashboard heartbeat. The native
    // scheduled logout/login renewal runs from a separate injection and otherwise
    // cannot reliably know whether the opener was active in a background WebView.
    // This marker is removed on Stop and restored automatically on the renewed /stats.
    window.setInterval(() => {
        try {
            if (running) sessionStorage.setItem('triPlusResumeOpeningAfterLogin', '1');
            else sessionStorage.removeItem('triPlusResumeOpeningAfterLogin');
        } catch (_) {}
        reportOpenerStatus(running);
    }, 1000);

    function isSessionRenewalResponse(status, body) {
        if (status !== 400) return false;
        const message = String(body || '').toLowerCase();
        return SESSION_RENEWAL_MESSAGES.some(phrase => message.includes(phrase));
    }

    function beginSessionRenewal() {
        if (renewalPending) return;
        renewalPending = true;
        try {
            if (running) sessionStorage.setItem('triPlusResumeOpeningAfterLogin', '1');
            sessionStorage.setItem('triPlusRenewalPending', '1');
            sessionStorage.setItem('triPlusRenewalSawLogin', '0');
            sessionStorage.setItem('triPlusRenewAt', '0');
        } catch (_) {}
        // Keep reporting the previous running state until the browser navigates.
        // The native bridge observes the session-ended event and records that it
        // must resume after login. Reporting false here races that event and loses
        // the resume request.
        startBtn.disabled = true;
        stopBtn.disabled = true;
        addLogLine('The site requested a session reset. Opening /login…', 'error');
        console.warn('Triangulet requested a website session reset; navigating to /login.');
        window.setTimeout(() => window.location.assign('/logout'), 1000);
    }

    function isCloudflareChallengeResponse(response, body) {
        if (response.status !== 403 && response.status !== 503) return false;
        if (String(response.headers.get('cf-mitigated') || '').toLowerCase() === 'challenge') return true;
        const text = String(body || '').toLowerCase();
        return ['just a moment', 'challenge-platform', 'cf-chl', 'cf-challenge',
            'verify you are human', 'checking your browser', 'enable javascript and cookies', 'performing security verification',
            'attention required', 'sorry, you have been blocked', 'cloudflare ray id', 'error code: 1020']
            .some(marker => text.includes(marker));
    }

    async function websiteRequest(url, options = {}) {
        const token = currentSiteToken();
        if (!token) {
            beginSessionRenewal();
            throw new Error('No active Triangulet website session. Automatic sign-in is starting.');
        }

        const headers = new Headers(options.headers || {});
        headers.set('authorization', token);
        const response = await fetch(url, {
            ...options,
            headers,
            credentials: 'include'
        });

        if (response.status === 400 || response.status === 401 || response.status === 403) {
            const body = await response.clone().text();
            const challenge = isCloudflareChallengeResponse(response, body);
            const expiredMessage = response.status === 400 && isSessionRenewalResponse(response.status, body);
            const rejectedToken = response.status === 401 || response.status === 403;
            if (!challenge && (expiredMessage || rejectedToken)) beginSessionRenewal();
        }
        return response;
    }

    packSelect.addEventListener('change', () => {
        selectedPack = packSelect.value || null;
        addLogLine(selectedPack ? ('Selected pack: ' + selectedPack) : 'Pack cleared.');
        if (selectedPack) applyAppRunningRequest();
    });

    // FETCH PACKS
    try {
        const res = await websiteRequest(API_PACKS, { headers: { Accept: 'application/json', 'Content-Type': 'application/json' } });
        if (!res.ok) throw new Error(`Failed to fetch packs: ${res.status}`);
        const data = await res.json();
        packSelect.innerHTML = '';
        const placeholder = document.createElement('option');
        placeholder.value = '';
        placeholder.textContent = 'Select a capsule...';
        packSelect.appendChild(placeholder);

        data.ValuesnCapsules.forEach(p => {
            const opt = document.createElement('option');
            opt.value = p.name;
            opt.textContent = p.name;
            packSelect.appendChild(opt);
        });

        if (appRequestedPack) {
            const requested = appRequestedPack;
            if (!applyAppCapsule(requested) && data.ValuesnCapsules.length > 0) {
                addLogLine('Dashboard capsule not found; using the first available capsule.', 'error');
                packSelect.value = data.ValuesnCapsules[0].name;
                packSelect.dispatchEvent(new Event('change', { bubbles: true }));
            }
        } else if (appRequestedRunning === true && data.ValuesnCapsules.length > 0) {
            // Start from the app should still work on a fresh config with no
            // saved capsule: select the first real capsule instead of staying
            // stuck on the placeholder option.
            packSelect.value = data.ValuesnCapsules[0].name;
            packSelect.dispatchEvent(new Event('change', { bubbles: true }));
        }
        packSelect.disabled = false;
        startBtn.disabled = false;
        stopBtn.disabled = true;
        addLogLine('Packs loaded.');
    } catch (err) {
        packSelect.innerHTML = '<option value="">Failed to load packs</option>';
        addLogLine('Error loading packs: ' + err.message, 'error');
        console.error(err);
        return;
    }



    // Coalesce rarity-list repainting: each successful pull updates the counters,
    // but rebuilding the entire rarity DOM for every request costs throughput.
    let countsRenderPending = false;
    function renderCounts() {
        if (countsRenderPending) return;
        countsRenderPending = true;
        window.setTimeout(() => {
            countsRenderPending = false;
            counts.innerHTML = '';
            rarities.forEach(r => {
                const title = document.createElement('div');
                title.style.fontWeight = '700';
                title.style.marginTop = '4px';
                title.textContent = r;
                counts.appendChild(title);
                const items = unlocks[r];
                if (!items || Object.keys(items).length === 0) {
                    const none = document.createElement('div');
                    none.textContent = '—';
                    none.style.fontSize = '12px';
                    counts.appendChild(none);
                } else {
                    Object.keys(items).forEach(k => {
                        const line = document.createElement('div');
                        line.textContent = `${k}: ${items[k].toLocaleString()}x`;
                        line.style.fontSize = '12px';
                        counts.appendChild(line);
                    });
                }
            });
        }, 200);
    }

    // Back off after every kind of failed open (401, 403, 429, 5xx, network and
    // unexpected replies), honour Retry-After, and let Start or a success clear it.
    let consecutiveOpenFailures = 0;
    let openBackoffUntil = 0;
    function noteOpenFailure(retryAfterSeconds) {
        consecutiveOpenFailures = Math.min(consecutiveOpenFailures + 1, 7);
        let wait = Math.min(64000, 1000 * Math.pow(2, consecutiveOpenFailures - 1));
        const seconds = Number(retryAfterSeconds);
        if (Number.isFinite(seconds) && seconds > 0) wait = Math.max(wait, Math.min(seconds, 300) * 1000);
        openBackoffUntil = Date.now() + wait;
        return wait;
    }
    function clearOpenBackoff() {
        consecutiveOpenFailures = 0;
        openBackoffUntil = 0;
    }

    async function doOpen() {
        if (!selectedPack) return false;
        if (inFlight) return;
        inFlight = true;
        const controller = new AbortController();
        activeOpenController = controller;
        try {
            const res = await websiteRequest(API_OPEN, {
                method: 'POST',
                headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
                body: JSON.stringify({ capsule: selectedPack }),
                signal: controller.signal
            });
            if (!res.ok) {
                const err = new Error('Open failed: ' + res.status);
                err.status = res.status;
                err.retryAfter = res.headers && res.headers.get ? res.headers.get('Retry-After') : null;
                throw err;
            }
            const response = await res.json();
            if (response?.rarity && response?.trian) {
                clearOpenBackoff();
                try {
                    const report = window.bridgeReportPull && window.bridgeReportPull(selectedPack, response.rarity, response.trian, !!response.new);
                    if (report && typeof report.catch === 'function') report.catch(console.error);
                } catch (reportError) {
                    console.warn('Could not sync this pull to the app dashboard', reportError);
                }
                if (response.new) unique = response.trian;
                unlocks[response.rarity][response.trian] = (unlocks[response.rarity][response.trian] || 0) + 1;
                opened++;
                recent.textContent = `RECENT UNIQUE: ${unique}`;
                openedEl.textContent = `CAPSULES OPENED: ${opened.toLocaleString()}`;
                addLogLine(`${response.rarity} ${response.trian} (${unlocks[response.rarity][response.trian]}x)`);
                renderCounts();
            } else {
                noteOpenFailure(null);
                addLogLine('Unexpected response', 'error');
                console.log(response);
            }
        } catch (err) {
            if (err && err.name === 'AbortError') {
                // Stop cancels the outstanding browser request where possible.
            } else if (!renewalPending) {
                const wait = noteOpenFailure(err && err.retryAfter);
                addLogLine('Open error: ' + (err && err.message) + ' (retrying in ' + Math.round(wait / 1000) + 's)', 'error');
                console.error(err);
            }
        } finally {
            if (activeOpenController === controller) activeOpenController = null;
            inFlight = false;
        }
    }

    async function openLoop() {
        while (true) {
            if (running) {
                const attempted = await doOpen();
                if (attempted === false) {
                    // No capsule is selected: wait instead of spinning and flooding the log.
                    await new Promise(r => setTimeout(r, 250));
                } else if (Date.now() < openBackoffUntil) {
                    // Cooling-off after a failed request, in short slices so Stop and
                    // Start react at once. Exponential from 1s up to 64s.
                    while (running && Date.now() < openBackoffUntil) {
                        await new Promise(r => setTimeout(r, 250));
                    }
                } else {
                    // Always yield even with sub-millisecond user delay.
                    await new Promise(r => setTimeout(r, Math.max(1, openDelayMs)));
                }
            } else {
                // The opener is initialized stopped; idle without spinning.
                await new Promise(r => setTimeout(r, 100));
            }
        }
    }
    openLoop();

    // Keep opener state independent of DOM button enabled state. This avoids
    // WebView automation silently losing a Start click during control mounting.
    function setOpenerRunning(wanted, source = 'dashboard') {
        if (wanted && !selectedPack) return false;
        if (wanted) {
            if (running) return true;
            running = true;
            clearOpenBackoff();
            resumeAfterRenewal = false;
            try { sessionStorage.removeItem('triPlusResumeOpeningAfterLogin'); } catch (_) {}
            reportOpenerStatus(true);
            startBtn.disabled = true;
            stopBtn.disabled = false;
            addLogLine(source === 'button' ? 'Opener started.' : 'Opener started from Triangulet Plus.');
            return true;
        }
        if (!running) {
            startBtn.disabled = false;
            stopBtn.disabled = true;
            reportOpenerStatus(false);
            return true;
        }
        running = false;
        if (activeOpenController) {
            try { activeOpenController.abort(); } catch (_) {}
            activeOpenController = null;
        }
        reportOpenerStatus(false);
        startBtn.disabled = false;
        stopBtn.disabled = true;
        addLogLine(source === 'button' ? 'Opener stopped.' : 'Opener stopped from Triangulet Plus.');
        return true;
    }

    startBtn.addEventListener('click', () => {
        appRequestedRunning = null;
        if (!setOpenerRunning(true, 'button')) addLogLine('Select a capsule first.', 'error');
    });

    stopBtn.addEventListener('click', () => {
        appRequestedRunning = null;
        setOpenerRunning(false, 'button');
    });

    // Keep dashboard requests pending until a capsule and the controls are ready.
    function applyAppRunningRequest() {
        if (!appControlsReady || appRequestedRunning === null) return false;
        const wanted = appRequestedRunning;
        if (wanted && !selectedPack) {
            if (packSelect.options.length > 1) {
                packSelect.selectedIndex = 1;
                packSelect.dispatchEvent(new Event('change', { bubbles: true }));
            }
            if (!selectedPack) return false;
        }
        if (!setOpenerRunning(wanted, 'dashboard')) return false;
        appRequestedRunning = null;
        return running === wanted;
    }
    window.__triPlusSetRunning = function(on) {
        appRequestedRunning = !!on;
        if (!appControlsReady) return false;
        const applied = applyAppRunningRequest();
        return applied && running === !!on;
    };
    appControlsReady = true;
    if (resumeAfterRenewal) {
        appRequestedRunning = true;
        addLogLine('Website session restored; resuming the opener that was running before renewal.');
    }
    if (appRequestedRunning !== null) {
        // Give the restored /stats page and opener controls one full second to settle
        // before resuming the previously running opener.
        window.setTimeout(() => applyAppRunningRequest(), 1000);
    }

    // === DRAG BOX ===
    (function drag(el) {
        let isDown = false, startX = 0, startY = 0, startLeft = 0, startTop = 0;
        el.style.cursor = 'move';
        header.addEventListener('mousedown', e => {
            if (['INPUT','SELECT','BUTTON'].includes(e.target.tagName)) return;
            isDown = true;
            startX = e.clientX; startY = e.clientY;
            startLeft = el.offsetLeft; startTop = el.offsetTop;
            document.body.style.userSelect = 'none';
        });
        document.addEventListener('mousemove', e => {
            if (!isDown) return;
            el.style.left = startLeft + (e.clientX - startX) + 'px';
            el.style.top = startTop + (e.clientY - startY) + 'px';
            el.style.right = 'auto';
            el.style.bottom = 'auto';
            el.style.position = 'fixed';
        });
        document.addEventListener('mouseup', () => { if (isDown) { isDown=false; document.body.style.userSelect=''; }});
    })(box);

    // Footer
    const footer = document.createElement('div');
    footer.style.marginTop = '6px';
    footer.style.fontSize = '11px';
    footer.innerHTML = `Owned and maintained by <a href="https://github.com/crysticat" target="_blank" style="color:#6cf">crysticat</a>`;
    content.appendChild(footer);

    console.log('%cTriangulet opener loaded', 'font-size:16px;color:green');
})();
