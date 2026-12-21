#!/usr/bin/env python3
"""record.js'nin karelerini (zaman damgalı JPEG) sabit 30 kare/sn videoya çevirir.
Kullanım: encode.py KARE_KLASÖRÜ ÇIKTI_ADI   ->  ÇIKTI_ADI.mp4 (H.264), ÇIKTI_ADI.webm (VP9), ÇIKTI_ADI.jpg (kapak)"""
import json, os, subprocess, sys

src, out = sys.argv[1], sys.argv[2]
fr = json.load(open(os.path.join(src, 'frames.json')))
lst = os.path.join(src, 'list.txt')
with open(lst, 'w') as f:
    for a, b in zip(fr, fr[1:] + [None]):
        d = (b['t'] - a['t']) if b else 0.6
        f.write(f"file '{os.path.join(src, a['file'])}'\nduration {max(d, 0.001):.4f}\n")
    f.write(f"file '{os.path.join(src, fr[-1]['file'])}'\n")
base = ['ffmpeg', '-loglevel', 'error', '-y', '-f', 'concat', '-safe', '0', '-i', lst,
        '-vf', 'fps=30,scale=1920:1080:flags=lanczos,format=yuv420p']
subprocess.run(base + ['-c:v', 'libx264', '-preset', 'slow', '-crf', '24', '-tune', 'animation', '-movflags', '+faststart', out + '.mp4'], check=True)
subprocess.run(base + ['-c:v', 'libvpx-vp9', '-crf', '36', '-b:v', '0', '-row-mt', '1', '-deadline', 'good', '-cpu-used', '2', out + '.webm'], check=True)
dur = fr[-1]['t'] - fr[0]['t']
print(f'{len(fr)} kare, {dur:.1f} sn')
# kapak: uygulamanın "Bağlı" olduğu an (28. sn), sitede oynat düğmesinin arkasında durur
subprocess.run(['ffmpeg', '-loglevel', 'error', '-y', '-ss', '28', '-i', out + '.mp4', '-frames:v', '1', '-vf', 'scale=1280:-2', '-q:v', '4', out + '.jpg'], check=True)
