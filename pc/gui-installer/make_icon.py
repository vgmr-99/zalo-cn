# -*- coding: utf-8 -*-
"""生成「Zalo一键汉化」多尺寸 ico。

构图（上下双色）：
- 外形沿用 Zalo 原生蓝色圆角方块 + 渐变 / 阴影层次
- 上半：白底 + 从 Zalo.exe 原生图标抠出的蓝色 "Zalo" 字标
- 下半：Zalo 蓝底 + 白色「汉化」两字（微软雅黑粗体）

原生图标由 extract_zalo_icon.py 从本机 Zalo.exe 的 PE 资源提取。
各尺寸由 1024 超采样底图单独 LANCZOS 缩放，PNG 压缩写入 ICO。

用法：python make_icon.py
产物：zalo-hanhua.ico、icon-preview.png、icon-sizes-preview.png
"""
import io
import os
import struct
import subprocess
import sys

from PIL import Image, ImageChops, ImageDraw, ImageFilter, ImageFont

HERE = os.path.dirname(os.path.abspath(__file__))
NATIVE = os.path.join(HERE, "zalo-native-preview.png")
OUT = os.path.join(HERE, "zalo-hanhua.ico")
PREVIEW = os.path.join(HERE, "icon-preview.png")
SIZES_PREVIEW = os.path.join(HERE, "icon-sizes-preview.png")
FONT = r"C:\Windows\Fonts\msyhbd.ttc"
B = 1024
SPLIT = 500  # 上下分界


def ensure_native():
    if not os.path.exists(NATIVE):
        subprocess.check_call(
            [sys.executable, os.path.join(HERE, "extract_zalo_icon.py")]
        )


def native_wordmark():
    """从原生图标里抠出蓝色 Zalo 字标，白底变透明。"""
    src = Image.open(NATIVE).convert("RGBA")
    # 限定在白色对话气泡内部，避开外圈蓝色背景
    crop = src.crop((58, 52, 246, 162))
    out = Image.new("RGBA", crop.size, (0, 0, 0, 0))
    sp, op = crop.load(), out.load()
    for y in range(crop.height):
        for x in range(crop.width):
            r, g, b, _a = sp[x, y]
            # 蓝度：白色=0，蓝色字≈255；抗锯齿浅蓝取中间值
            alpha = max(0, min(255, (b - r - 34) * 2))
            if alpha > 0:
                op[x, y] = (r, g, b, alpha)
    return out


def build_base():
    im = Image.new("RGBA", (B, B), (0, 0, 0, 0))

    # 阴影层
    sh = Image.new("RGBA", (B, B), (0, 0, 0, 0))
    ImageDraw.Draw(sh).rounded_rectangle(
        (50, 38, 974, 968), radius=198, fill=(0, 60, 130, 88)
    )
    im = Image.alpha_composite(im, sh.filter(ImageFilter.GaussianBlur(26)))

    # 整体圆角 mask
    round_mask = Image.new("L", (B, B), 0)
    ImageDraw.Draw(round_mask).rounded_rectangle(
        (48, 32, 976, 956), radius=190, fill=255
    )

    # 蓝色渐变下半底
    grad = Image.new("RGBA", (B, B), (0, 0, 0, 0))
    gd = ImageDraw.Draw(grad)
    top, bottom = (26, 150, 240), (0, 104, 214)
    for y in range(32, 956):
        t = (y - 32) / float(956 - 32)
        c = tuple(int(top[i] + (bottom[i] - top[i]) * t) for i in range(3)) + (255,)
        gd.line((48, y, 976, y), fill=c)
    im = Image.alpha_composite(
        im, Image.composite(grad, Image.new("RGBA", (B, B), (0, 0, 0, 0)), round_mask)
    )

    # 上半白底：整体圆角 mask 与上半矩形求交
    upper = Image.new("L", (B, B), 0)
    ImageDraw.Draw(upper).rectangle((0, 0, B, SPLIT), fill=255)
    upper_mask = ImageChops.multiply(round_mask, upper)
    white = Image.new("RGBA", (B, B), (255, 255, 255, 255))
    im = Image.alpha_composite(
        im, Image.composite(white, Image.new("RGBA", (B, B), (0, 0, 0, 0)), upper_mask)
    )

    # 分界处一道柔和亮线，让上下两块衔接更干净
    d = ImageDraw.Draw(im)
    d.line((48, SPLIT, 976, SPLIT), fill=(255, 255, 255, 90), width=4)

    # 上半：原生 Zalo 蓝字标
    mark = native_wordmark()
    target_w = 590
    mark = mark.resize(
        (target_w, int(mark.height * target_w / mark.width)), Image.LANCZOS
    )
    mx = (B - mark.width) // 2
    my = 100 + (SPLIT - 130 - mark.height) // 2
    im = Image.alpha_composite(im, Image.new("RGBA", (B, B), (0, 0, 0, 0)))
    im.paste(mark, (mx, my), mark)

    # 下半：白色「汉化」
    d = ImageDraw.Draw(im)
    font = ImageFont.truetype(FONT, 236)
    text = "汉化"
    bb = d.textbbox((0, 0), text, font=font)
    tw, th = bb[2] - bb[0], bb[3] - bb[1]
    x = (B - tw) / 2 - bb[0]
    y = SPLIT + (956 - SPLIT - th) / 2 - bb[1] + 6
    d.text((x, y), text, font=font, fill=(255, 255, 255, 255))
    return im


def write_ico(im, sizes):
    imgs = []
    for s in sizes:
        r = im.resize((s, s), Image.LANCZOS)
        buf = io.BytesIO()
        r.save(buf, format="PNG")
        imgs.append((s, buf.getvalue(), r))
    hdr = struct.pack("<HHH", 0, 1, len(imgs))
    off = 6 + 16 * len(imgs)
    for s, b, _r in imgs:
        v = 0 if s == 256 else s
        hdr += struct.pack("<BBBBHHII", v, v, 0, 0, 1, 32, len(b), off)
        off += len(b)
    with open(OUT, "wb") as f:
        f.write(hdr + b"".join(b for _s, b, _r in imgs))
    return imgs


def write_size_sheet(imgs):
    """把各尺寸按真实像素排成一张对照图，方便确认小尺寸可辨识度。"""
    pad, label_h = 34, 26
    w = sum(_s for _s, _b, _r in imgs) + pad * (len(imgs) + 1)
    h = 256 + label_h + pad * 2
    sheet = Image.new("RGB", (w, h), (243, 247, 245))
    d = ImageDraw.Draw(sheet)
    font = ImageFont.truetype(FONT, 17)
    x = pad
    for s, _b, r in imgs:
        y = pad + (256 - s) // 2
        sheet.paste(r, (x, y), r)
        label = "%d px" % s
        bb = d.textbbox((0, 0), label, font=font)
        d.text((x + (s - (bb[2] - bb[0])) / 2, pad + 256 + 4), label,
               font=font, fill=(70, 90, 82))
        x += s + pad
    sheet.save(SIZES_PREVIEW)


if __name__ == "__main__":
    ensure_native()
    base = build_base()
    sizes = [16, 24, 32, 48, 64, 128, 256]
    imgs = write_ico(base, sizes)
    base.resize((256, 256), Image.LANCZOS).save(PREVIEW)
    write_size_sheet(imgs)
    print("ico:", OUT, os.path.getsize(OUT), "bytes; sizes:", sizes)
    print("preview:", PREVIEW, "/", SIZES_PREVIEW)
