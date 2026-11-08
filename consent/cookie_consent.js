(function () {
  "use strict";

  var STORAGE_KEY = "cookie_consent_accepted";
  var LOADED_FLAG = "__cookieConsentMetrikaLoaded";

  function storageGet(key) {
    try {
      return window.localStorage.getItem(key);
    } catch (e) {
      return null;
    }
  }

  function storageSet(key, value) {
    try {
      window.localStorage.setItem(key, value);
    } catch (e) {}
  }

  function banners() {
    return document.querySelectorAll(".cookie-consent-banner");
  }

  function readMetrikaID() {
    var nodes = banners();
    for (var i = 0; i < nodes.length; i++) {
      var id = nodes[i].getAttribute("data-cookie-consent-metrika-id") || "";
      if (/^\d+$/.test(id)) return id;
    }
    return "";
  }

  function hideAll() {
    banners().forEach(function (el) {
      el.remove();
    });
  }

  function loadMetrika(id) {
    if (!/^\d+$/.test(id)) return;
    if (window[LOADED_FLAG]) return;
    window[LOADED_FLAG] = true;

    var src = "https://mc.yandex.ru/metrika/tag.js?id=" + id;
    (function (m, e, t, r, i, k, a) {
      m[i] = m[i] || function () { (m[i].a = m[i].a || []).push(arguments); };
      m[i].l = 1 * new Date();
      for (var j = 0; j < document.scripts.length; j++) {
        if (document.scripts[j].src === r) return;
      }
      k = e.createElement(t);
      a = e.getElementsByTagName(t)[0];
      k.async = 1;
      k.src = r;
      if (a && a.parentNode) a.parentNode.insertBefore(k, a);
      else (e.head || e.documentElement).appendChild(k);
    })(window, document, "script", src, "ym");

    window.ym(Number(id), "init", {
      ssr: true,
      webvisor: true,
      clickmap: true,
      ecommerce: "dataLayer",
      referrer: document.referrer,
      url: location.href,
      accurateTrackBounce: true,
      trackLinks: true
    });
  }

  function accept() {
    var id = readMetrikaID();
    storageSet(STORAGE_KEY, "true");
    hideAll();
    loadMetrika(id);
  }

  function onClick(event) {
    var target = event.target;
    if (!target || typeof target.closest !== "function") return;
    if (!target.closest("[data-cookie-consent-accept], .cookie-consent-banner__button")) return;
    accept();
  }

  function start() {
    document.addEventListener("click", onClick);
    if (storageGet(STORAGE_KEY) === "true") {
      var id = readMetrikaID();
      hideAll();
      loadMetrika(id);
    }
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start);
  } else {
    start();
  }
})();
