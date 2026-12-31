"""Run against a built mixed-test fixture and its matching CLI workspace."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import subprocess,sys,shutil,time
from urllib.parse import urlsplit

root=Path(sys.argv[1]).resolve()
dist=Path(__file__).resolve().parents[1]/'dist'
def route(r):
    target=dist/urlsplit(r.request.url).path.lstrip('/')
    if target.is_dir():target=target/'index.html'
    if not target.is_file():r.abort()
    else:r.fulfill(path=target)
proc=subprocess.Popen([sys.argv[2],'preview','mixed-test','--no-open','--port','0'],cwd=root,stdout=subprocess.PIPE,text=True)
try:
    url=proc.stdout.readline().strip()
    with sync_playwright() as pw:
        b=pw.chromium.launch(executable_path=shutil.which('chromium'))
        for w in [390,1440]:
            for mode in ['cli','astro']:
                p=b.new_page(viewport={'width':w,'height':850},is_mobile=w<700,has_touch=w<700)
                p.set_default_timeout(10000)
                if mode=='astro':p.route('**/*',route)
                p.goto(url if mode=='cli' else 'https://kanxe.test/posts/mixed-test/')
                assert p.locator('iframe').count()==2,p.locator('body').inner_text()[:300]
                for i in range(2):
                    p.locator('iframe').nth(i).scroll_into_view_if_needed()
                    frame=p.frame_locator('iframe').nth(i)
                    if i==0:
                        frame.locator('#angle').focus()
                        p.keyboard.press('End')
                        assert '4.000' in frame.locator('output').inner_text()
                    else:
                        token=frame.locator('.tactic > label').filter(has_text='constructor')
                        token.tap() if w<700 else token.click()
                        assert frame.locator('.tactic-toggle:checked+.tactic-state .goal').count()==2
                assert p.evaluate('document.documentElement.scrollWidth')<=w
                if mode=='cli':
                    src=root/'entries/mixed-test/index.md'
                    orig=src.read_text()
                    try:
                        src.write_text(orig+'\n\n可见刷新 $x^2$\n')
                        p.locator('.katex').first.wait_for()
                    finally:src.write_text(orig)
                p.close()
                print(mode,w,'OK',flush=True)
finally:
    proc.terminate()
    proc.wait()
