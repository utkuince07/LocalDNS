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
    # telefon görünümü masaüstü görüntüsünün sağına, ayrı bir koyu alana konur (demoyu kapatmaz)
    d = Image.open(f'{W}/site-d-{l}.png').convert('RGBA'); m = Image.open(f'{W}/site-m-{l}.png').convert('RGB')
    w, h = d.size
    mw = 340; mh = int(m.height * mw / m.width); m = m.resize((mw, mh), Image.LANCZOS)
    pad = 60; cw = w + mw + pad * 2
    c = Image.new('RGBA', (cw, h), (16, 44, 122, 255))
    glow = Image.new('RGBA', (cw, h), (0, 0, 0, 0))
    ImageDraw.Draw(glow).ellipse((w - 100, h // 2 - 350, cw + 200, h // 2 + 350), fill=(63, 122, 246, 120))
    c = Image.alpha_composite(c, glow.filter(ImageFilter.GaussianBlur(120)))
    c.alpha_composite(d, (0, 0))
    if mh > h - 80:
        mh = h - 80; m = m.crop((0, 0, mw, mh))
    x, y = w + pad, (h - mh) // 2
    sh = Image.new('RGBA', (cw, h), (0, 0, 0, 0))
    ImageDraw.Draw(sh).rounded_rectangle((x - 6, y + 10, x + mw + 6, y + mh + 22), 44, fill=(0, 0, 0, 200))
    c = Image.alpha_composite(c, sh.filter(ImageFilter.GaussianBlur(24)))
    frame = Image.new('RGBA', (mw + 16, mh + 16), (0, 0, 0, 0))
    ImageDraw.Draw(frame).rounded_rectangle((0, 0, mw + 15, mh + 15), 48, fill=(28, 32, 40, 255), outline=(110, 125, 150, 255), width=2)
    c.alpha_composite(frame, (x - 8, y - 8))
    mask = Image.new('L', (mw, mh), 0); ImageDraw.Draw(mask).rounded_rectangle((0, 0, mw - 1, mh - 1), 40, fill=255)
    c.paste(m, (x, y), mask)
    c.convert('RGB').save(f'{OUT}/site-{l}.png', optimize=True)

# README kapağı: köşeleri yuvarlatılır (GitHub'ın açık ve koyu temasında da temiz durur)
for l in ['tr', 'en']:
    k = Image.open(f'{W}/banner-{l}.png').convert('RGBA')
    mask = Image.new('L', k.size, 0); ImageDraw.Draw(mask).rounded_rectangle((0, 0, k.width - 1, k.height - 1), 36, fill=255)
    k.putalpha(mask); k.save(f'{OUT}/banner-{l}.png', optimize=True)
