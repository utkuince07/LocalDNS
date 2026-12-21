import { describe, expect, it } from 'vitest';
import { APP, FAQ, FEATURES, FEAT_CATS, NAV, myDownload } from '../src/data.js';
import { parseNotes } from '../src/notes.js';

const UA = {
  win: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130 Safari/537.36',
  android: 'Mozilla/5.0 (Linux; Android 14; Pixel 7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130 Mobile Safari/537.36',
  linux: 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130 Safari/537.36',
  linuxArm: 'Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130 Safari/537.36',
  mac: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17 Safari/605.1.15',
  iphone: 'Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148',
};

describe('myDownload: cihaza göre indirme', () => {
  it.each([
    ['win', 'windows', APP.setup],
    ['android', 'android', APP.apk],
    ['linux', 'linux', APP.linux],
    ['linuxArm', 'linux', APP.linuxArm],
    ['mac', 'mac', APP.mac],
    ['iphone', 'ios', '#kurulum'],
  ])('%s → %s', (ua, os, href) => {
    const d = myDownload(UA[ua]);
    expect(d.os).toBe(os);
    expect(d.href).toBe(href);
  });
  it('indirme adresleri GitHub sürümlerinden', () => {
    for (const k of ['setup', 'apk', 'linux', 'mac']) expect(APP[k]).toMatch(/^https:\/\/github\.com\/utkuince07\/LocalDNS\/releases\/latest\/download\//);
  });
});

describe('site verisi', () => {
  it('menüdeki her bölümün kimliği tek', () => {
    expect(new Set(NAV.map((n) => n.id)).size).toBe(NAV.length);
  });
  it('her özellik var olan bir gruba ait ve başlıklar tek', () => {
    const cats = new Set(FEAT_CATS.map((c) => c.id));
    for (const f of FEATURES) expect(cats.has(f.cat)).toBe(true);
    expect(new Set(FEATURES.map((f) => f.title)).size).toBe(FEATURES.length);
  });
  it('her sorunun cevabı var', () => {
    for (const f of FAQ) expect(f.a.length).toBeGreaterThan(10);
  });
});

describe('parseNotes: sürüm notları', () => {
  it('yalnızca kullanıcıyı ilgilendiren maddeleri alır', () => {
    const body = ['## Yenilikler', '- yeni renk paleti (#12)', '* Simge rengi seçilebilir', '- CI: derleme hızlandı', '- Site: arama', '- GitHub sayfası: yeni görüntüler', '- Ekran görüntüleri: yenilendi', 'düz satır'].join('\r\n');
    expect(parseNotes(body)).toEqual(['Yeni renk paleti', 'Simge rengi seçilebilir']);
  });
  it('Türkçe büyük harf kuralı: i → İ', () => {
    expect(parseNotes('- ilk madde')).toEqual(['İlk madde']);
  });
});

import { parseNotice } from '../src/notice.js';

describe('duyuru', () => {
  it('yalnızca açık ve metinli duyuruyu gösterir', () => {
    expect(parseNotice(null)).toBe(null);
    expect(parseNotice({ active: false, tr: 'x' })).toBe(null);
    expect(parseNotice({ active: true, tr: '  ' })).toBe(null);
    expect(parseNotice({ active: true, id: '1', tr: 'Merhaba' })).toEqual({ id: '1', level: 'info', text: 'Merhaba', link: '' });
  });
  it('İngilizce yoksa Türkçesini, güvensiz bağlantıyı göstermez', () => {
    const n = parseNotice({ active: true, level: 'warn', tr: 'Türkçe', link: 'javascript:alert(1)' }, 'en');
    expect(n.text).toBe('Türkçe');
    expect(n.level).toBe('warn');
    expect(n.link).toBe('');
    expect(parseNotice({ active: true, tr: 'a', en: 'b', link: 'https://x.y/z' }, 'en')).toMatchObject({ text: 'b', link: 'https://x.y/z' });
  });
});

import { ago, nextVersions, notesFrom, runState, userFacing, validVersion } from '../src/admin/util.js';

describe('yönetim yardımcıları', () => {
  it('sonraki sürüm numaraları', () => {
    expect(nextVersions('v2.0.43')).toEqual({ patch: '2.0.44', minor: '2.1.0', major: '3.0.0' });
    expect(nextVersions('beta')).toBeNull();
    expect(validVersion('v2.0.44')).toBe(true);
    expect(validVersion('2.0')).toBe(false);
  });
  it('kullanıcıyı ilgilendiren değişiklikler ve notlar', () => {
    expect(userFacing('Oyun modu: DNS bekletmeme')).toBe(true);
    expect(userFacing('Site: yeni tasarım')).toBe(false);
    expect(userFacing('Bump vite from 5 to 8')).toBe(false);
    expect(notesFrom(['A', ' B '])).toBe('- A\n- B');
  });
  it('test durumu ve zaman', () => {
    expect(runState({ status: 'completed', conclusion: 'success' })).toBe('ok');
    expect(runState({ status: 'in_progress' })).toBe('run');
    expect(runState({ status: 'completed', conclusion: 'failure' })).toBe('bad');
    const now = Date.parse('2026-12-21T12:00:00Z');
    expect(ago('2026-12-21T11:30:00Z', now)).toBe('30 dk önce');
    expect(ago('2026-12-21T09:00:00Z', now)).toBe('3 sa önce');
  });
});
