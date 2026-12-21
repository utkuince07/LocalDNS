#!/usr/bin/env python3
"""narration.json'daki anlatımı sahne sahne seslendirir.
Kullanım: tts.py DİL SES_MODELLERİ_KLASÖRÜ ÇIKTI_KLASÖRÜ  ->  ÇIKTI/<sahne>.wav, durations.json (saniye), texts.json (altyazı)
TTS_ENGINE=chatterbox (varsayılan): doğal ses; pip install chatterbox-tts faster-whisper "setuptools<81".
  Her cümle birkaç kez üretilir, Whisper ile yazıya dökülür ve metne en yakın okunan seçilir.
TTS_ENGINE=piper: hızlı ama daha robotik; pip install piper-tts, ses modelleri huggingface.co/rhasspy/piper-voices."""
import json, os, subprocess, sys, wave

lang, models, out = sys.argv[1], sys.argv[2], sys.argv[3]
here = os.path.dirname(os.path.abspath(__file__))
nar = json.load(open(os.path.join(here, 'narration.json'), encoding='utf-8'))
os.makedirs(out, exist_ok=True)
engine = os.environ.get('TTS_ENGINE', 'chatterbox')
# altyazı metni: ses motoru için yazılmış okunuşlar yazılışa çevrilir
fix = {'Lokal Di En Es': 'LocalDNS', 'Diskord': 'Discord', 'Vi Pi En': 'VPN', 'Linuks': 'Linux', 'Mak O Es': 'macOS'}
def sub(x):
    for a, b in fix.items():
        x = x.replace(a, b)
    return x

def piper_say(text, f):
    model = os.path.join(models, nar['voices'][lang] + '.onnx')
    subprocess.run([os.environ.get('PIPER', 'piper'), '-m', model, '-f', f, '--sentence-silence', '0.35'], input=text.encode(),
                   check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)

if engine == 'chatterbox':
    import difflib, re
    import torch, torchaudio as ta
    from chatterbox.mtl_tts import ChatterboxMultilingualTTS
    from faster_whisper import WhisperModel
    cb = ChatterboxMultilingualTTS.from_pretrained(device='cpu')
    stt = WhisperModel('small', device='cpu', compute_type='int8')
    norm = lambda x: re.sub(r'[^a-zçğıöşü]', '', x.replace('I', 'ı').replace('İ', 'i').lower())
    takes = int(os.environ.get('TTS_TAKES', '4'))

    def cb_say(text, f):
        best = None
        for seed in range(takes):
            torch.manual_seed(seed)
            a = cb.generate(text, language_id=lang)
            segs, _ = stt.transcribe(ta.functional.resample(a, cb.sr, 16000)[0].numpy(), language=lang)
            heard = norm(' '.join(x.text for x in segs))
            score = max(difflib.SequenceMatcher(None, heard, norm(t)).ratio() for t in (text, sub(text)))
            if best is None or score > best[0]:
                best = (score, a)
            if score >= 0.97:
                break
        ta.save(f, best[1], cb.sr, encoding='PCM_S', bits_per_sample=16)
        return best[0]

dur = {}
for name, sc in nar['scenes'].items():
    f = os.path.join(out, name + '.wav')
    if engine == 'chatterbox':
        print(name, round(cb_say(sc[lang], f), 2), flush=True)
    else:
        piper_say(sc[lang], f)
    with wave.open(f) as w:
        dur[name] = round(w.getnframes() / w.getframerate(), 3)
json.dump(dur, open(os.path.join(out, 'durations.json'), 'w'))
json.dump({n: sub(sc[lang]) for n, sc in nar['scenes'].items()}, open(os.path.join(out, 'texts.json'), 'w', encoding='utf-8'), ensure_ascii=False)
print(lang, dur)
