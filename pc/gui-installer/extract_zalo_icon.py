# -*- coding: utf-8 -*-
"""从本机 Zalo.exe 的 PE 资源里抽出原生图标，组装成 ico。

不依赖第三方工具，直接解析 IMAGE_RESOURCE_DIRECTORY 三级树：
RT_GROUP_ICON(14) 给出每个尺寸的 id，RT_ICON(3) 给出 DIB 数据。

用法：python extract_zalo_icon.py [Zalo.exe 路径]
产物：zalo-native.ico、zalo-native-preview.png
"""
import os
import struct
import sys

from PIL import Image

HERE = os.path.dirname(os.path.abspath(__file__))
DEFAULT_EXE = r"C:\Users\PC\AppData\Local\Programs\Zalo\Zalo.exe"
RT_ICON, RT_GROUP_ICON = 3, 14


def parse(path):
    d = open(path, "rb").read()
    pe = struct.unpack_from("<I", d, 0x3C)[0]
    if d[pe:pe + 4] != b"PE\0\0":
        raise ValueError("不是有效的 PE 文件")
    coff = pe + 4
    _, nsec, _, _, _, optsize, _ = struct.unpack_from("<HHIIIHH", d, coff)
    opt = coff + 20
    magic = struct.unpack_from("<H", d, opt)[0]
    if magic == 0x20B:      # PE32+
        dd = opt + 112
    elif magic == 0x10B:    # PE32
        dd = opt + 96
    else:
        raise ValueError("未知 optional header magic: %x" % magic)
    res_rva, _res_size = struct.unpack_from("<II", d, dd + 2 * 8)  # DataDirectory[2]

    sec_off = opt + optsize
    sections = []
    for i in range(nsec):
        o = sec_off + i * 40
        _vsize, vaddr, rawsize, rawptr = struct.unpack_from("<IIII", d, o + 8)
        sections.append((vaddr, max(_vsize, rawsize), rawptr, rawsize))

    def rva2off(rva):
        for vaddr, span, rawptr, _rawsize in sections:
            if vaddr <= rva < vaddr + span:
                return rawptr + (rva - vaddr)
        raise ValueError("RVA 无法映射: %x" % rva)

    base = rva2off(res_rva)

    def entries(off):
        _c, _t, _maj, _min, nnamed, nid = struct.unpack_from("<IIHHHH", d, off)
        out = []
        for i in range(nnamed + nid):
            name, offdata = struct.unpack_from("<II", d, off + 16 + i * 8)
            out.append((name, offdata))
        return out

    def walk(off, ids):
        """返回 {末级 id 路径: (rva, size)}"""
        result = {}
        for name, offdata in entries(off):
            key = name & 0x7FFFFFFF
            if offdata & 0x80000000:
                # 子目录
                result.update(walk(base + (offdata & 0x7FFFFFFF), ids + [key]))
            else:
                de = base + (offdata & 0x7FFFFFFF)
                data_rva, size = struct.unpack_from("<II", d, de)
                result[tuple(ids + [key])] = (data_rva, size)
        return result

    tree = walk(base, [])
    groups = {k[-1]: v for k, v in tree.items() if k[0] == RT_GROUP_ICON}
    icons = {k[1]: v for k, v in tree.items() if k[0] == RT_ICON and len(k) >= 2}
    return d, rva2off, groups, icons


def build(path):
    d, rva2off, groups, icons = parse(path)
    # 取尺寸最全的图标组
    best, best_count = None, -1
    for gid, (rva, size) in groups.items():
        off = rva2off(rva)
        count = struct.unpack_from("<H", d, off + 4)[0]
        if count > best_count:
            best, best_count = (gid, off, count), count
    if not best:
        raise ValueError("exe 中没有 RT_GROUP_ICON")
    _gid, off, count = best
    print("icon group entries:", count)

    metas, blobs = [], []
    for i in range(count):
        o = off + 6 + i * 14
        w, h, colors, _res, planes, bits, bytes_res, nid = struct.unpack_from(
            "<BBBBHHIH", d, o
        )
        if nid not in icons:
            print("  跳过缺失 id", nid)
            continue
        rva, size = icons[nid]
        blob = d[rva2off(rva):rva2off(rva) + size]
        metas.append((w, h, colors, planes, bits, len(blob)))
        blobs.append(blob)
        print("  size %dx%d  %d bpp  %d bytes" % (w or 256, h or 256, bits, size))

    hdr = struct.pack("<HHH", 0, 1, len(blobs))
    pos = 6 + 16 * len(blobs)
    for (w, h, colors, planes, bits, n), blob in zip(metas, blobs):
        hdr += struct.pack("<BBBBHHII", w, h, colors, 0, planes, bits, n, pos)
        pos += n
    out = os.path.join(HERE, "zalo-native.ico")
    with open(out, "wb") as f:
        f.write(hdr + b"".join(blobs))
    print("written:", out, os.path.getsize(out), "bytes")

    # 用最大尺寸生成 PNG 预览
    im = Image.open(out)
    biggest = max(im.info.get("sizes", {(256, 256)}))
    im.size = biggest
    im.load()
    im.convert("RGBA").save(os.path.join(HERE, "zalo-native-preview.png"))
    print("preview size:", biggest)


if __name__ == "__main__":
    build(sys.argv[1] if len(sys.argv) > 1 else DEFAULT_EXE)
