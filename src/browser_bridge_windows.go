//go:build windows

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const bridgeMaxBody = 4 << 20

const trianguletSiteOrigin = "https://tri.pengpowers.xyz"

type bridgeJob struct {
	ID      string
	Method  string
	URL     string
	Headers map[string][]string
	Body    string
}

type bridgeResult struct {
	Status  int
	Headers map[string]string
	Body    string
	Error   string
}

type bridgeRequestEnvelope struct {
	Job bridgeJob
}

type bridgeResultEnvelope struct {
	ID     string
	Result bridgeResult
}

type bridgeCredentialsRequest struct {
	Origin string `json:"origin"`
}

type bridgeCredentialsResponse struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type bridgeSessionEnvelope struct {
	Ready bool
}

type bridgeStatusEnvelope struct {
	Running bool
}

type browserPullEvent struct {
	Capsule string
	Rarity  string
	Trian   string
	New     bool
}

type browserBridge struct {
	addr      string
	key       string
	pageNonce string
	listener net.Listener
	server   *http.Server
	queue    chan bridgeJob

	mu            sync.Mutex
	pending       map[string]chan bridgeResult
	readyAt       time.Time
	sessionReady       bool
	openerRunning     bool
	resumeAfterSession bool
	openerStarted time.Time
	openerStatusAt time.Time
	nextID        atomic.Uint64

	onSession     func(bool)
	onPull        func(string, openResp)
	getCredentials func() (string, string)
}

var (
	browserBridgeMu       sync.Mutex
	browserBridgeInstance *browserBridge
)

func ensureBrowserBridge() (*browserBridge, error) {
	browserBridgeMu.Lock()
	defer browserBridgeMu.Unlock()
	if browserBridgeInstance != nil {
		return browserBridgeInstance, nil
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		_ = ln.Close()
		return nil, err
	}

	b := &browserBridge{
		addr:     ln.Addr().String(),
		key:      hex.EncodeToString(secret[:]),
		listener: ln,
		queue:    make(chan bridgeJob, 64),
		pending:  make(map[string]chan bridgeResult),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/bridge/next", b.handleNext)
	mux.HandleFunc("/bridge/request", b.handleRequest)
	mux.HandleFunc("/bridge/result", b.handleResult)
	mux.HandleFunc("/bridge/session", b.handleSession)
	mux.HandleFunc("/bridge/status", b.handleStatus)
	mux.HandleFunc("/bridge/pull", b.handlePull)
	mux.HandleFunc("/bridge/credentials", b.handleCredentials)
	b.server = &http.Server{Handler: mux, ReadHeaderTimeout: 3 * time.Second}
	go func() { _ = b.server.Serve(ln) }()
	browserBridgeInstance = b
	return b, nil
}

func (b *browserBridge) authorized(r *http.Request) bool {
	return b.key != "" && r.Header.Get("X-Bridge-Key") == b.key
}

// The WebView process polls this endpoint. A poll marks the browser transport
// alive; the separate /session endpoint confirms that the user is signed in.
func (b *browserBridge) handleNext(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet || !b.authorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	b.mu.Lock()
	b.readyAt = time.Now()
	b.mu.Unlock()
	select {
	case job := <-b.queue:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(job)
	case <-r.Context().Done():
	case <-time.After(900 * time.Millisecond):
		w.WriteHeader(http.StatusNoContent)
	}
}

func (b *browserBridge) handleRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !b.authorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, bridgeMaxBody)
	var env bridgeRequestEnvelope
	if err := json.NewDecoder(r.Body).Decode(&env); err != nil {
		http.Error(w, "invalid bridge request", http.StatusBadRequest)
		return
	}
	job := env.Job
	if job.Method == "" || job.URL == "" {
		http.Error(w, "missing method or URL", http.StatusBadRequest)
		return
	}

	id := strconv.FormatUint(b.nextID.Add(1), 10)
	job.ID = id
	ch := make(chan bridgeResult, 1)
	b.mu.Lock()
	b.pending[id] = ch
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.pending, id)
		b.mu.Unlock()
	}()

	select {
	case b.queue <- job:
	case <-r.Context().Done():
		return
	case <-time.After(5 * time.Second):
		http.Error(w, "browser session queue is busy", http.StatusGatewayTimeout)
		return
	}
	select {
	case result := <-ch:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	case <-r.Context().Done():
	case <-time.After(25 * time.Second):
		http.Error(w, "browser session request timed out", http.StatusGatewayTimeout)
	}
}

