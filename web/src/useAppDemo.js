import { useCallback, useEffect, useRef, useState } from 'react';
import { METHODS } from './data.js';

// Canlı demo: uygulamanın durum akışını taklit eder, gerçek bağlantı yapmaz.
export const DNS_LIST = [['cf', 'Cloudflare'], ['google', 'Google'], ['quad9', 'Quad9'], ['adguard', 'AdGuard']];
export const AD_LEVELS = { normal: ['Normal', '~174 bin'], pro: ['Güçlü', '~235 bin'] };
const AD_HOSTS = ['doubleclick.net', 'googlesyndication.com', 'app-measurement.com', 'adservice.google.com', 'ads.yahoo.com'];
const stamp = () => new Date().toLocaleTimeString('tr-TR', { hour12: false });

export function useAppDemo() {
  const [state, setState] = useState('kapalı'); // kapalı | başlıyor | açık | duruyor
  const [tab, setTab] = useState('home');
  const [method, setMethodRaw] = useState(1);
  const [uptime, setUptime] = useState(0);
  const [queries, setQueries] = useState(0);
  const [voice, setVoice] = useState(null); // null: kanala girilmedi, true: bağlandı
  const [logs, setLogs] = useState(() => [`${stamp()}  LocalDNS hazır (yönetici).`]);
  const [ad, setAdRaw] = useState(true);
  const [adLevel, setAdLevelRaw] = useState('normal');
  const [adCount, setAdCount] = useState(0);
  const [dns, setDnsRaw] = useState(['cf']);
  const [upd, setUpd] = useState('idle'); // idle | checking | latest
  const [tunnels, setTunnels] = useState(0);
  const [blocked, setBlocked] = useState([]); // son engellenenler: [{ name, count }]
  const [allowed, setAllowed] = useState([]);
  const timers = useRef([]);

  const log = useCallback((line) => setLogs((l) => [...l.slice(-40), `${stamp()}  ${line}`]), []);
  const later = (fn, ms) => timers.current.push(setTimeout(fn, ms));
  useEffect(() => () => timers.current.forEach(clearTimeout), []);

  // bağlıyken süre ve sorgu sayacı ilerler
  useEffect(() => {
    if (state !== 'açık') return undefined;
    const id = setInterval(() => {
      setUptime((u) => u + 1);
      setQueries((q) => q + Math.floor(Math.random() * 4));
      if (Math.random() < 0.3) setTunnels((t) => t + 1);
      const hosts = AD_HOSTS.filter((h) => !allowed.includes(h));
      if (ad && hosts.length && Math.random() < 0.18) {
        const h = hosts[Math.floor(Math.random() * hosts.length)];
        setAdCount((c) => c + 1);
        setBlocked((b) => {
          const old = b.find((x) => x.name === h);
          return [{ name: h, count: old ? old.count + 1 : 1 }, ...b.filter((x) => x.name !== h)].slice(0, 6);
        });
        if (Math.random() < 0.4) log(`[i] reklam engellendi: ${h}`);
      }
    }, 1000);
    return () => clearInterval(id);
  }, [state, ad, allowed, log]);

  const connect = useCallback(() => {
    if (state !== 'kapalı') return;
    setState('başlıyor');
    setUptime(0);
    setQueries(0);
    setVoice(null);
    setTunnels(0);
    setAdCount(0);
    setBlocked([]);
    log('[i] Bağlanılıyor…');
    later(() => {
      setState('açık');
      setQueries(6);
      if (ad) log(`[OK] Reklam engelleyici: ${AD_LEVELS[adLevel][1]} adres (${AD_LEVELS[adLevel][0]} liste).`);
      log('[OK] Bağlı: Discord ve bütün adresler güvenli DNS\'ten çözülüyor; engelli siteler kendiliğinden algılanıp tünelden açılıyor.');
      later(() => {
        setVoice(true);
        log('[OK] Ses sunucusu doğrudan bağlandı (güvenli DNS ile çözüldü).');
      }, 2600);
    }, 1300);
  }, [state, ad, adLevel, log]);

  const disconnect = useCallback(() => {
    if (state !== 'açık') return;
    timers.current.forEach(clearTimeout);
    timers.current = [];
    setState('duruyor');
    log('[i] Bağlantı kesiliyor…');
    later(() => {
      setState('kapalı');
      setVoice(null);
      log('[OK] Bütün kurallar geri alındı.');
    }, 800);
  }, [state, log]);

  const toggle = useCallback(() => (state === 'açık' ? disconnect() : connect()), [state, connect, disconnect]);


  // Loglar › Son engellenenler › İzin ver: yeniden bağlanmadan
  const allow = useCallback((h) => {
    setAllowed((a) => (a.includes(h) ? a : [...a, h]));
    setBlocked((b) => b.filter((x) => x.name !== h));
    log(`[OK] İzin verildi: ${h}`);
  }, [log]);

  const setMethod = useCallback((n) => {
    setMethodRaw(n);
    log(`[i] Ses aşma yöntemi: ${n} (${METHODS[n - 1].name})`);
    if (state === 'açık') log(`[OK] Ses (UDP) aşması yeniden başlatıldı (yöntem ${n}).`);
  }, [state, log]);

  const setAd = useCallback((v) => {
    setAdRaw(v);
    log(v ? `[OK] Reklam engelleyici açıldı (${AD_LEVELS[adLevel][0]} liste).` : '[i] Reklam engelleyici kapatıldı.');
  }, [adLevel, log]);

  const setAdLevel = useCallback((l) => {
    setAdLevelRaw(l);
    log(`[i] Reklam listesi: ${AD_LEVELS[l][0]} (${AD_LEVELS[l][1]} adres).`);
  }, [log]);

  // en az bir DNS sunucusu seçili kalır
  const toggleDns = useCallback((id) => {
    setDnsRaw((d) => {
      const next = d.includes(id) ? (d.length > 1 ? d.filter((x) => x !== id) : d) : [...d, id];
      if (next !== d) log(`[i] DNS sunucusu: ${DNS_LIST.filter(([k]) => next.includes(k)).map(([, n]) => n).join(', ')}`);
      return next;
    });
  }, [log]);

  const checkUpdate = useCallback(() => {
    setUpd('checking');
    later(() => setUpd('latest'), 900);
  }, []);

  const repair = useCallback(() => log("[OK] DNS ve proxy ayarları eski hâline döndürüldü."), [log]);

  return {
    state, tab, method, uptime, queries, voice, logs, ad, adLevel, adCount, dns, upd, tunnels, blocked,
    allow,
    connect, disconnect, toggle, setTab, setMethod, setAd, setAdLevel, toggleDns, checkUpdate, repair, log,
  };
}

export function formatUptime(t) {
  const h = Math.floor(t / 3600);
  const m = Math.floor((t % 3600) / 60);
  const s = t % 60;
  return h ? `${h} sa ${m} dk` : `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}
