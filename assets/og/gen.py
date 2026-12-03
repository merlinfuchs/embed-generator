# Renders embedg-site/static/img/og.png. Needs macOS with Google Chrome, ImageMagick and `pnpm install` in embedg-site for the fonts.
import subprocess, pathlib, tempfile
ROOT = pathlib.Path(__file__).resolve().parents[2]
OUT = ROOT / "embedg-site/static/img/og.png"
FONTS = ROOT / "embedg-site/node_modules/@fontsource-variable"
TILE = ROOT / "embedg-site/static/img/logo-tile.svg"
TMP = pathlib.Path(tempfile.mkdtemp())
CHROME = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
W, H = 1200, 630

HTML = f'''<!doctype html><html><head><style>
@font-face{{font-family:Figtree;font-weight:300 900;src:url("{(FONTS / "figtree/files/figtree-latin-wght-normal.woff2").as_uri()}")}}
@font-face{{font-family:Inter;font-weight:100 900;src:url("{(FONTS / "inter/files/inter-latin-wght-normal.woff2").as_uri()}")}}
*{{margin:0;padding:0;box-sizing:border-box}}html,body{{overflow:hidden}}
body{{font-family:Inter,sans-serif;-webkit-font-smoothing:antialiased}}
.c{{position:relative;width:{W}px;height:{H}px;background:#1e1f22;overflow:hidden}}
.glow{{position:absolute;left:600px;top:-300px;width:1100px;height:600px;transform:translateX(-50%);border-radius:50%;background:radial-gradient(closest-side,rgba(46,91,255,.24),transparent)}}
.txt{{position:absolute;left:80px;top:68px;right:80px}}
.brand{{display:flex;align-items:center;gap:18px;font-family:Figtree,sans-serif;font-size:28px;font-weight:700;letter-spacing:-.01em;color:#f2f3f5}}
.brand img{{width:56px;height:56px;border-radius:14px}}
h1{{margin-top:44px;max-width:800px;font-family:Figtree,sans-serif;font-size:80px;line-height:1.08;font-weight:800;letter-spacing:-.025em;color:#f2f3f5}}
h1 span{{color:#5a7dff}}
p{{margin-top:28px;max-width:880px;font-size:29px;line-height:1.35;color:#b5bac1}}
.url{{margin-top:28px;font-size:24px;color:#949ba4}}
</style></head><body><div class="c"><div class="glow"></div><div class="txt">
<div class="brand"><img src="{TILE.as_uri()}">Embed Generator</div>
<h1>Good-looking <span>Discord embeds</span>, without the hassle.</h1>
<p>Visual editor for embeds, buttons and select menus. Free and open source.</p>
<div class="url">message.style</div>
</div></div></body></html>'''

f = TMP / "og.html"; f.write_text(HTML)
raw = TMP / "og@2x.png"
subprocess.run([CHROME, "--headless=new", "--disable-gpu", "--hide-scrollbars", "--force-device-scale-factor=2", "--allow-file-access-from-files",
    f"--window-size={W},{H}", f"--screenshot={raw}", f.as_uri()], check=True, capture_output=True)
subprocess.run(["magick", str(raw), "-crop", f"{W*2}x{H*2}+0+0", "+repage", "-filter", "Lanczos", "-resize", f"{W}x{H}!", "-strip", str(OUT)], check=True)
