#!/usr/bin/env python3
"""Regenerate the Schnorarr GitHub social card (Pillow)."""
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

root = Path(__file__).resolve().parents[1]
output = root / ".github" / "social-preview.png"
try:
    title = ImageFont.truetype("DejaVuSans-Bold.ttf", 94)
    body = ImageFont.truetype("DejaVuSans.ttf", 36)
    small = ImageFont.truetype("DejaVuSans-Bold.ttf", 28)
except OSError as exc:
    raise SystemExit("Install DejaVu Sans before rendering the social preview.") from exc

canvas = Image.new("RGB", (1280, 640), "#0b292c")
draw = ImageDraw.Draw(canvas)
for y in range(20, 640, 32):
    for x in range(20, 1280, 32):
        draw.ellipse((x, y, x + 2, y + 2), fill="#26353c")
draw.rounded_rectangle((76, 80, 1204, 560), radius=38, fill="#113b3a",
                     outline="#925a32", width=2)
draw.rounded_rectangle((124, 167, 146, 385), radius=11, fill="#f3bd63")
draw.text((186, 168), "Schnorarr", font=title, fill="#fff2d6")
draw.text((191, 294), "Sync media libraries and preview changes before sending.", font=body, fill="#e2dfd2")
draw.text((191, 357), "Check storage  →  Compare files  →  Transfer by rsync", font=small, fill="#f3bd63")
output.parent.mkdir(parents=True, exist_ok=True)
canvas.save(output, optimize=True)
