// ==UserScript==
// @name         Triangulet Plus token sender
// @namespace    crysticat
// @version      1
// @description  Sends your login token to the Triangulet Plus app running on THIS computer (127.0.0.1 only), so it never needs a manual paste.
// @match        https://tri.pengpowers.xyz/*
// @grant        none
// @run-at       document-idle
// ==/UserScript==
(function () {
  var last = "";
  function send() {
    var t = window.triangulet && window.triangulet.tokenraw;
    if (!t || t === last) return;
    fetch("http://127.0.0.1:8766/token", {
      method: "POST",
      headers: { "Content-Type": "text/plain" },
      body: String(t),
    }).then(function (r) { if (r.ok) last = t; }).catch(function () {});
  }
  send();
  setInterval(send, 20000);
})();
