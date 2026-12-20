# desktop/icons/icon.ico: icon-1024.png'den çok boyutlu .ico üretir.
from PIL import Image
import os
R = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..')
im = Image.open(os.path.join(R, 'packaging/icon/icon-1024.png')).convert('RGBA')
im.save(os.path.join(R, 'desktop/icons/icon.ico'), sizes=[(16, 16), (24, 24), (32, 32), (48, 48), (64, 64), (128, 128), (256, 256)])
