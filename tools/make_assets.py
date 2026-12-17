#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: light-cyan/ice dark glass dashboard, add-entry sliders
on the left, KPI cards and an ice-crystal timeline on the right.
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = (165, 243, 252)
ACCENT2 = (103, 232, 249)
PINK = (240, 171, 252)
DAYS = [("12-08", 3.75, False), ("12-09", 3.00, False), ("12-10", 2.00, True),
        ("12-11", 4.00, False), ("12-12", 4.75, False), ("12-14", 2.50, True),
        ("12-16", 4.75, False), ("12-17", 4.25, False)]


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else \
        "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (4, 20, 29))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(4 + int(8 * y / H), 20 + int(22 * y / H), 29 + int(28 * y / H)))
    d.ellipse([-180, -240, 430, 300], fill=ACCENT2 + (48,))
    d.ellipse([830, 430, 1370, 910], fill=(14, 116, 144, 55))
    # top bar + language pills
    d.rounded_rectangle([48, 34, 640, 90], 28, fill=(207, 250, 254, 20), outline=ACCENT + (90,))
    d.text((72, 48), "ARA 1192 · Healthy Relationships Journal", font=font(24, True), fill=(236, 254, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 34, x + 60, 90], 28, fill=ACCENT if i == 0 else (207, 250, 254, 22))
        d.text((x + 16, 50), lab, font=font(20, True), fill=(8, 51, 68) if i == 0 else (207, 250, 254))
    d.text((52, 112), "Connection · calm · gratitude · conflict", font=font(30, True), fill=(240, 253, 255))
    # left: add-entry form with sliders
    d.rounded_rectangle([48, 172, 452, 700], 32, fill=(207, 250, 254, 16), outline=ACCENT + (70,), width=2)
    d.text((80, 196), "ADD TODAY'S ENTRY", font=font(20, True), fill=ACCENT)
    sliders = [("Connection", 4), ("Calm", 4), ("Gratitude", 5), ("Conflict", 2)]
    for i, (lab, v) in enumerate(sliders):
        y = 258 + i * 96
        d.text((80, y), lab, font=font(22, True), fill=(236, 254, 255))
        d.rounded_rectangle([80, y + 38, 356, y + 50], 6, fill=(207, 250, 254, 40))
        w = (v - 1) / 4 * 276 * (0.85 + 0.15 * t)
        d.rounded_rectangle([80, y + 38, 80 + max(14, w), y + 50], 6, fill=ACCENT2)
        cx = 80 + w
        d.ellipse([cx - 13, y + 31, cx + 13, y + 57], fill=(236, 254, 255), outline=ACCENT2, width=3)
        d.rounded_rectangle([376, y + 24, 420, y + 68], 12, fill=ACCENT)
        d.text((390, y + 32), str(v), font=font(24, True), fill=(8, 51, 68))
    d.rounded_rectangle([80, 638, 300, 684], 23, fill=ACCENT)
    d.text((112, 648), "Add entry", font=font(22, True), fill=(8, 51, 68))
    # right: KPI cards
    cards = [("AVG WELLBEING", "3.65"), ("STREAK", "10 days"), ("TREND", "+0.30 rising")]
    for i, (lab, val) in enumerate(cards):
        x = 484 + i * 226
        d.rounded_rectangle([x, 172, x + 210, 282], 26, fill=(207, 250, 254, 18), outline=ACCENT + (60,))
        d.text((x + 22, 192), lab, font=font(16, True), fill=ACCENT)
        d.text((x + 22, 222), val, font=font(34, True), fill=(255, 255, 255))
    # right: ice timeline
    d.rounded_rectangle([484, 306, 1152, 700], 32, fill=(207, 250, 254, 14), outline=ACCENT + (60,), width=2)
    d.text((516, 326), "ICE TIMELINE", font=font(20, True), fill=ACCENT)
    x0, x1, ybase = 540, 1100, 560
    d.line([(x0, ybase), (x1, ybase)], fill=(21, 94, 117), width=6)
    pts = []
    for i, (date, score, att) in enumerate(DAYS):
        x = x0 + i * (x1 - x0) / (len(DAYS) - 1)
        y = ybase - (score - 1) / 4 * 150 - 6 * math.sin(t * 6 + i)
        pts.append((x, y))
    d.line(pts, fill=ACCENT2, width=5, joint="curve")
    for (x, y), (date, score, att) in zip(pts, DAYS):
        col = PINK if att else ACCENT
        r = 13
        d.polygon([(x, y - r), (x + r, y), (x, y + r), (x - r, y)], fill=col, outline=(236, 254, 255))
        d.text((x - 24, y - 44), f"{score:.2f}", font=font(17, True), fill=(255, 255, 255))
        d.text((x - 24, ybase + 22), date, font=font(16), fill=(125, 211, 252))
    d.text((516, 646), "pink = attention day · self-reflection, not therapy", font=font(18), fill=(245, 208, 254))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
