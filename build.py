from pathlib import Path
import re, json, base64
root = Path(__file__).parent
html = (root / "index.html").read_text()
assets = {}
for path in sorted((root / "assets").glob("pack-*.js")):
    data = json.loads(path.read_text().removeprefix("Object.assign(globalThis.ASSETS,").strip().removesuffix(");"))
    assets.update(data)
for name, uri in assets.items():
    p = root / "academy-assets" / name
    p.parent.mkdir(parents=True, exist_ok=True)
    p.write_bytes(base64.b64decode(uri.split(",", 1)[1]))
def inline(match):
    p = root / match.group(1)
    return "<script>" + p.read_text().replace("</script", "<\\/script") + "</script>"
html = re.sub(r'<script src="([^"]+)"></script>', inline, html)
(root / "standalone.html").write_text(html)
print(f"Extracted {len(assets)} runtime assets and built standalone.html")
