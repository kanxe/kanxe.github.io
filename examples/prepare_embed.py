"""Add the optional compact view to the rendered index page in each project."""
import shutil
import sys
from pathlib import Path

source = Path(__file__).resolve().parent
for argument in sys.argv[1:]:
    folder = Path(argument)
    page = folder / "index.html"
    text = page.read_text(encoding="utf-8")
    for filename in ("embed.js", "embed.css"):
        shutil.copyfile(source / filename, folder / filename)
    if 'src="embed.js"' not in text:
        if "</head>" not in text:
            raise ValueError(f"Missing closing head tag in {page}")
        text = text.replace("</head>", '<link rel="stylesheet" href="embed.css">\n'
                            '<script src="embed.js"></script>\n</head>', 1)
        page.write_text(text, encoding="utf-8")
