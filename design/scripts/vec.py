import io, sys, re
anchor = '<text x="967" y="480" class="l" text-anchor="end">store thumbnails</text>'
add = anchor + '''
<path class="store" d="M955 626 A60 6 0 0 1 1075 626 V694 A60 6 0 0 1 955 694 Z"/>
<path class="lip" d="M955 626 A60 6 0 0 0 1075 626"/>
<text x="1015" y="660" class="s strong" text-anchor="middle">vectors.db (SQLite)</text>
<text x="1015" y="678" class="s" text-anchor="middle">embeddings</text>
<path d="M990 300 V600 H1015 V621" class="edge" marker-end="url(#%s)"/>
<text x="998" y="592" class="l">embeddings</text>'''
for f in sys.argv[1:]:
    s = io.open(f, encoding="utf-8").read()
    assert s.count(anchor) == 1, f
    m = re.search(r'url\(#(arr[-\w]*)\)', s[s.index(anchor) - 400:s.index(anchor)])
    s = s.replace(anchor, add % m.group(1))
    n = 0
    for a, b in [("owns the UI, both databases,", "owns the UI, the three databases,"), ("thumbnails reach the UI straight from the thumbnail file.", "thumbnails reach the UI straight from the thumbnail file; embeddings have a file of their own."),
                 ("The worker returns thumbnail bytes and the app stores them.", "The worker returns thumbnail bytes and embeddings and the app stores them, each in its own file that can be made again.")]:
        n += s.count(a); s = s.replace(a, b)
    io.open(f, "w", encoding="utf-8", newline="\n").write(s)
    print(f[-40:], "text edits", n, m.group(1))
