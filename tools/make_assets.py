#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 776 (acampamento de tendas)."""
import math
import os
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(RAIZ, "assets")


def fonte(tamanho, bold=False):
    nome = "DejaVuSerif-Bold.ttf" if bold else "DejaVuSerif.ttf"
    for base in ("/usr/share/fonts/truetype/dejavu/", ""):
        try:
            return ImageFont.truetype(base + nome, tamanho)
        except OSError:
            continue
    return ImageFont.load_default()


def tenda(d, x, base, largura, altura, cor):
    d.polygon([(x, base), (x + largura // 2, base - altura), (x + largura, base)], fill=cor)
    d.polygon([(x + largura // 2 - 26, base), (x + largura // 2, base - altura // 2),
               (x + largura // 2 + 26, base)], fill=(43, 33, 24))
    d.line([x + largura // 2, base - altura, x + largura // 2, base - altura - 34],
           fill=(95, 60, 31), width=4)
    d.polygon([(x + largura // 2, base - altura - 34), (x + largura // 2 + 40, base - altura - 22),
               (x + largura // 2, base - altura - 10)], fill=(201, 42, 42))


def cena(fase=0):
    img = Image.new("RGB", (1200, 750), (43, 58, 103))
    d = ImageDraw.Draw(img)
    bandas = [(43, 58, 103), (90, 62, 120), (150, 80, 110), (220, 120, 90), (247, 178, 103)]
    for i, cor in enumerate(bandas):
        d.rectangle([0, i * 110, 1200, (i + 1) * 110 + 2], fill=cor)
    d.rectangle([0, 560, 1200, 750], fill=(46, 71, 38))
    for i in range(46):
        x, y = (i * 173) % 1180 + 8, 16 + (i * 37) % 190
        d.ellipse([x, y, x + 4, y + 4], fill=(255, 243, 214))
    d.ellipse([1010, 52, 1084, 126], fill=(255, 232, 163))
    # varal de luzinhas
    cores = [(255, 209, 102), (255, 143, 163), (140, 233, 154), (116, 192, 252)]
    for i in range(17):
        x = 40 + i * 68
        y = 150 + int(math.sin(i / 16 * math.pi) * 44)
        d.ellipse([x, y, x + 14, y + 14], fill=cores[(i + fase) % 4])
    # placa de madeira
    d.rounded_rectangle([48, 48, 640, 168], 12, fill=(138, 90, 51), outline=(95, 60, 31), width=6)
    d.text((76, 66), "ARA 776 · Ambientes Efêmeros", font=fonte(36, True), fill=(253, 243, 224))
    d.text((76, 116), "cada PR levanta sua tenda — e desmonta no prazo", font=fonte(21), fill=(255, 217, 160))
    tenda(d, 70, 660, 250, 190, (232, 89, 12))
    tenda(d, 350, 672, 210, 150, (25, 113, 194))
    tenda(d, 790, 664, 230, 170, (47, 158, 68))
    tenda(d, 1010, 676, 170, 124, (240, 140, 0))
    # fogueira com chama animada pela fase
    cx, cy = 660, 676
    altura = 62 + (fase % 3) * 12
    d.polygon([(cx - 44, cy), (cx, cy - altura), (cx + 44, cy)], fill=(244, 132, 28))
    d.polygon([(cx - 24, cy), (cx, cy - altura * 2 // 3), (cx + 24, cy)], fill=(255, 209, 102))
    d.rounded_rectangle([cx - 58, cy, cx + 58, cy + 16], 8, fill=(95, 60, 31))
    d.text((48, 700), "8 tendas · 2 órfãs · higiene 32/100 — desmontar os órfãos hoje",
           font=fonte(24, True), fill=(255, 232, 163))
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    cena(1).save(os.path.join(ASSETS, "print.png"))
    frames = [cena(i).resize((800, 500)) for i in range(12)]
    frames[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=160, loop=0)
    print("print.png e demo.gif gerados em assets/")


if __name__ == "__main__":
    main()
