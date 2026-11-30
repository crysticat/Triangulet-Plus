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

type bridgeJob struct {
	ID string
	Method string
	URL string
	Headers map[string][]string
	Body string
}
type bridgeResult struct {
	Status int
	Headers map[string]string
	Body string
	Error string
}
type bridgeRequestEnvelope struct { Job bridgeJob }
type bridgeResultEnvelope struct { ID string; Result bridgeResult }

type browserBridge struct {
	addr string
	key string
	listener net.Listener
	server *http.Server
	queue chan bridgeJob
	mu sync.Mutex
	pending map[string]chan bridgeResult
	readyAt time.Time
	nextID atomic.Uint64
}
var (
	browserBridgeMu sync.Mutex
	browserBridgeInstance *browserBridge
)

func ensureBrowserBridge() (*browserBridge, error) {
	browserBridgeMu.Lock()
	defer browserBridgeMu.Unlock()
	if browserBridgeInstance != nil { return browserBridgeInstance, nil }
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil { return nil, err }
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil { ln.Close(); return nil, err }
	b := &browserBridge{addr:ln.Addr().String(), key:hex.EncodeToString(secret[:]), listener:ln, queue:make(chan bridgeJob,64), pending:make(map[string]chan bridgeResult)}
	mux := http.NewServeMux()
	mux.HandleFunc("/bridge/next", b.handleNext)
	mux.HandleFunc("/bridge/request", b.handleRequest)
	mux.HandleFunc("/bridge/result", b.handleResult)
	b.server = &http.Server{Handler:mux, ReadHeaderTimeout:3*time.Second}
	go func(){ _ = b.server.Serve(ln) }()
	browserBridgeInstance = b
	return b,nil
}
func (b *browserBridge) authorized(r *http.Request) bool { return b.key!="" && r.Header.Get("X-Bridge-Key")==b.key }
func (b *browserBridge) handleNext(w http.ResponseWriter,r *http.Request) {
	if r.Method!=http.MethodGet || !b.authorized(r) { http.Error(w,"unauthorized",401); return }
	b.mu.Lock(); b.readyAt=time.Now(); b.mu.Unlock()
	select {
	case job:=<-b.queue: w.Header().Set("Content-Type","application/json"); _=json.NewEncoder(w).Encode(job)
	case <-r.Context().Done():
	case <-time.After(900*time.Millisecond): w.WriteHeader(http.StatusNoContent)
	}
}
func (b *browserBridge) handleRequest(w http.ResponseWriter,r *http.Request) {
	if r.Method!=http.MethodPost || !b.authorized(r) { http.Error(w,"unauthorized",401); return }
	r.Body=http.MaxBytesReader(w,r.Body,bridgeMaxBody)
	var env bridgeRequestEnvelope
	if err:=json.NewDecoder(r.Body).Decode(&env); err!=nil { http.Error(w,"invalid bridge request",400); return }
	job:=env.Job
	if job.Method=="" || job.URL=="" { http.Error(w,"missing method or URL",400); return }
	id:=strconv.FormatUint(b.nextID.Add(1),10); job.ID=id
	ch:=make(chan bridgeResult,1)
	b.mu.Lock(); b.pending[id]=ch; b.mu.Unlock()
	defer func(){ b.mu.Lock(); delete(b.pending,id); b.mu.Unlock() }()
	select {
	case b.queue<-job:
	case <-r.Context().Done(): return
	case <-time.After(5*time.Second): http.Error(w,"browser session queue is busy",504); return
	}
	select {
	case result:=<-ch: w.Header().Set("Content-Type","application/json"); _=json.NewEncoder(w).Encode(result)
	case <-r.Context().Done():
	case <-time.After(25*time.Second): http.Error(w,"browser session request timed out",504)
	}
}
func (b *browserBridge) handleResult(w http.ResponseWriter,r *http.Request) {
	if r.Method!=http.MethodPost || !b.authorized(r) { http.Error(w,"unauthorized",401); return }
	r.Body=http.MaxBytesReader(w,r.Body,bridgeMaxBody)
	var env bridgeResultEnvelope
	if err:=json.NewDecoder(r.Body).Decode(&env); err!=nil { http.Error(w,"invalid result",400); return }
	b.mu.Lock(); ch:=b.pending[env.ID]; b.mu.Unlock()
	if ch==nil { w.WriteHeader(http.StatusGone); return }
	select { case ch<-env.Result: default: }
	w.WriteHeader(http.StatusNoContent)
}
func (b *browserBridge) isReady() bool { b.mu.Lock(); defer b.mu.Unlock(); return time.Since(b.readyAt)<12*time.Second }
func (b *browserBridge) endpoint(path string) string { return "http://"+b.addr+path }
func (b *browserBridge) postResult(id,payload string) error {
	var result bridgeResult
	if err:=json.Unmarshal([]byte(payload),&result); err!=nil { return err }
	raw,err:=json.Marshal(bridgeResultEnvelope{ID:id,Result:result}); if err!=nil{return err}
	req,err:=http.NewRequest(http.MethodPost,b.endpoint("/bridge/result"),bytes.NewReader(raw)); if err!=nil{return err}
	req.Header.Set("X-Bridge-Key",b.key); req.Header.Set("Content-Type","application/json")
	resp,err:=(&http.Client{Timeout:5*time.Second}).Do(req); if err!=nil{return err}; resp.Body.Close()
	if resp.StatusCode!=204 && resp.StatusCode!=410 { return fmt.Errorf("bridge result HTTP %d",resp.StatusCode) }
	return nil
}

