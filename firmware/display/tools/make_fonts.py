#!/usr/bin/env python3
"""Turns Barlow Semi Condensed into the bitmaps the display draws text with.

    pip install pillow && python3 tools/make_fonts.py     (from firmware/display)

Writes main/app/ui/fonts.c, which is committed, so a build does not need this.
Each pixel is 4 bits of how much of it the letter covers, two to a byte, and a
glyph's rows start on a byte.
"""
import os

from PIL import Image, ImageDraw, ImageFont

HERE = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(HERE, '..', 'main', 'app', 'ui', 'fonts.c')
DIGITS = '0123456789'
TEXT = ''.join(chr(c) for c in range(32, 127))
DASH = '\N{EN DASH}'  # drawn where '-' is, in the number fonts

# name, file, pixels to the em, characters, digits all one width
FONTS = [
    ('fb_font_huge', 'SemiBold', 136, DIGITS + '-', False),
    ('fb_font_large', 'SemiBold', 88, DIGITS + '-', False),
    ('fb_font_medium', 'SemiBold', 72, DIGITS + '.', False),
    ('fb_font_number', 'SemiBold', 32, DIGITS + '.,-', True),
    ('fb_font_text', 'Medium', 19, TEXT, False),
]


def main():
    out = ['// Made by tools/make_fonts.py from Barlow Semi Condensed. Do not edit.',
           '// Copyright 2017 The Barlow Project Authors, SIL Open Font License 1.1:',
           '// tools/fonts/OFL.txt.', '#include "fonts.h"', '']
    for name, weight, size, chars, even in FONTS:
        font = ImageFont.truetype(os.path.join(HERE, 'fonts', f'BarlowSemiCondensed-{weight}.ttf'), size)
        widest = max(round(font.getlength(d)) for d in DIGITS)
        data, glyphs = [], []
        for ch in sorted(chars):
            drawn = DASH if ch == '-' and chars is not TEXT else ch
            left, top, right, bottom = font.getbbox(drawn, anchor='ls')
            advance = round(font.getlength(drawn))
            if even and ch in DIGITS:
                left_pad, advance = (widest - advance) // 2, widest
            else:
                left_pad = 0
            w, h = right - left, bottom - top
            glyphs.append((ch, len(data), w, h, left + left_pad, top, advance))
            if w <= 0 or h <= 0:
                continue
            image = Image.new('L', (w, h), 0)
            ImageDraw.Draw(image).text((-left, -top), drawn, font=font, fill=255, anchor='ls')
            for y in range(h):
                row = [(image.getpixel((x, y)) + 8) // 17 for x in range(w)] + [0] * (w % 2)
                data += [row[i] << 4 | row[i + 1] for i in range(0, len(row), 2)]
        out.append(f'static const uint8_t {name}_pixels[] = {{')
        out += ['    ' + ' '.join(f'0x{b:02x},' for b in data[i:i + 16]) for i in range(0, len(data), 16)]
        out += ['};', '', f'static const fb_glyph_t {name}_glyphs[] = {{']
        for ch, at, w, h, left, top, advance in glyphs:
            shown = {"'": "\\'", '\\': '\\\\'}.get(ch, ch)
            out.append(f"    {{'{shown}', {at}, {max(w, 0)}, {max(h, 0)}, {left}, {top}, {advance}}},")
        cap = -font.getbbox('0', anchor='ls')[1]
        out += ['};', '', f'const fb_font_t {name} = {{{name}_pixels, {name}_glyphs, {len(glyphs)}, {cap}}};', '']
        print(f'{name}: {len(data)} bytes, digits {cap} px high')
    with open(OUT, 'w') as f:
        f.write('\n'.join(out))


if __name__ == '__main__':
    main()
