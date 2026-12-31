#!/bin/sh
# Builds the guide PDFs in docs/guides from the HTML sources here.
# Terminal figures come from captures/*.txt via {{cap:<name>}} placeholders,
# drawn as SVG by term2svg.py.
set -eu
export PYTHONDONTWRITEBYTECODE=1
here=$(cd "$(dirname "$0")" && pwd)
out=$(dirname "$here")
chrome=${CHROME:-"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cp "$here/style.css" "$tmp/"
for src in "$here"/*.html; do
  name=$(basename "$src" .html)
  python3 - "$src" "$here/captures" "$tmp/$name.html" <<'PY'
import pathlib, re, sys
src, caps, dst = sys.argv[1:]
sys.path.insert(0, str(pathlib.Path(src).parent))
from term2svg import render
text = pathlib.Path(src).read_text()
def cap(m):
    return render(pathlib.Path(caps, m.group(1) + ".txt").read_text(encoding="utf-8"))
pathlib.Path(dst).write_text(re.sub(r"\{\{cap:(\w+)\}\}", cap, text))
PY
  "$chrome" --headless --disable-gpu --no-pdf-header-footer \
    --print-to-pdf="$out/$name.pdf" "file://$tmp/$name.html" 2>/dev/null
  echo "built $out/$name.pdf"
done
