// Yenilikler sayfası: GitHub sürüm notlarından kullanıcıyı ilgilendiren maddeler

// Kullanıcıyı ilgilendirmeyen satırlar (paket, CI, site, belge) gösterilmez
const SKIP = /^(Paketler|CI|E2E|README|MSIX|Site|Web sitesi|GitHub|Ekran görüntüleri|Belgeler|Kod imza|Sürüm:|Testler|Merge)\b/i;

export function parseNotes(body) {
  return body.split(/\r?\n/)
    .map((l) => l.match(/^\s*[-*]\s+(.+)$/)?.[1]?.trim())
    .filter((l) => l && !SKIP.test(l))
    .map((l) => l.replace(/\s*\(#\d+\)$/, '').replace(/^./, (c) => c.toLocaleUpperCase('tr')));
}
