#!/usr/bin/env python3
"""Make every icon file from art/app-icon/pf-icon-master.png (needs Pillow and Go).

With --cut PICTURE it first makes the master: the tile without the dark ground
of the 2048x2048 picture that it was drawn on.
"""
import argparse
from pathlib import Path
import subprocess

from PIL import Image, ImageChops, ImageDraw, ImageFilter

ROOT = Path(__file__).resolve().parent.parent
ART = ROOT/'art/app-icon'
RES = ROOT/'hosts/android/app/src/main/res'
DENSITIES = (('mdpi', 1), ('hdpi', 1.5), ('xhdpi', 2), ('xxhdpi', 3), ('xxxhdpi', 4))


def cut(picture):
    """The tile spans 342..1705 of the picture both ways. Its corners are
    superellipses, measured along the outline."""
    first, last, radius, power, over = 342, 1705, 279, 2.09, 4
    size = last-first
    quarter = []
    for i in range(radius*over+1):
        x = i/over
        quarter.append((x, radius-radius*(1-(1-x/radius)**power)**(1/power)))
    corner = quarter+[(size-x, y) for x, y in reversed(quarter)]
    outline = corner+[(x, size-y) for x, y in reversed(corner)]
    mask = Image.new('L', (size*over,)*2)
    ImageDraw.Draw(mask).polygon([(x*over, y*over) for x, y in outline], fill=255)
    tile = Image.open(picture).convert('RGB').crop((first, first, last, last)).convert('RGBA')
    tile.putalpha(mask.resize((size, size), Image.BOX))
    scaled(tile, 1024).save(ART/'pf-icon-master.png')


def scaled(image, size):
    # premultiplied, so transparent pixels do not tint the edge
    return image.convert('RGBa').resize((size, size), Image.LANCZOS).convert('RGBA')


def export():
    master = Image.open(ART/'pf-icon-master.png').convert('RGBA')
    sizes = {size: scaled(master, size) for size in (16, 24, 32, 48, 64, 128, 256, 512)}
    for size, image in sizes.items():
        folder = ART/f'png/{size}'
        folder.mkdir(parents=True, exist_ok=True)
        image.save(folder/'pinballfantasies.png')
    small = [sizes[size] for size in (16, 24, 32, 48, 64, 128)]
    sizes[256].save(ART/'pf-icon.ico', append_images=small, sizes=[(i.width, i.width) for i in [*small, sizes[256]]])
    # macOS icons keep a margin around the tile: 824 of 1024.
    mac = Image.new('RGBA', (1024, 1024))
    mac.alpha_composite(scaled(master, 824), (100, 100))
    mac.save(ART/'pf-icon.icns', append_images=[scaled(mac, size) for size in (16, 32, 64, 128, 256, 512)])
    android(master)
    # Go's pinned resource compiler produces a deterministic AMD64 COFF object.
    subprocess.run([str(ROOT/'tools/go.sh'), 'run', 'github.com/akavel/rsrc@v0.10.2', '-arch', 'amd64',
                    '-ico', str(ART/'pf-icon.ico'), '-o', str(ROOT/'internal/platform/pficon_windows_amd64.syso')],
                   check=True, cwd=ROOT)


def android(master):
    """The plain tile for old launchers, and an adaptive icon whose background
    carries the tile's own shading out to the edge of the mask."""
    inner = master.crop((40, 40, 984, 984)).convert('RGB')
    corners = Image.new('RGB', (2, 2))
    for x in (0, 1):
        for y in (0, 1):
            corners.putpixel((x, y), inner.getpixel((60+x*820, 60+y*820)))
    background = corners.resize((432, 432), Image.BICUBIC)
    feather = Image.new('L', inner.size)
    ImageDraw.Draw(feather).rectangle((60, 60, 883, 883), fill=255)
    feather = feather.filter(ImageFilter.GaussianBlur(24))
    # Themed icons (API 33) take the bright drawing without the tile.
    red, green, blue = inner.split()
    bright = ImageChops.lighter(ImageChops.lighter(red, green), blue)
    drawing = Image.new('RGBA', inner.size, (255, 255, 255, 0))
    drawing.putalpha(ImageChops.multiply(bright.point(lambda v: max(0, min(255, (v-130)*6))), feather))
    inner.putalpha(feather)

    def layer(image):
        out = Image.new('RGBA', (432, 432))
        out.alpha_composite(scaled(image, 250), (91, 91))
        return out

    foreground, monochrome = layer(inner), layer(drawing)
    # Round fallback: what a round mask shows of the adaptive icon.
    whole = background.convert('RGBA')
    whole.alpha_composite(foreground)
    whole = whole.crop((72, 72, 360, 360))
    circle = Image.new('L', (288*4,)*2)
    ImageDraw.Draw(circle).ellipse((0, 0, 288*4-1, 288*4-1), fill=255)
    whole.putalpha(circle.resize((288, 288), Image.BOX))
    for name, scale in DENSITIES:
        folder = RES/f'mipmap-{name}'
        folder.mkdir(parents=True, exist_ok=True)
        scaled(master, int(48*scale)).save(folder/'ic_launcher.png')
        scaled(whole, int(48*scale)).save(folder/'ic_launcher_round.png')
        scaled(foreground, int(108*scale)).save(folder/'ic_launcher_foreground.png')
        scaled(monochrome, int(108*scale)).save(folder/'ic_launcher_monochrome.png')
        background.resize((int(108*scale),)*2, Image.LANCZOS).save(folder/'ic_launcher_background.png')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--cut', metavar='PICTURE', type=Path)
    args = parser.parse_args()
    if args.cut:
        cut(args.cut)
    export()
    print('Exported PF icons; run python3 tools/check_app_icons.py')
