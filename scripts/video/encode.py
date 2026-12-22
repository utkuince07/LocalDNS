#!/usr/bin/env python3
"""record.js'nin karelerini (zaman damgalı JPEG) sabit 30 kare/sn videoya çevirir.
Kullanım: encode.py KARE_KLASÖRÜ ÇIKTI_ADI [ANLATIM_KLASÖRÜ]   ->  ÇIKTI_ADI.mp4 (H.264), ÇIKTI_ADI.webm (VP9), ÇIKTI_ADI.webp (kapak)
ANLATIM_KLASÖRÜ (tts.py çıktısı) verilirse sahne sesleri record.js'nin marks.json'daki anlarına yerleştirilir
ve ÇIKTI_ADI.vtt altyazısı yazılır."""
import json, os, subprocess, sys

src, out = sys.argv[1], sys.argv[2]
fr = json.load(open(os.path.join(src, 'frames.json')))
lst = os.path.join(src, 'list.txt')
with open(lst, 'w') as f:
    for a, b in zip(fr, fr[1:] + [None]):
        d = (b['t'] - a['t']) if b else 0.6
        f.write(f"file '{os.path.join(src, a['file'])}'\nduration {max(d, 0.001):.4f}\n")
    f.write(f"file '{os.path.join(src, fr[-1]['file'])}'\n")
dur = fr[-1]['t'] - fr[0]['t'] + 0.6
base = ['ffmpeg', '-loglevel', 'error', '-y', '-f', 'concat', '-safe', '0', '-i', lst]
vf = ['-vf', 'fps=30,scale=1920:1080:flags=lanczos,format=yuv420p']
aud, amp4, aweb = [], ['-an'], ['-an']
if len(sys.argv) > 3:
    nar = sys.argv[3]
    marks = json.load(open(os.path.join(src, 'marks.json')))
    names = [n for n in marks if os.path.exists(os.path.join(nar, n + '.wav'))]
    mix = os.path.join(src, 'voice.wav')
    cmd = ['ffmpeg', '-loglevel', 'error', '-y']
    for n in names:
        cmd += ['-i', os.path.join(nar, n + '.wav')]
    parts = ''.join(f"[{i}:a]aresample=48000,adelay={max(0, int((marks[n] - fr[0]['t']) * 1000))}:all=1[a{i}];" for i, n in enumerate(names))
    flt = parts + ''.join(f'[a{i}]' for i in range(len(names))) + f'amix=inputs={len(names)}:normalize=0,apad,atrim=0:{dur:.3f},loudnorm=I=-16:TP=-1.5:LRA=11,aresample=48000[out]'
    subprocess.run(cmd + ['-filter_complex', flt, '-map', '[out]', '-ac', '1', mix], check=True)
    # altyazı: her sahnenin cümleleri, sesin süresine uzunluklarıyla orantılı bölünür
    import re
    texts = json.load(open(os.path.join(nar, 'texts.json'), encoding='utf-8'))
    durs = json.load(open(os.path.join(nar, 'durations.json')))
    ts = lambda x: f'{int(x // 3600):02}:{int(x % 3600 // 60):02}:{x % 60:06.3f}'
    cues = []
    for n in names:
        sents = [x for x in re.split(r'(?<=[.!?])\s+', texts[n].strip()) if x]
        t0, total = marks[n] - fr[0]['t'], sum(len(x) for x in sents)
        for x in sents:
            t1 = t0 + durs[n] * len(x) / total
            cues.append(f'{ts(t0)} --> {ts(t1)}\n{x}')
            t0 = t1
    open(out + '.vtt', 'w', encoding='utf-8').write('WEBVTT\n\n' + '\n\n'.join(cues) + '\n')
    aud = ['-i', mix, '-map', '0:v', '-map', '1:a', '-shortest']
    amp4, aweb = ['-c:a', 'aac', '-b:a', '96k'], ['-c:a', 'libopus', '-b:a', '64k']
subprocess.run(base + aud + vf + ['-c:v', 'libx264', '-preset', 'slow', '-crf', '24', '-tune', 'animation'] + amp4 + ['-movflags', '+faststart', out + '.mp4'], check=True)
subprocess.run(base + aud + vf + ['-c:v', 'libvpx-vp9', '-crf', '36', '-b:v', '0', '-row-mt', '1', '-deadline', 'good', '-cpu-used', '2'] + aweb + [out + '.webm'], check=True)
print(f'{len(fr)} kare, {dur:.1f} sn')
# kapak: uygulamanın "Bağlı" olduğu an (bağlan sahnesinin 8. sn'si), sitede oynat düğmesinin arkasında durur
mk = os.path.join(src, 'marks.json')
at = json.load(open(mk))['connect'] - fr[0]['t'] + 8 if os.path.exists(mk) else 28
subprocess.run(['ffmpeg', '-loglevel', 'error', '-y', '-ss', f'{at:.2f}', '-i', out + '.mp4', '-frames:v', '1', '-vf', 'scale=1280:-2', '-c:v', 'libwebp', '-quality', '80', out + '.webp'], check=True)
