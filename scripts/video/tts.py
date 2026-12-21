#!/usr/bin/env python3
"""narration.json'daki anlatımı Piper ses motoruyla sahne sahne seslendirir.
Kullanım: tts.py DİL SES_MODELLERİ_KLASÖRÜ ÇIKTI_KLASÖRÜ  ->  ÇIKTI/<sahne>.wav ve ÇIKTI/durations.json (saniye)
Gerekenler: pip install piper-tts; ses modelleri: huggingface.co/rhasspy/piper-voices (narration.json'daki adlar)."""
import json, os, subprocess, sys, wave

lang, models, out = sys.argv[1], sys.argv[2], sys.argv[3]
here = os.path.dirname(os.path.abspath(__file__))
nar = json.load(open(os.path.join(here, 'narration.json'), encoding='utf-8'))
model = os.path.join(models, nar['voices'][lang] + '.onnx')
piper = os.environ.get('PIPER', 'piper')
os.makedirs(out, exist_ok=True)
dur = {}
for name, sc in nar['scenes'].items():
    f = os.path.join(out, name + '.wav')
    subprocess.run([piper, '-m', model, '-f', f, '--sentence-silence', '0.35'], input=sc[lang].encode(), check=True,
                   stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    with wave.open(f) as w:
        dur[name] = round(w.getnframes() / w.getframerate(), 3)
json.dump(dur, open(os.path.join(out, 'durations.json'), 'w'))
# altyazı metni: ses motoru için yazılmış okunuşlar yazılışa çevrilir
fix = {'Lokal Di En Es': 'LocalDNS', 'Diskord': 'Discord', 'Vi Pi En': 'VPN', 'Linuks': 'Linux', 'Mak O Es': 'macOS'}
def sub(x):
    for a, b in fix.items():
        x = x.replace(a, b)
    return x
json.dump({n: sub(sc[lang]) for n, sc in nar['scenes'].items()}, open(os.path.join(out, 'texts.json'), 'w', encoding='utf-8'), ensure_ascii=False)
print(lang, dur)
