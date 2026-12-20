# shots.js'in ara görüntülerini README'deki son hallerine getirir. Kullanım: python3 compose.py WORK OUT
import sys
from PIL import Image, ImageDraw, ImageFilter

W, OUT = sys.argv[1], sys.argv[2]

# Android: ana sayfa ve Loglar yan yana (900×900)
a, b = Image.open(f'{W}/and-home.png'), Image.open(f'{W}/and-log.png')
c = Image.new('RGB', (900, 900)); c.paste(a, (0, 0)); c.paste(b, (450, 0))
c.save(f'{OUT}/android-app-v2.png', optimize=True)

# İngilizce Windows görüntüleri: 256 renge indirilir (dosya boyutu)
for src, dst in [('en-on.png', 'en-home.png'), ('en-set.png', 'en-settings.png')]:
    im = Image.open(f'{W}/{src}').convert('RGB').quantize(colors=256, method=Image.Quantize.MEDIANCUT, dither=Image.Dither.NONE)
    im.save(f'{OUT}/{dst}', optimize=True)

# Site: masaüstü görüntüsünün sağ altına telefon çerçevesi
for l in ['tr', 'en']:
    d = Image.open(f'{W}/site-d-{l}.png').convert('RGBA'); m = Image.open(f'{W}/site-m-{l}.png').convert('RGB')
    w, h = d.size
    mw = 300; mh = int(m.height * mw / m.width); m = m.resize((mw, mh), Image.LANCZOS)
    x, y = w - mw - 60, h - mh - 40
    if y < 40:
        mh = h - 80; m = m.crop((0, 0, mw, mh)); y = 40
    sh = Image.new('RGBA', (w, h), (0, 0, 0, 0))
    ImageDraw.Draw(sh).rounded_rectangle((x - 6, y + 10, x + mw + 6, y + mh + 22), 40, fill=(0, 0, 0, 190))
    d = Image.alpha_composite(d, sh.filter(ImageFilter.GaussianBlur(22)))
    frame = Image.new('RGBA', (mw + 16, mh + 16), (0, 0, 0, 0))
    ImageDraw.Draw(frame).rounded_rectangle((0, 0, mw + 15, mh + 15), 44, fill=(28, 32, 36, 255), outline=(120, 130, 140, 255), width=2)
    d.alpha_composite(frame, (x - 8, y - 8))
    mask = Image.new('L', (mw, mh), 0); ImageDraw.Draw(mask).rounded_rectangle((0, 0, mw - 1, mh - 1), 36, fill=255)
    d.paste(m, (x, y), mask)
    d.convert('RGB').save(f'{OUT}/site-{l}.png', optimize=True)
