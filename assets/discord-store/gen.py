# Renders the Discord store SKU images. Needs macOS with Google Chrome, ImageMagick and `pnpm install` in embedg-site for the fonts.
import subprocess, pathlib, tempfile
OUT = pathlib.Path(__file__).resolve().parent
FONTS = OUT.parents[1] / "embedg-site/node_modules/@fontsource-variable"
TMP = pathlib.Path(tempfile.mkdtemp())
CHROME = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"

BAR = "M48 44A6 6 0 0 1 54 50V206A6 6 0 0 1 48 212A20 20 0 0 1 28 192V64A20 20 0 0 1 48 44Z"
CARD = "M84 44H192A36 36 0 0 1 228 80V176A36 36 0 0 1 192 212H84A16 16 0 0 1 68 196V60A16 16 0 0 1 84 44ZM122 101A12 12 0 0 1 146 101V131A12 12 0 0 1 122 131ZM174 101A12 12 0 0 1 198 101V131A12 12 0 0 1 174 131Z"

TIERS = {
  "premium": dict(name="Premium", tagline="Unlock every feature for your server.", tile="#2E5BFF", card="#FFFFFF", bar="#A6BBFF"),
  "ultimate": dict(name="Ultimate", tagline="For servers that outgrow Premium.", tile="#FCD34D", card="#1E1F22", bar="#8E7A3C"),
}
BG = "#1e1f22"

def mark(t):
    return f'''<svg viewBox="0 0 256 256" xmlns="http://www.w3.org/2000/svg" style="width:100%;height:100%">
<rect width="256" height="256" rx="56" fill="{t['tile']}"/><g transform="translate(30.72 30.72) scale(0.76)">
<path d="{BAR}" fill="{t['bar']}"/><path fill-rule="evenodd" d="{CARD}" fill="{t['card']}"/></g></svg>'''

BASE = ("@font-face{font-family:Figtree;font-weight:300 900;src:url('%s')}"
    "@font-face{font-family:Inter;font-weight:100 900;src:url('%s')}"
    "*{margin:0;padding:0;box-sizing:border-box}html,body{background:transparent;overflow:hidden}body{font-family:Inter,sans-serif;-webkit-font-smoothing:antialiased}"
    ) % ((FONTS / "figtree/files/figtree-latin-wght-normal.woff2").as_uri(), (FONTS / "inter/files/inter-latin-wght-normal.woff2").as_uri())

def banner(key, t, lifetime):
    pill = '<span class="pill">Lifetime</span>' if lifetime else ""
    return f'''<!doctype html><html><head><style>{BASE}
.c{{position:relative;width:680px;height:240px;background:{BG};overflow:hidden}}
.mark{{position:absolute;right:56px;top:44px;width:152px;height:152px}}
.txt{{position:absolute;left:48px;top:50%;transform:translateY(-50%)}}
.row{{display:flex;align-items:center;gap:12px}}
.eb{{font-family:Figtree,sans-serif;font-size:19px;font-weight:700;color:#dbdee1}}
.pill{{font-size:11px;font-weight:700;letter-spacing:.12em;text-transform:uppercase;color:#FCD34D;border:1px solid rgba(252,211,77,.45);padding:3px 8px;border-radius:999px}}
.title{{margin-top:2px;font-family:Figtree,sans-serif;font-size:64px;line-height:1.1;font-weight:800;letter-spacing:-.02em;color:#FCD34D}}
.sub{{margin-top:8px;font-size:17px;font-weight:500;color:#949ba4}}
</style></head><body><div class="c"><div class="mark">{mark(t)}</div>
<div class="txt"><div class="row"><div class="eb">Embed Generator</div>{pill}</div><div class="title">{t['name']}</div><div class="sub">{t['tagline']}</div></div>
</div></body></html>'''

def icon(key, t):
    return f'''<!doctype html><html><head><style>{BASE}
.c{{position:relative;width:250px;height:250px;background:{BG};overflow:hidden}}
.mark{{position:absolute;left:45px;top:45px;width:160px;height:160px}}
</style></head><body><div class="c"><div class="mark">{mark(t)}</div></div></body></html>'''

def render(html, name, w, h):
    f = TMP / f"{name}.html"; f.write_text(html)
    raw = TMP / f"{name}@2x.png"
    subprocess.run([CHROME, "--headless=new", "--disable-gpu", "--hide-scrollbars", "--force-device-scale-factor=2", "--allow-file-access-from-files",
        f"--window-size={w},{h}", f"--screenshot={raw}", f.as_uri()], check=True, capture_output=True)
    subprocess.run(["magick", str(raw), "-crop", f"{w*2}x{h*2}+0+0", "+repage", "-filter", "Lanczos", "-resize", f"{w}x{h}!", "-strip", str(OUT / f"{name}.png")], check=True)

for k, t in TIERS.items():
    render(banner(k, t, True), f"{k}-banner", 680, 240)
    render(icon(k, t), f"{k}-icon", 250, 250)
