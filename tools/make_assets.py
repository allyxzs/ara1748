#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, deterministic): river bend course."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#22d3ee"; TITLE = "Kayak and Canoe Notebook"; SUB = "River class, current and wind — honestly scored."; N = "1748"
def rgb(h): return tuple(int(h[i:i+2], 16) for i in (1, 3, 5))
A = rgb(ACCENT); BG = (4, 20, 26); CARD = (8, 47, 62); TXT = (236, 254, 255); MUT = (159, 216, 232)
def font(s, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, s) if os.path.exists(p) else ImageFont.load_default()
def base(d, W, H):
    for i in range(28):
        d.ellipse([W-420+i*6, -260+i*4, W+80-i*2, 240-i*2], fill=A+(7,))
    d.rounded_rectangle([48, 44, W-48, H-44], 32, fill=CARD+(235,), outline=A+(120,), width=2)
    d.text((88, 80), f"ARA {N}", font=font(26, True), fill=A)
    d.text((88, 118), TITLE, font=font(44, True), fill=TXT)
    d.text((88, 182), SUB, font=font(24), fill=MUT)
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = W-330+i*78; d.rounded_rectangle([x, 78, x+62, 118], 20, fill=A+(255,) if i == 0 else CARD+(255,))
        d.text((x+16, 87), lab, font=font(20, True), fill=BG if i == 0 else TXT)
def metrics(d, W, items):
    for i, (lab, val) in enumerate(items):
        x = 88+i*348; d.rounded_rectangle([x, 612, x+316, 690], 20, fill=BG+(255,), outline=A+(90,))
        d.text((x+22, 626), lab, font=font(19), fill=MUT); d.text((x+22, 650), val, font=font(32, True), fill=TXT)
def frame(t=1.0):
    W, H = 1200, 750; im = Image.new("RGB", (W, H), BG); d = ImageDraw.Draw(im, "RGBA")
    base(d, W, H)
    pts = [(120+ i*14, 500-190*math.sin(i/46*math.pi*1.35)) for i in range(68)]
    d.line(pts, fill=(22,78,99,255), width=64, joint="curve")
    d.line(pts, fill=A+(255,), width=5, joint="curve")
    for i in range(9):
        x, y = pts[6+i*7]
        d.arc([x-24,y-8,x+24,y+26], 180, 360, fill=TXT+(220,), width=4)
    idx = min(67, int(67*t)); x, y = pts[idx]
    d.ellipse([x-46,y-13,x+46,y+13], fill=A+(255,), outline=TXT+(255,), width=3)
    d.ellipse([x-11,y-11,x+11,y+11], fill=BG+(255,))
    d.line([x-30,y-34,x+30,y+34], fill=TXT+(255,), width=5)
    d.ellipse([pts[0][0]-11,pts[0][1]-11,pts[0][0]+11,pts[0][1]+11], fill=A+(255,))
    d.text((pts[0][0]-28, pts[0][1]+24), "put-in", font=font(20, True), fill=MUT)
    d.ellipse([pts[-1][0]-11,pts[-1][1]-11,pts[-1][0]+11,pts[-1][1]+11], fill=TXT+(255,))
    d.text((pts[-1][0]-42, pts[-1][1]-52), "take-out", font=font(20, True), fill=MUT)
    d.text((520, 268), "class 3", font=font(30, True), fill=A)
    metrics(d, W, [("Trip time","2:10"),("Speed","8.3 km/h"),("Safety","72/100")])
    return im

if __name__ == "__main__":
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(0.08+0.92*i/13) for i in range(14)] + [frame(1.0)]*4
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True, append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