func (b *browserBridge) handleResult(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !b.authorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, bridgeMaxBody)
	var env bridgeResultEnvelope
	if err := json.NewDecoder(r.Body).Decode(&env); err != nil {
		http.Error(w, "invalid result", http.StatusBadRequest)
		return
	}
	b.mu.Lock()
	ch := b.pending[env.ID]
	b.mu.Unlock()
	if ch == nil {
		w.WriteHeader(http.StatusGone)
		return
	}
	select {
	case ch <- env.Result:
	default:
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleCredentials releases saved sign-in details only to the local WebView
// bridge after it identifies the exact Triangulet origin.
func (b *browserBridge) handleCredentials(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !b.authorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req bridgeCredentialsRequest
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil {
		http.Error(w, "invalid credential request", http.StatusBadRequest)
		return
	}
	if req.Origin != trianguletSiteOrigin {
		http.Error(w, "origin not allowed", http.StatusForbidden)
		return
	}
	b.mu.Lock()
	get := b.getCredentials
	b.mu.Unlock()
	var out bridgeCredentialsResponse
	if get != nil {
		out.Username, out.Password = get()
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(out)
}

func (b *browserBridge) handleSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !b.authorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var state bridgeSessionEnvelope
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&state) != nil {
		http.Error(w, "invalid session state", http.StatusBadRequest)
		return
	}
	b.mu.Lock()
	changed := b.sessionReady != state.Ready
	b.sessionReady = state.Ready
	if !state.Ready {
		if b.openerRunning && !b.openerStatusAt.IsZero() && time.Since(b.openerStatusAt) <= 5*time.Second {
			b.resumeAfterSession = true
		}
		b.openerRunning = false
		b.openerStarted = time.Time{}
		b.openerStatusAt = time.Now()
	}
	callback := b.onSession
	b.mu.Unlock()
	if changed && callback != nil {
		callback(state.Ready)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (b *browserBridge) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !b.authorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var state bridgeStatusEnvelope
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&state) != nil {
		http.Error(w, "invalid opener state", http.StatusBadRequest)
		return
	}
	b.mu.Lock()
	now := time.Now()
	if state.Running && !b.openerRunning {
		b.openerStarted = now
	}
	if !state.Running {
		b.openerStarted = time.Time{}
	}
	b.openerRunning = state.Running
	b.openerStatusAt = now
	b.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (b *browserBridge) handlePull(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !b.authorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var event browserPullEvent
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&event) != nil ||
		strings.TrimSpace(event.Capsule) == "" ||
		strings.TrimSpace(event.Rarity) == "" ||
		strings.TrimSpace(event.Trian) == "" {
		http.Error(w, "invalid pull event", http.StatusBadRequest)
		return
	}
	b.mu.Lock()
	callback := b.onPull
	b.mu.Unlock()
	if callback != nil {
		callback(event.Capsule, openResp{Rarity: event.Rarity, Trian: event.Trian, New: event.New})
	}
	w.WriteHeader(http.StatusNoContent)
}

func (b *browserBridge) takeResumeAfterSession() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	resume := b.resumeAfterSession
	b.resumeAfterSession = false
	return resume
}

func (b *browserBridge) isReady() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return time.Since(b.readyAt) < 12*time.Second
}

func (b *browserBridge) hasSession() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.sessionReady
}

func (b *browserBridge) isOpening() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.openerRunning && !b.openerStatusAt.IsZero() && time.Since(b.openerStatusAt) <= 5*time.Second
}

func (b *browserBridge) endpoint(path string) string {
	return "http://" + b.addr + path
}

// postJSON is called by Go callbacks inside the WebView process. It keeps all
// browser-to-app messages on localhost; the website page never contacts localhost.
func (b *browserBridge) postJSON(path string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, b.endpoint(path), bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("X-Bridge-Key", b.key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("browser bridge HTTP %d", resp.StatusCode)
	}
	return nil
}

func (b *browserBridge) reportSessionState(ready bool) error {
	return b.postJSON("/bridge/session", bridgeSessionEnvelope{Ready: ready})
}

func (b *browserBridge) reportOpenerStatus(running bool) error {
	return b.postJSON("/bridge/status", bridgeStatusEnvelope{Running: running})
}

