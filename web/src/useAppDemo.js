import { useCallback, useEffect, useRef, useState } from 'react';
import { locale, t } from './i18n.js';

// Canlı demo: uygulamanın durum akışını taklit eder, gerçek bağlantı yapmaz.
export const DNS_LIST = [['cf', 'Cloudflare'], ['google', 'Google'], ['quad9', 'Quad9'], ['adguard', 'AdGuard']];
export const AD_LEVELS = { normal: ['Normal', t('~174 bin', '~174k')], pro: [t('Güçlü', 'Strong'), t('~235 bin', '~235k')] };
const AD_HOSTS = ['doubleclick.net', 'googlesyndication.com', 'app-measurement.com', 'adservice.google.com', 'ads.yahoo.com'];
const stamp = () => new Date().toLocaleTimeString(locale, { hour12: false });

export function useAppDemo() {
  const [state, setState] = useState('kapalı'); // kapalı | başlıyor | açık | duruyor
  const [tab, setTab] = useState('home');
  const [uptime, setUptime] = useState(0);
  const [queries, setQueries] = useState(0);
  const [voice, setVoice] = useState(null); // null: kanala girilmedi, true: bağlandı
  // her kayıt kalıcı bir sıra numarası taşır (listede anahtar olarak kullanılır)
  const [logs, setLogs] = useState(() => [{ id: 0, line: `${stamp()}  ${t('LocalDNS hazır (yönetici).', 'LocalDNS ready (administrator).')}` }]);
  const [ad, setAd] = useState(true);
  const [adLevel, setAdLevel] = useState('normal');
  const [adCount, setAdCount] = useState(0);
  const [dns, setDns] = useState(['cf']);
  const [upd, setUpd] = useState('idle'); // idle | checking | latest
  const [tunnels, setTunnels] = useState(0);
  const [blocked, setBlocked] = useState([]); // son engellenenler: [{ name, count }]
  const [allowed, setAllowed] = useState([]);
  const timersRef = useRef([]);

  const log = useCallback((line) => setLogs((l) => [...l.slice(-40), { id: l[l.length - 1].id + 1, line: `${stamp()}  ${line}` }]), []);
  const later = (fn, ms) => timersRef.current.push(setTimeout(fn, ms));
  useEffect(() => () => timersRef.current.forEach(clearTimeout), []);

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
        if (Math.random() < 0.4) log(`[i] ${t('reklam engellendi', 'ad blocked')}: ${h}`);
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
    log(t('[i] Bağlanılıyor…', '[i] Connecting…'));
    later(() => {
      setState('açık');
      setQueries(6);
      if (ad) log(t(`[OK] Reklam engelleyici: ${AD_LEVELS[adLevel][1]} adres (${AD_LEVELS[adLevel][0]} liste).`, `[OK] Ad blocker: ${AD_LEVELS[adLevel][1]} addresses (${AD_LEVELS[adLevel][0]} list).`));
      log(t('[OK] Bağlı: Discord ve bütün adresler güvenli DNS\'ten çözülüyor; engelli siteler kendiliğinden algılanıp tünelden açılıyor.', '[OK] Connected: Discord and all addresses resolve over secure DNS; blocked sites are detected and opened through the tunnel.'));
      later(() => {
        setVoice(true);
        log(t('[OK] Ses sunucusu doğrudan bağlandı (güvenli DNS ile çözüldü).', '[OK] Voice server connected directly (resolved over secure DNS).'));
      }, 2600);
    }, 1300);
  }, [state, ad, adLevel, log]);

  const disconnect = useCallback(() => {
    if (state !== 'açık') return;
    timersRef.current.forEach(clearTimeout);
    timersRef.current = [];
    setState('duruyor');
    log(t('[i] Bağlantı kesiliyor…', '[i] Disconnecting…'));
    later(() => {
      setState('kapalı');
      setVoice(null);
      log(t('[OK] Bütün kurallar geri alındı.', '[OK] All rules undone.'));
    }, 800);
  }, [state, log]);

  const toggle = useCallback(() => (state === 'açık' ? disconnect() : connect()), [state, connect, disconnect]);


  // Loglar › Son engellenenler › İzin ver: yeniden bağlanmadan
  const allow = useCallback((h) => {
    setAllowed((a) => (a.includes(h) ? a : [...a, h]));
    setBlocked((b) => b.filter((x) => x.name !== h));
    log(`[OK] ${t('İzin verildi', 'Allowed')}: ${h}`);
  }, [log]);


  const changeAd = useCallback((v) => {
    setAd(v);
    log(v ? t(`[OK] Reklam engelleyici açıldı (${AD_LEVELS[adLevel][0]} liste).`, `[OK] Ad blocker on (${AD_LEVELS[adLevel][0]} list).`) : t('[i] Reklam engelleyici kapatıldı.', '[i] Ad blocker off.'));
  }, [adLevel, log]);

  const changeAdLevel = useCallback((l) => {
    setAdLevel(l);
    log(t(`[i] Reklam listesi: ${AD_LEVELS[l][0]} (${AD_LEVELS[l][1]} adres).`, `[i] Ad list: ${AD_LEVELS[l][0]} (${AD_LEVELS[l][1]} addresses).`));
  }, [log]);

  // en az bir DNS sunucusu seçili kalır
  const toggleDns = useCallback((id) => {
    const next = dns.includes(id) ? (dns.length > 1 ? dns.filter((x) => x !== id) : dns) : [...dns, id];
    if (next === dns) return;
    setDns(next);
    log(`[i] ${t('DNS sunucusu', 'DNS server')}: ${DNS_LIST.filter(([k]) => next.includes(k)).map(([, n]) => n).join(', ')}`);
  }, [dns, log]);

  const checkUpdate = useCallback(() => {
    setUpd('checking');
    later(() => setUpd('latest'), 900);
  }, []);

  const repair = useCallback(() => log(t('[OK] DNS ve proxy ayarları eski hâline döndürüldü.', '[OK] DNS and proxy settings restored.')), [log]);

  return {
    state, tab, uptime, queries, voice, logs, ad, adLevel, adCount, dns, upd, tunnels, blocked,
    allow,
    connect, disconnect, toggle, setTab, setAd: changeAd, setAdLevel: changeAdLevel, toggleDns, checkUpdate, repair, log,
  };
}

export function formatUptime(t) {
  const h = Math.floor(t / 3600);
  const m = Math.floor((t % 3600) / 60);
  const s = t % 60;
  return h ? t(`${h} sa ${m} dk`, `${h} h ${m} min`) : `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}
