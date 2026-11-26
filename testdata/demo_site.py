#!/usr/bin/env python3
"""Local stand-in for a Legado-compatible book site, used to smoke-test the
reading pipeline without touching the public internet."""
import http.server, os, socketserver, urllib.parse

HERE = os.path.dirname(os.path.abspath(__file__))

def read(name):
    with open(os.path.join(HERE, name), encoding="utf-8") as f:
        return f.read()

CHAPTERS = {
    "ch1.html": ("第一章 惊蛰", [
        "雪停了。",
        "沈迟推开木门的时候,院子里已经积了薄薄一层白。",
        "“又下雪了。”阿禾在他身后说。",
        "他嗯了一声,把那柄旧剑从门后取下来,用袖子擦去剑鞘上的霜。",
    ]),
    "ch2.html": ("第二章 开门", [
        "巷口的灯笼还亮着,只是光已经很淡。",
        "沈迟走到街尽头,回头看了一眼自家的院墙。",
        "他知道这一走,大概要很久才能回来。",
    ]),
    "ch3.html": ("第三章 夜航", [
        "船是半夜开的。",
        "江面上一层白雾,渔火在雾里晃,像谁提着灯在水上走。",
        "阿禾趴在船舷上问他:“我们去找谁?”",
        "“去找一个欠我一句话的人。”沈迟说。",
    ]),
}

def content_page(name):
    title, paras = CHAPTERS[name]
    body = "\n".join("    <p>%s</p>" % p for p in paras)
    return f"""<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>{title}</title></head><body>
<h1 class="title">{title}</h1>
<div id="content">
{body}
</div>
</body></html>"""

FEED = """<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0"><channel>
  <title>演示订阅</title>
  <link>http://127.0.0.1:8099/</link>
  <item>
    <title>三月的雪停了</title>
    <link>http://127.0.0.1:8099/post/1</link>
    <description>&lt;p&gt;沈迟把剑擦干净,坐在门槛上看天色。&lt;/p&gt;&lt;p&gt;雪水顺着屋檐滴下来。&lt;/p&gt;</description>
    <pubDate>Thu, 26 Nov 2026 10:00:00 GMT</pubDate>
  </item>
  <item>
    <title>夜航船上的对话</title>
    <link>http://127.0.0.1:8099/post/2</link>
    <description>&lt;p&gt;“我们去找谁?”&lt;/p&gt;&lt;p&gt;“去找一个欠我一句话的人。”&lt;/p&gt;</description>
    <pubDate>Wed, 25 Nov 2026 21:30:00 GMT</pubDate>
  </item>
  <item>
    <title>关于长夜的几句话</title>
    <link>http://127.0.0.1:8099/post/3</link>
    <description>&lt;p&gt;长夜不是一个时辰,是一种心情。&lt;/p&gt;</description>
    <pubDate>Tue, 24 Nov 2026 08:00:00 GMT</pubDate>
  </item>
</channel></rss>"""


class Handler(http.server.BaseHTTPRequestHandler):
    def send_html(self, body, code=200):
        data = body.encode("utf-8")
        self.send_response(code)
        self.send_header("Content-Type", "text/html; charset=utf-8")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        path = urllib.parse.urlparse(self.path).path
        if path.startswith("/search"):
            return self.send_html(read("search.html"))
        if path in ("/book/1/", "/book/1"):
            return self.send_html(read("detail.html"))
        if path == "/book/1/toc.html":
            return self.send_html(read("toc.html"))
        if path == "/book/1/list_2.html":
            return self.send_html("<html><body><div id='list'></div></body></html>")
        name = os.path.basename(path)
        if name in CHAPTERS:
            return self.send_html(content_page(name))
        if path == "/feed.xml":
            return self.send_html(FEED, code=200)
        if path.startswith("/covers/"):
            self.send_response(404); self.end_headers(); return
        self.send_html("<html><body>not found</body></html>", 404)

    def log_message(self, fmt, *args):
        print("[site]", fmt % args, flush=True)

if __name__ == "__main__":
    socketserver.TCPServer.allow_reuse_address = True
    with socketserver.TCPServer(("127.0.0.1", 8099), Handler) as httpd:
        print("demo site on http://127.0.0.1:8099", flush=True)
        httpd.serve_forever()