func (b *browserBridge) reportPull(capsule, rarity, trian string, isNew bool) error {
	return b.postJSON("/bridge/pull", browserPullEvent{
		Capsule: capsule,
		Rarity:  rarity,
		Trian:   trian,
		New:     isNew,
	})
}

// credentialsForPage requests the locally saved login. The page caller must
// identify itself as the exact HTTPS Triangulet origin.
func (b *browserBridge) credentialsForPage(origin, nonce string) (bridgeCredentialsResponse, error) {
	if origin != trianguletSiteOrigin || b.pageNonce == "" || nonce != b.pageNonce || b.addr == "" || b.key == "" {
		return bridgeCredentialsResponse{}, errors.New("website origin not allowed")
	}
	raw, err := json.Marshal(bridgeCredentialsRequest{Origin: origin})
	if err != nil {
		return bridgeCredentialsResponse{}, err
	}
	req, err := http.NewRequest(http.MethodPost, b.endpoint("/bridge/credentials"), bytes.NewReader(raw))
	if err != nil {
		return bridgeCredentialsResponse{}, err
	}
	req.Header.Set("X-Bridge-Key", b.key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return bridgeCredentialsResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return bridgeCredentialsResponse{}, fmt.Errorf("credential bridge HTTP %d", resp.StatusCode)
	}
	var out bridgeCredentialsResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&out); err != nil {
		return bridgeCredentialsResponse{}, err
	}
	return out, nil
}

