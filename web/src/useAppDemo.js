import { useCallback, useEffect, useRef, useState } from 'react';
import { METHODS } from './data.js';

// Canlı demo: uygulamanın durum akışını taklit eder, gerçek bağlantı yapmaz.
const MODE_NAMES = { discord: 'Discord', oyun: 'Oyun', web: 'Web' };
const stamp = () => new Date().toLocaleTimeString('tr-TR', { hour12: false });

export function useAppDemo() {
  const [state, setState] = useState('kapalı'); // kapalı | başlıyor | açık | duruyor
  const [mode, setModeRaw] = useState('discord');
  const [tab, setTab] = useState('home');
  const [method, setMethodRaw] = useState(1);
  const [uptime, setUptime] = useState(0);
  const [queries, setQueries] = useState(0);
  const [voice, setVoice] = useState(null); // null: kanala girilmedi, true: bağlandı
  const [logs, setLogs] = useState(() => [`${stamp()}  LocalDNS hazır (yönetici).`]);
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
    }, 1000);
    return () => clearInterval(id);
  }, [state]);

  const connect = useCallback(() => {
    if (state !== 'kapalı') return;
    setState('başlıyor');
    setUptime(0);
    setQueries(0);
    setVoice(null);
    log(`[i] ${MODE_NAMES[mode]} modu başlatılıyor…`);
    later(() => {
      setState('açık');
      setQueries(6);
      if (mode === 'web') {
        log('[OK] Web modu açık: tarayıcı proxy betiği ayarlandı.');
        return;
      }
      log(`[OK] ${MODE_NAMES[mode]} modu açık: ${mode === 'discord' ? 'discord.com, discord.gg, discord.media …' : 'riotgames.com'}`);
      if (mode === 'discord') {
        later(() => {
          setVoice(true);
          log('[OK] Ses sunucusu doğrudan bağlandı (güvenli DNS ile çözüldü).');
        }, 2600);
      }
    }, 1300);
  }, [state, mode, method, log]);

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

  const setMode = useCallback((m) => {
    if (state === 'kapalı') setModeRaw(m);
  }, [state]);

  const setMethod = useCallback((n) => {
    setMethodRaw(n);
    log(`[i] Ses aşma yöntemi: ${n} (${METHODS[n - 1].name})`);
    if (state === 'açık' && mode === 'discord') log(`[OK] Ses (UDP) aşması yeniden başlatıldı (yöntem ${n}).`);
  }, [state, mode, log]);

  return { state, mode, tab, method, uptime, queries, voice, logs, connect, disconnect, toggle, setMode, setTab, setMethod };
}

export function formatUptime(t) {
  const h = Math.floor(t / 3600);
  const m = Math.floor((t % 3600) / 60);
  const s = t % 60;
  return h ? `${h} sa ${m} dk` : `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}
