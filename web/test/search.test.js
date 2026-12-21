import { describe, expect, it } from 'vitest';
import { FAQ, FEATURES, NAV } from '../src/data.js';
import { buildIndex, fold, groupResults, highlights, score, search, snippet, stem, tokenize } from '../src/search.js';

const index = buildIndex();
const top = (q) => search(index, tokenize(q))[0];

describe('fold', () => {
  it('Türkçe harfleri sadeleştirir', () => {
    expect(fold('IŞIK Güncelleme Çöğüş')).toBe('isik guncelleme cogus');
  });
  it('uzunluğu korur (vurgulama konumları asıl metinde de geçerli olsun)', () => {
    for (const s of ['İstanbul', 'ışık', 'Ağ göre bağlan', "Discord'un sesi"]) expect(fold(s)).toHaveLength(s.length);
  });
});

describe('tokenize / stem', () => {
  it('boşluklara göre böler, boşları atar', () => {
    expect(tokenize('  Discord   SES ')).toEqual(['discord', 'ses']);
    expect(tokenize('')).toEqual([]);
  });
  it('uzun kelimelerin ekini kırpar, kısalara dokunmaz', () => {
    expect(stem('guncelleme')).toBe('guncell');
    expect(stem('kurulumu')).toBe('kurul');
    expect(stem('ses')).toBeNull();
  });
});

describe('dizin', () => {
  it('her bölümü, özelliği ve soruyu içerir', () => {
    expect(index.filter((x) => x.g === 'sec').length).toBe(NAV.length + 2);
    expect(index.filter((x) => x.go.feat).length).toBe(FEATURES.length);
    expect(index.filter((x) => x.g === 'faq').length).toBe(FAQ.length);
  });
  it('her öğenin bir hedefi var', () => {
    for (const x of index) expect(Object.keys(x.go).length).toBeGreaterThan(0);
  });
});

describe('puanlama ve sonuçlar', () => {
  it('başlıkta kelime başı eşleşme metinde geçmekten önce gelir', () => {
    const it1 = { g: 'feat', ft: 'reklam engeli', fx: '' };
    const it2 = { g: 'feat', ft: 'istatistik', fx: 'reklam sayisi' };
    expect(score(it1, ['reklam'])).toBeGreaterThan(score(it2, ['reklam']));
  });
  it('kelimelerden biri hiç geçmiyorsa sonuç değildir', () => {
    expect(score({ g: 'feat', ft: 'discord', fx: '' }, ['discord', 'zzzz'])).toBe(0);
  });
  it('beklenen ilk sonuçlar', () => {
    expect(top('reklam').title).toMatch(/Reklam/);
    expect(top('android tv').go).toEqual({ feat: 'Android TV' });
    expect(top('linux').go).toEqual({ os: 'linux' });
    expect(top('nasil guncellerim').g).toBe('faq');
    expect(top('smartscreen').go).toEqual({ faq: 0 }); // sorunun kimliğiyle de bulunur
  });
  it('boş aramada bölümler ve kurulum gösterilir', () => {
    const r = search(index, []);
    expect(r.some((x) => x.g === 'sec')).toBe(true);
    expect(r.some((x) => x.g === 'inst')).toBe(true);
  });
  it('en fazla 12 sonuç, aynı gruptakiler bir arada', () => {
    const r = search(index, tokenize('discord'));
    expect(r.length).toBeLessThanOrEqual(12);
    const groups = groupResults(r).map((g) => g.g);
    expect(new Set(groups).size).toBe(groups.length);
    expect(groupResults(r).flatMap((g) => g.items.map((i) => i.n))).toEqual(r.map((_, n) => n));
  });
  it('anlamsız arama boş döner', () => {
    expect(search(index, tokenize('qqqzzzxx'))).toEqual([]);
  });
});

describe('snippet / highlights', () => {
  const long = `${'a '.repeat(80)}hedef kelime burada ${'b '.repeat(80)}`;
  it('uzun metinde aranan yerin çevresini keser', () => {
    const s = snippet(long, fold(long), ['hedef']);
    expect(s).toContain('hedef');
    expect(s.startsWith('…')).toBe(true);
    expect(s.length).toBeLessThanOrEqual(112);
  });
  it('kısa metne dokunmaz', () => {
    expect(snippet('kısa metin', 'kisa metin', ['metin'])).toBe('kısa metin');
  });
  it('vurgular örtüşmez ve sıralıdır, Türkçe harflerde de doğru yerdedir', () => {
    const text = 'Güncelleme ve güncel sürüm';
    const h = highlights(text, ['guncel']);
    expect(h.map(([a, b]) => text.slice(a, b))).toEqual(['Güncel', 'güncel']);
    for (let i = 1; i < h.length; i++) expect(h[i][0]).toBeGreaterThanOrEqual(h[i - 1][1]);
  });
  it('kelime yoksa vurgu yok', () => {
    expect(highlights('metin', [])).toEqual([]);
  });
});