func (b *browserBridge) postResult(id, payload string) error {
	var result bridgeResult
	if err := json.Unmarshal([]byte(payload), &result); err != nil {
		return err
	}
	raw, err := json.Marshal(bridgeResultEnvelope{ID: id, Result: result})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, b.endpoint("/bridge/result"), bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("X-Bridge-Key", b.key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusGone {
		return fmt.Errorf("bridge result HTTP %d", resp.StatusCode)
	}
	return nil
}

// setCapsule changes website opener' actual capsule selection in the signed-in website.
// The script stores the requested value if its capsule list has not loaded yet.
func (b *browserBridge) setCapsule(capsule string) bool {
	if capsule == "" || !b.isReady() || !b.hasSession() {
		return false
	}
	raw, err := json.Marshal(bridgeRequestEnvelope{Job: bridgeJob{Method: "SET_CAPSULE", URL: capsule}})
	if err != nil {
		return false
	}
	req, err := http.NewRequest(http.MethodPost, b.endpoint("/bridge/request"), bytes.NewReader(raw))
	if err != nil {
		return false
	}
	req.Header.Set("X-Bridge-Key", b.key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var result bridgeResult
	if json.NewDecoder(io.LimitReader(resp.Body, bridgeMaxBody)).Decode(&result) != nil {
		return false
	}
	return result.Status >= 200 && result.Status < 300 && result.Error == ""
}

// setDelay updates the live delay used by the website opener loop.
func (b *browserBridge) setDelay(ms float64) bool {
	if ms < 0 || ms > 60000 {
		return false
	}
	if !b.isReady() || !b.hasSession() {
		return false
	}
	raw, err := json.Marshal(bridgeRequestEnvelope{Job: bridgeJob{Method: "SET_DELAY", URL: strconv.FormatFloat(ms, 'f', -1, 64)}})
	if err != nil {
		return false
	}
	req, err := http.NewRequest(http.MethodPost, b.endpoint("/bridge/request"), bytes.NewReader(raw))
	if err != nil {
		return false
	}
	req.Header.Set("X-Bridge-Key", b.key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var result bridgeResult
	if json.NewDecoder(io.LimitReader(resp.Body, bridgeMaxBody)).Decode(&result) != nil {
		return false
	}
	return result.Status >= 200 && result.Status < 300 && result.Error == ""
}

// setRunning controls website opener' own Start/Stop buttons from the restored dashboard.
func (b *browserBridge) setRunning(running bool) bool {
	if !b.isReady() || !b.hasSession() {
		return false
	}
	raw, err := json.Marshal(bridgeRequestEnvelope{Job: bridgeJob{Method: "SET_RUNNING", URL: strconv.FormatBool(running)}})
	if err != nil {
		return false
	}
	req, err := http.NewRequest(http.MethodPost, b.endpoint("/bridge/request"), bytes.NewReader(raw))
	if err != nil {
		return false
	}
	req.Header.Set("X-Bridge-Key", b.key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 6 * time.Second}).Do(req)
	if err != nil || resp == nil {
		return false
	}
	var result bridgeResult
	decodeErr := json.NewDecoder(io.LimitReader(resp.Body, bridgeMaxBody)).Decode(&result)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || decodeErr != nil ||
		result.Status < 200 || result.Status >= 300 || result.Error != "" {
		return false
	}

	// A bridge acknowledgement only means the page received or queued the
	// command. Require a newer website heartbeat with the requested state.
	confirmedAfter := time.Now()
	return b.waitForOpenerState(running, confirmedAfter, 4*time.Second)
}

// waitForOpenerState ignores the previous heartbeat. This prevents the native
// dashboard from treating a queued Start/Stop command as already completed.
func (b *browserBridge) waitForOpenerState(wanted bool, after time.Time, timeout time.Duration) bool {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	ticker := time.NewTicker(75 * time.Millisecond)
	defer ticker.Stop()
	for {
		b.mu.Lock()
		confirmed := !b.openerStatusAt.IsZero() &&
			b.openerStatusAt.After(after) && b.openerRunning == wanted
		b.mu.Unlock()
		if confirmed {
			return true
		}
		select {
		case <-deadline.C:
			return false
		case <-ticker.C:
		}
	}
}


type browserAwareTransport struct {
	native *http.Transport
}

func newBrowserAwareTransport(native *http.Transport) http.RoundTripper {
	return &browserAwareTransport{native: native}
}

func (t *browserAwareTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	b := currentBrowserBridge()
	if b == nil || !b.isReady() || !b.hasSession() || !isTrianguletRequest(req.URL) {
		return t.native.RoundTrip(req)
	}
	return b.roundTrip(req)
}

func currentBrowserBridge() *browserBridge {
	browserBridgeMu.Lock()
	defer browserBridgeMu.Unlock()
	return browserBridgeInstance
}

func isTrianguletRequest(u *url.URL) bool {
	return u != nil && strings.EqualFold(u.Hostname(), "tri.pengpowers.xyz") &&
		(u.Scheme == "https" || u.Scheme == "http")
}

func (b *browserBridge) roundTrip(req *http.Request) (*http.Response, error) {
	body := ""
	if req.Body != nil {
		raw, err := io.ReadAll(io.LimitReader(req.Body, bridgeMaxBody))
		_ = req.Body.Close()
		if err != nil {
			return nil, err
		}
		body = base64.StdEncoding.EncodeToString(raw)
	}
	job := bridgeJob{Method: req.Method, URL: req.URL.String(), Headers: map[string][]string(req.Header), Body: body}
	raw, err := json.Marshal(bridgeRequestEnvelope{Job: job})
	if err != nil {
		return nil, err
	}
	local, err := http.NewRequestWithContext(req.Context(), http.MethodPost, b.endpoint("/bridge/request"), bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	local.Header.Set("X-Bridge-Key", b.key)
	local.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 26 * time.Second}).Do(local)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("browser session bridge HTTP %d", resp.StatusCode)
	}
	var result bridgeResult
	if err := json.NewDecoder(io.LimitReader(resp.Body, bridgeMaxBody)).Decode(&result); err != nil {
		return nil, err
	}
	if result.Error != "" {
		return nil, errors.New(result.Error)
	}
	data, err := base64.StdEncoding.DecodeString(result.Body)
	if err != nil {
		return nil, err
	}
	h := make(http.Header, len(result.Headers))
	for k, v := range result.Headers {
		h.Add(k, v)
	}
	status := result.Status
	if status < 100 || status > 599 {
		return nil, fmt.Errorf("browser returned invalid HTTP status %d", status)
	}
	return &http.Response{
		Status:        fmt.Sprintf("%d %s", status, http.StatusText(status)),
		StatusCode:    status,
		Header:        h,
		Body:          io.NopCloser(bytes.NewReader(data)),
		ContentLength: int64(len(data)),
		Request:       req,
	}, nil
}

func bridgePoll(ctx context.Context, addr, key string) (*bridgeJob, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/bridge/next", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Bridge-Key", key)
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bridge poll HTTP %d", resp.StatusCode)
	}
	var job bridgeJob
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&job); err != nil {
		return nil, err
	}
	return &job, nil
}

