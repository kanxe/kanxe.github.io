"""Assemble the single-page manual with the pinned Marked script and mobile styles."""
from pathlib import Path
from hashlib import sha384
from base64 import b64encode
import shutil

source = Path(__file__).resolve().parent
output = Path('build/html-single')
marked = source/'vendor/marked.min.js'
digest = b64encode(sha384(marked.read_bytes()).digest()).decode()
expected = 'zbcZAIxlvJtNE3Dp5nxLXdXtXyxwOdnILY1TDPVmKFhl4r4nSUG1r8bcFXGVa4Te'
if digest != expected:
    raise ValueError('Marked file differs from the Verso 4.22.0 integrity attribute')
shutil.copytree(source/'vendor', output, dirs_exist_ok=True)
for page in output.rglob('*.html'):
    text = page.read_text(encoding='utf-8')
    text = text.replace('https://cdn.jsdelivr.net/npm/marked@11.1.1/marked.min.js', 'marked.min.js')
    if 'id="kanxe-mobile"' not in text:
        style = (source/'mobile.css').read_text(encoding='utf-8')
        text = text.replace('</head>', '<style id="kanxe-mobile">'+style+'</style></head>')
    page.write_text(text, encoding='utf-8')
