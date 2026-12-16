#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 124 com PIL.

Cena: laboratório escuro índigo, vidro, neon azul — expressão gigante,
plano cartesiano com a reta (raiz rosa, intercepto lima), sliders
a/b e a equação desmontada passo a passo. No GIF a inclinação muda
e a reta gira em torno do intercepto. Números reais da demo.
"""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 1280, 800
FUNDO = (7, 8, 31)
VIDRO = (20, 22, 56)
BORDA = (70, 76, 150)
TEXTO = (238, 242, 255)
SUAVE = (165, 180, 252)
AZUL = (56, 189, 248)
INDIGO = (129, 140, 248)
ROSA = (244, 114, 182)
LIMA = (163, 230, 53)


def fonte(tamanho, negrito=False):
    nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    caminho = "/usr/share/fonts/truetype/dejavu/" + nome
    if os.path.exists(caminho):
        return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def fmt(n):
    texto = f"{n:.2f}".rstrip("0").rstrip(".")
    return texto.replace(".", ",")


def expressao(a, b):
    if a == 0:
        return f"f(x) = {fmt(b)}"
    termo = "x" if a == 1 else "-x" if a == -1 else fmt(a) + "x"
    if b > 0:
        termo += " + " + fmt(b)
    elif b < 0:
        termo += " - " + fmt(-b)
    return "f(x) = " + termo


def cena(a=2.5, b=6.0):
    img = Image.new("RGB", (L, A), FUNDO)
    dr = ImageDraw.Draw(img, "RGBA")
    dr.ellipse([780, -340, 1440, 300], fill=(49, 46, 129, 120))
    dr.ellipse([-280, 500, 420, 980], fill=(30, 27, 75, 110))
    dr.rounded_rectangle([48, 40, 118, 110], 18, fill=(79, 70, 229))
    dr.text((57, 60), "124", font=fonte(26, True), fill=(255, 255, 255))
    dr.text((136, 44), "Álgebra Amigável", font=fonte(38, True), fill=TEXTO)
    dr.text((138, 90), "Equações e funções sem trauma", font=fonte(20), fill=SUAVE)
    for i, rotulo in enumerate(["Laboratório", "API demo", "Saúde"]):
        x = 884 + i * 124
        dr.rounded_rectangle([x, 52, x + 112, 94], 21,
                             fill=AZUL if i == 0 else VIDRO, outline=BORDA)
        dr.text((x + 10, 64), rotulo, font=fonte(14, i == 0),
                fill=(13, 16, 48) if i == 0 else SUAVE)

    # cartão do gráfico herói
    dr.rounded_rectangle([48, 140, 744, 712], 24, fill=VIDRO, outline=BORDA, width=2)
    dr.text((84, 162), expressao(a, b), font=fonte(54, True), fill=AZUL)
    dr.text((86, 232), "o táxi: R$ 6 de bandeirada + R$ 2,50 por km",
            font=fonte(19), fill=SUAVE)
    caixa = (84, 272, 708, 636)
    dr.rounded_rectangle(caixa, 18, fill=(8, 9, 36), outline=BORDA)
    x_min, x_max, y_min, y_max = -8, 8, -12, 16

    def x_de(x):
        return caixa[0] + 14 + (x - x_min) / (x_max - x_min) * (caixa[2] - caixa[0] - 28)

    def y_de(y):
        return caixa[1] + 14 + (y_max - y) / (y_max - y_min) * (caixa[3] - caixa[1] - 28)

    for gx in range(x_min, x_max + 1):
        cor = (99, 102, 241) if gx == 0 else (35, 38, 90)
        dr.line([(x_de(gx), caixa[1] + 10), (x_de(gx), caixa[3] - 10)], fill=cor,
                width=2 if gx == 0 else 1)
        if gx != 0 and gx % 2 == 0:
            dr.text((x_de(gx) - 8, y_de(0) + 8), str(gx), font=fonte(14), fill=SUAVE)
    for gy in range(y_min, y_max + 1, 2):
        cor = (99, 102, 241) if gy == 0 else (35, 38, 90)
        dr.line([(caixa[0] + 10, y_de(gy)), (caixa[2] - 10, y_de(gy))], fill=cor,
                width=2 if gy == 0 else 1)
        if gy != 0 and gy % 4 == 0:
            dr.text((x_de(0) - 34, y_de(gy) - 9), str(gy), font=fonte(14), fill=SUAVE)
    pontos = []
    x = x_min
    while x <= x_max:
        y = a * x + b
        if y_min - 1 <= y <= y_max + 1:
            pontos.append((x_de(x), y_de(max(y_min, min(y_max, y)))))
        x += 0.25
    if len(pontos) > 1:
        dr.line(pontos, fill=AZUL, width=6, joint="curve")
    # intercepto e raiz
    dr.ellipse([x_de(0) - 9, y_de(b) - 9, x_de(0) + 9, y_de(b) + 9],
               fill=LIMA, outline=(13, 16, 48), width=2)
    dr.text((x_de(0) + 16, y_de(b) - 26), f"b = {fmt(b)}", font=fonte(18, True), fill=LIMA)
    if a != 0:
        raiz = -b / a
        if x_min <= raiz <= x_max:
            dr.ellipse([x_de(raiz) - 9, y_de(0) - 9, x_de(raiz) + 9, y_de(0) + 9],
                       fill=ROSA, outline=(13, 16, 48), width=2)
            dr.text((x_de(raiz) + 16, y_de(0) - 30), f"raiz {fmt(raiz)}",
                    font=fonte(18, True), fill=ROSA)
    # tabela
    for i, x in enumerate(range(-3, 4)):
        cx = 84 + i * 90
        dr.rounded_rectangle([cx, 652, cx + 80, 692], 12,
                             fill=(20, 34, 74), outline=BORDA)
        dr.text((cx + 12, 656), f"x={x}", font=fonte(14), fill=SUAVE)
        dr.text((cx + 12, 672), fmt(a * x + b), font=fonte(17, True), fill=AZUL)

    # controles + equação passo a passo
    dr.rounded_rectangle([772, 140, 1232, 712], 24, fill=VIDRO, outline=BORDA, width=2)
    for i, (rotulo, valor, fracao) in enumerate([
            ("a · inclinação", fmt(a), (a + 5) / 10),
            ("b · ponto de partida", fmt(b), (b + 10) / 20)]):
        y = 172 + i * 88
        dr.text((804, y), rotulo, font=fonte(18), fill=SUAVE)
        dr.text((1150, y - 6), valor, font=fonte(28, True), fill=TEXTO)
        dr.rounded_rectangle([804, y + 38, 1200, y + 48], 5, fill=(30, 34, 84))
        fim = 804 + int(396 * fracao)
        dr.rounded_rectangle([804, y + 38, max(fim, 814), y + 48], 5, fill=AZUL)
        dr.ellipse([fim - 11, y + 32, fim + 11, y + 54], fill=TEXTO, outline=AZUL, width=3)
    metricas = [("RAIZ", fmt(-b / a) if a else "—"),
                ("CRUZA O EIXO Y", fmt(b)),
                ("TIPO", "crescente" if a > 0 else "decrescente" if a < 0 else "constante")]
    for i, (rotulo, valor) in enumerate(metricas):
        x = 804 + i * 136
        dr.rounded_rectangle([x, 356, x + 124, 440], 16, fill=(12, 14, 44), outline=BORDA)
        dr.text((x + 14, 368), rotulo, font=fonte(12, True), fill=SUAVE)
        dr.text((x + 14, 390), valor, font=fonte(24 if len(valor) < 8 else 17, True), fill=TEXTO)
    dr.text((804, 468), "Equação passo a passo", font=fonte(24, True), fill=TEXTO)
    passos = ["3x + 5 = x + 17", "2x + 5 = 17", "2x = 12", "x = 12 ÷ 2", "x = 6  ✓"]
    for i, passo in enumerate(passos):
        y = 506 + i * 42
        final = i == len(passos) - 1
        dr.rounded_rectangle([804, y, 1200, y + 34], 10,
                             fill=(30, 46, 20) if final else (12, 14, 44),
                             outline=LIMA if final else (44, 48, 110))
        dr.text((822, y + 5), passo, font=fonte(19, final),
                fill=LIMA if final else TEXTO)
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(2.5, 6).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(a, 6) for a in (-2.0, -1.0, -0.5, 0.0, 0.5, 1.0, 1.5, 2.0, 2.5, 2.5)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=520, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