func bridgeScript(job bridgeJob) string {
	raw, _ := json.Marshal(job)
	const script = `(async()=>{const j=%s;try{
if(j.Method==='SET_CAPSULE'){
 let ok=false;
 try{
  if(typeof window.__triPlusSetCapsule==='function')ok=window.__triPlusSetCapsule(j.URL)!==false;
  else{window.__triPlusPendingCapsule=j.URL;ok=!!j.URL;}
 }catch(e){}
 await window.bridgeDeliver(j.ID,JSON.stringify({Status:ok?200:503,Headers:{},Body:''}));return;
}
if(j.Method==='SET_DELAY'){
 let ok=false;
 try{ok=typeof window.__triPlusSetDelay==='function'&&window.__triPlusSetDelay(Number(j.URL))!==false;}catch(e){}
 await window.bridgeDeliver(j.ID,JSON.stringify({Status:ok?200:503,Headers:{},Body:''}));return;
}
if(j.Method==='SET_RUNNING'){
 let ok=false;
 try{
  const desired=j.URL==='true';
  // Persist the intent before calling page code so an unmounted opener can
  // consume it during initialization.
  window.__triPlusPendingRunning=desired;
  if(typeof window.__triPlusSetRunning==='function'){
   const applied=window.__triPlusSetRunning(desired)!==false;
   if(applied)delete window.__triPlusPendingRunning;
   // A queued request is accepted, but native code must still wait for the
   // actual running heartbeat before treating Start as complete.
   ok=applied||desired;
  }else{
   ok=true;
  }
 }catch(e){
  if(j.URL==='true'){window.__triPlusPendingRunning=true;ok=true;}
 }
 await window.bridgeDeliver(j.ID,JSON.stringify({Status:ok?202:503,Headers:{},Body:''}));return;
}
if(j.Method==='NAVIGATE'){
 if(!/^https:\/\/tri\.pengpowers\.xyz(?:\/|$)/i.test(j.URL))throw new Error('blocked navigation host');
 window.location.assign(j.URL);
 await window.bridgeDeliver(j.ID,JSON.stringify({Status:200,Headers:{},Body:''}));return;
}
const h=new Headers();
for(const k of Object.keys(j.Headers||{})){h.set(k,(j.Headers[k]||[]).join(', '));}
let token='';
try{const site=window.triangulet||(typeof triangulet!=='undefined'?triangulet:null);if(site&&site.tokenraw)token=String(site.tokenraw);}catch(e){}
if(!token){try{const c=document.cookie.split(';').map(x=>x.trim()).find(x=>x.indexOf('tokenraw=')===0);if(c){const raw=c.slice(9);try{token=decodeURIComponent(raw);}catch(e){token=raw;}}}catch(e){}}
if(token)h.set('authorization',token);
let body;
if(j.Body){const s=atob(j.Body);const a=new Uint8Array(s.length);for(let i=0;i<s.length;i++)a[i]=s.charCodeAt(i);body=a;}
const r=await fetch(j.URL,{method:j.Method,headers:h,body,credentials:'include',cache:'no-store',redirect:'follow'});
const a=new Uint8Array(await r.arrayBuffer());let bin='';
for(let i=0;i<a.length;i+=32768)bin+=String.fromCharCode(...a.subarray(i,Math.min(i+32768,a.length)));
await window.bridgeDeliver(j.ID,JSON.stringify({Status:r.status,Headers:Object.fromEntries(r.headers.entries()),Body:btoa(bin)}));
}catch(e){await window.bridgeDeliver(j.ID,JSON.stringify({Error:String(e)}));}})();`
	return fmt.Sprintf(script, string(raw))
}

func browserSessionAvailable() bool {
	b := currentBrowserBridge()
	return b != nil && b.isReady() && b.hasSession()
}

func browserOpenerRunning() bool {
	b := currentBrowserBridge()
	return b != nil && b.isReady() && b.isOpening()
}

// navigateBrowserURL only permits the Triangulet site. A session reset can
// bring the user to the site's own logout page without exposing a general URL bridge.
func navigateBrowserURL(target string) bool {
	u, err := url.Parse(target)
	if err != nil || !strings.EqualFold(u.Scheme, "https") ||
		!strings.EqualFold(u.Hostname(), "tri.pengpowers.xyz") {
		return false
	}
	b := currentBrowserBridge()
	if b == nil || !b.isReady() {
		return false
	}
	showBrowserWindow()
	job := bridgeJob{ID: strconv.FormatUint(b.nextID.Add(1), 10), Method: "NAVIGATE", URL: u.String()}
	select {
	case b.queue <- job:
		return true
	case <-time.After(2 * time.Second):
		return false
	}
}
