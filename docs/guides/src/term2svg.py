"""Draws a plain-text terminal capture as SVG on a fixed character grid, so
braille and box-drawing glyphs line up regardless of the print font."""
import html
import sys

CW, CH = 6.0, 12.0
BG, FG, LINE, DOT = "#161a22", "#d8dee9", "#5b6476", "#6cc4c4"
BOX = {"─": "lr", "│": "ud", "╭": "rd", "╮": "ld", "╰": "ru", "╯": "lu",
       "├": "udr", "┤": "udl", "┬": "lrd", "┴": "lru", "┼": "lrud"}
BRAILLE = [(0, 0, 0x01), (0, 1, 0x02), (0, 2, 0x04), (1, 0, 0x08),
           (1, 1, 0x10), (1, 2, 0x20), (0, 3, 0x40), (1, 3, 0x80)]


def render(text: str) -> str:
    lines = text.rstrip("\n").split("\n")
    cols = max(len(line) for line in lines)
    pad = 8
    w, h = cols * CW + 2 * pad, len(lines) * CH + 2 * pad
    out = [f'<svg viewBox="0 0 {w:.0f} {h:.0f}" xmlns="http://www.w3.org/2000/svg">',
           f'<rect width="100%" height="100%" rx="6" fill="{BG}"/>',
           f'<g font-family="Menlo, monospace" font-size="9.6" fill="{FG}">']
    shapes = []
    for row, line in enumerate(lines):
        y0 = pad + row * CH
        run, run_col = "", 0

        def flush():
            if run.strip():
                out.append(f'<text x="{pad + run_col * CW:.1f}" y="{y0 + CH * 0.78:.1f}" '
                           f'textLength="{len(run) * CW:.1f}" lengthAdjust="spacingAndGlyphs" '
                           f'xml:space="preserve">{html.escape(run)}</text>')

        for col, ch in enumerate(line):
            x0 = pad + col * CW
            code = ord(ch)
            if ch in BOX or 0x2800 <= code <= 0x28FF:
                flush()
                run, run_col = "", col + 1
                cx, cy = x0 + CW / 2, y0 + CH / 2
                if ch in BOX:
                    ends = {"l": (x0, cy), "r": (x0 + CW, cy), "u": (cx, y0), "d": (cx, y0 + CH)}
                    for d in BOX[ch]:
                        ex, ey = ends[d]
                        shapes.append(f'<line x1="{cx:.1f}" y1="{cy:.1f}" x2="{ex:.1f}" y2="{ey:.1f}" stroke="{LINE}" stroke-width="1"/>')
                else:
                    for dx, dy, bit in BRAILLE:
                        if code - 0x2800 & bit:
                            shapes.append(f'<circle cx="{x0 + CW * (0.3 + 0.4 * dx):.1f}" '
                                          f'cy="{y0 + CH * (dy + 0.5) / 4:.1f}" r="0.95" fill="{DOT}"/>')
                continue
            if not run:
                run_col = col
            run += ch
        flush()
    out.append("</g>")
    out.extend(shapes)
    out.append("</svg>")
    return "\n".join(out)


if __name__ == "__main__":
    sys.stdout.write(render(open(sys.argv[1], encoding="utf-8").read()))