type browserAwareTransport struct{ native *http.Transport }
func newBrowserAwareTransport(native *http.Transport) http.RoundTripper { return &browserAwareTransport{native:native} }
func (t *browserAwareTransport) RoundTrip(req *http.Request) (*http.Response,error) {
	b:=currentBrowserBridge()
	if b==nil || !b.isReady() || !isTrianguletRequest(req.URL) { return t.native.RoundTrip(req) }
	return b.roundTrip(req)
}
func currentBrowserBridge() *browserBridge { browserBridgeMu.Lock(); defer browserBridgeMu.Unlock(); return browserBridgeInstance }
func isTrianguletRequest(u *url.URL) bool { return u!=nil && strings.EqualFold(u.Hostname(),"tri.pengpowers.xyz") && (u.Scheme=="https"||u.Scheme=="http") }
func (b *browserBridge) roundTrip(req *http.Request) (*http.Response,error) {
	body:=""
	if req.Body!=nil { raw,err:=io.ReadAll(io.LimitReader(req.Body,bridgeMaxBody)); req.Body.Close(); if err!=nil{return nil,err}; body=base64.StdEncoding.EncodeToString(raw) }
	job:=bridgeJob{Method:req.Method,URL:req.URL.String(),Headers:map[string][]string(req.Header),Body:body}
	raw,err:=json.Marshal(bridgeRequestEnvelope{Job:job}); if err!=nil{return nil,err}
	local,err:=http.NewRequestWithContext(req.Context(),http.MethodPost,b.endpoint("/bridge/request"),bytes.NewReader(raw)); if err!=nil{return nil,err}
	local.Header.Set("X-Bridge-Key",b.key); local.Header.Set("Content-Type","application/json")
	resp,err:=(&http.Client{Timeout:26*time.Second}).Do(local); if err!=nil{return nil,err}; defer resp.Body.Close()
	if resp.StatusCode!=200 { return nil,fmt.Errorf("browser session bridge HTTP %d",resp.StatusCode) }
	var result bridgeResult
	if err:=json.NewDecoder(io.LimitReader(resp.Body,bridgeMaxBody)).Decode(&result); err!=nil{return nil,err}
	if result.Error!="" { return nil,errors.New(result.Error) }
	data,err:=base64.StdEncoding.DecodeString(result.Body); if err!=nil{return nil,err}
	h:=make(http.Header,len(result.Headers)); for k,v:=range result.Headers { h.Add(k,v) }
	status:=result.Status; if status<100||status>599{return nil,fmt.Errorf("browser returned invalid HTTP status %d",status)}
	return &http.Response{Status:fmt.Sprintf("%d %s",status,http.StatusText(status)),StatusCode:status,Header:h,Body:io.NopCloser(bytes.NewReader(data)),ContentLength:int64(len(data)),Request:req},nil
}

func bridgePoll(ctx context.Context,addr,key string) (*bridgeJob,error) {
	req,err:=http.NewRequestWithContext(ctx,http.MethodGet,"http://"+addr+"/bridge/next",nil); if err!=nil{return nil,err}
	req.Header.Set("X-Bridge-Key",key)
	resp,err:=(&http.Client{Timeout:3*time.Second}).Do(req); if err!=nil{return nil,err}; defer resp.Body.Close()
	if resp.StatusCode==204{return nil,nil}; if resp.StatusCode!=200{return nil,fmt.Errorf("bridge poll HTTP %d",resp.StatusCode)}
	var job bridgeJob; if err:=json.NewDecoder(io.LimitReader(resp.Body,1<<20)).Decode(&job); err!=nil{return nil,err}; return &job,nil
}
func bridgeScript(job bridgeJob) string {
	raw, _ := json.Marshal(job)
	const script = "(async()=>{const j=%s;try{if(j.Method==='NAVIGATE'){if(!/^https:\\/\\/tri\\.pengpowers\\.xyz(?:\\/|$)/i.test(j.URL))throw new Error('blocked navigation host');window.location.assign(j.URL);await window.bridgeDeliver(j.ID,JSON.stringify({Status:200,Headers:{},Body:''}));return;}const h=new Headers();for(const k of Object.keys(j.Headers||{})){h.set(k,(j.Headers[k]||[]).join(', '));}if(window.triangulet&&window.triangulet.tokenraw)h.set('authorization',String(window.triangulet.tokenraw));let body;if(j.Body){const s=atob(j.Body);const a=new Uint8Array(s.length);for(let i=0;i<s.length;i++)a[i]=s.charCodeAt(i);body=a;}const r=await fetch(j.URL,{method:j.Method,headers:h,body,credentials:'include',cache:'no-store',redirect:'follow'});const a=new Uint8Array(await r.arrayBuffer());let bin='';for(let i=0;i<a.length;i+=32768)bin+=String.fromCharCode(...a.subarray(i,Math.min(i+32768,a.length)));await window.bridgeDeliver(j.ID,JSON.stringify({Status:r.status,Headers:Object.fromEntries(r.headers.entries()),Body:btoa(bin)}));}catch(e){await window.bridgeDeliver(j.ID,JSON.stringify({Error:String(e)}));}})();"
	return fmt.Sprintf(script, string(raw))
}

func browserSessionAvailable() bool {
	b := currentBrowserBridge()
	return b != nil && b.isReady()
}

// navigateBrowserURL only permits the Triangulet site. A recognized opener reset
// can bring the user to the site's own logout page without exposing a general URL bridge.
func navigateBrowserURL(target string) bool {
	u, err := url.Parse(target)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || !strings.EqualFold(u.Hostname(), "tri.pengpowers.xyz") {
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
